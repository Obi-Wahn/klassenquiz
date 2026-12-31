// Package server bringt das Quiz in den Browser: Seiten, Anmeldung, Live-Verbindungen und alles,
// was die Lehrkraft und die Klasse auslösen.
package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"klassenquiz/internal/pin"
	"klassenquiz/internal/spiel"
	"klassenquiz/internal/zufall"
	"klassenquiz/web"
)

type Server struct {
	quizOrdner      string
	pin             *pin.Speicher
	port            int
	festeAdresse    string
	Startschluessel string
	Geheimnis       string // von der Schulapp-Zentrale, sonst leer
	Version         string // zeigt /api/info

	netz lanSuche // siehe adresse.go

	mu          sync.Mutex
	spiel       *spiel.Spiel            // nil, solange kein Quiz läuft
	hoerer      map[chan struct{}]bool  // offene Live-Verbindungen
	sitzungen   map[string]lehrSitzung  // Token der Lehrkraft
	kinder      map[string]*kindSitzung // Token der Schüler, nur aus der Zentrale
	verbraucht  map[string]int64        // benutzte Einmal-Schlüssel der Zentrale -> Ablauf
	fehlversuch map[string]*versuche    // je IP-Adresse

	aufdeckWecker   *time.Timer // Bild aufdecken: nächstes Teil
	autoWecker      *time.Timer // von selbst weiter, siehe automatik.go
	verdeckteBilder verdeckteBilder
	einreichung     einreichung // eingereichte Fragen der Klasse, siehe pool.go
	einreichFehler  error
	demos           []*demo // offene Demos der Lehrkraft, siehe demo.go
	effekte         effekte // Schalter der Lehrkraft, siehe effekte.go
}

func Neu(quizOrdner string, speicher *pin.Speicher, port int, adresse string) *Server {
	s := &Server{quizOrdner: quizOrdner, pin: speicher, port: port, festeAdresse: adresse,
		Startschluessel: zufall.Text(), hoerer: map[chan struct{}]bool{},
		sitzungen: map[string]lehrSitzung{}, kinder: map[string]*kindSitzung{}, verbraucht: map[string]int64{},
		fehlversuch: map[string]*versuche{}}
	s.einreichungLaden()
	s.effekteLaden()
	return s
}

const einreichSeite = "/schueler/frage"

func (s *Server) Routen() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/schueler", http.StatusFound)
	})
	for pfad, datei := range map[string]string{
		"/schueler": "schueler.html", "/lehrkraft": "lehrkraft.html", "/lehrkraft/editor": "editor.html", "/lehrkraft/demo": "demo.html", "/web/demo.js": "demo.js", "/beamer": "beamer.html",
		einreichSeite: "einreichen.html", "/lehrkraft/fragen": "fragen.html", "/web/einreichen.js": "einreichen.js",
		"/web/fragen.js": "fragen.js", "/web/fragenfelder.js": "fragenfelder.js",
		"/web/stil.css": "stil.css", "/web/gemeinsam.js": "gemeinsam.js", "/web/schueler.js": "schueler.js",
		"/web/fragearten.js": "fragearten.js", "/web/artenfelder.js": "artenfelder.js", "/web/fragearten.css": "fragearten.css",
		"/web/lehrkraft.js": "lehrkraft.js", "/web/beamer.js": "beamer.js", "/web/editor.js": "editor.js", "/web/textansicht.js": "textansicht.js", "/web/rangliste.js": "rangliste.js", "/web/auswertung.js": "auswertung.js", "/web/ueben.js": "ueben.js", "/web/uhr.js": "uhr.js", "/web/entwurf.js": "entwurf.js", "/web/sortieren.js": "sortieren.js", "/web/kivorlage.js": "kivorlage.js", "/web/modus.js": "modus.js",
		"/web/effekte.js": "effekte.js", "/web/toene.js": "toene.js", "/web/effekte.css": "effekte.css",
		"/web/schrift/lexend.woff2": "schrift/lexend.woff2", "/web/schrift/lexend-ext.woff2": "schrift/lexend-ext.woff2", "/web/symbol.svg": "symbol.svg",
	} {
		mux.HandleFunc("GET "+pfad, statisch(datei))
	}
	mux.HandleFunc("GET /api/info", func(w http.ResponseWriter, r *http.Request) {
		// „anmeldung“: wohin die Zentrale Lehrkräfte und Kinder schickt
		antworten(w, http.StatusOK, map[string]any{"name": "Klassenquiz", "app": zentraleApp, "version": s.Version,
			"zentrale": zentraleVersion, "zentraleAktiv": s.Geheimnis != "",
			"anmeldung": map[string]any{"lehrkraft": "/lehrkraft", "schueler": "/schueler", "namensliste": false}})
	})
	mux.HandleFunc("GET /api/qr.svg", s.qrCode)

	mux.HandleFunc("POST /api/zentrale/anmelden", s.zentraleAnmelden)
	mux.HandleFunc("POST /api/zentrale/abmelden", s.zentraleAbmelden)
	mux.HandleFunc("POST /api/schueler/abmelden", s.kindAbmelden)
	mux.HandleFunc("GET /api/schueler/live", s.schuelerLive)
	mux.HandleFunc("POST /api/schueler/beitreten", s.beitreten)
	mux.HandleFunc("POST /api/schueler/zurueckziehen", s.zurueckziehen)
	mux.HandleFunc("POST /api/schueler/antwort", s.antwort)
	mux.HandleFunc("GET /api/schueler/einreichen", s.einreichenInfo)
	mux.HandleFunc("POST /api/schueler/einreichen", s.einreichen)
	mux.HandleFunc("POST /api/schueler/ueben", s.ueben)
	mux.HandleFunc("GET /api/bild/{name}", s.bildDerFrage)
	mux.HandleFunc("GET /api/ton/{name}", s.tonDerFrage)
	mux.HandleFunc("GET /api/beamer/live", s.beamerLive)
	mux.HandleFunc("GET /api/lehrkraft/live", s.lehrkraftLive)
	mux.HandleFunc("POST /api/lehrkraft/anmelden", s.anmelden)
	mux.HandleFunc("POST /api/lehrkraft/abmelden", s.nurLehrkraft(s.abmelden))
	mux.HandleFunc("POST /api/lehrkraft/start", s.nurLehrkraft(s.start))
	mux.HandleFunc("POST /api/lehrkraft/klasse", s.nurLehrkraft(s.klasseWaehlen))
	mux.HandleFunc("POST /api/lehrkraft/weiter", s.nurLehrkraft(s.weiter))
	mux.HandleFunc("POST /api/lehrkraft/uhr-stoppen", s.nurLehrkraft(s.uhrStoppen))
	mux.HandleFunc("POST /api/lehrkraft/pausieren", s.nurLehrkraft(s.automatikPausieren))
	mux.HandleFunc("POST /api/lehrkraft/effekte", s.nurLehrkraft(s.effekteSetzen))
	mux.HandleFunc("POST /api/lehrkraft/beenden", s.nurLehrkraft(s.beenden))
	mux.HandleFunc("POST /api/lehrkraft/entfernen", s.nurLehrkraft(s.entfernen))
	mux.HandleFunc("POST /api/lehrkraft/rueckkehr", s.nurLehrkraft(s.rueckkehr))
	mux.HandleFunc("POST /api/lehrkraft/gelten", s.nurLehrkraft(s.gelten))
	mux.HandleFunc("POST /api/lehrkraft/demo/start", s.nurLehrkraft(s.demoStarten))
	mux.HandleFunc("POST /api/lehrkraft/demo/zeigen", s.nurLehrkraft(s.demoZeigen))
	mux.HandleFunc("POST /api/lehrkraft/demo/antwort", s.nurLehrkraft(s.demoAntwort))
	mux.HandleFunc("GET /api/lehrkraft/demo/live/{seite}", s.demoLive)
	mux.HandleFunc("GET /api/lehrkraft/auswertung.csv", s.nurLehrkraft(s.auswertungLaden))
	mux.HandleFunc("GET /api/lehrkraft/quiz", s.nurLehrkraft(s.quizLaden))
	mux.HandleFunc("POST /api/lehrkraft/speichern", s.nurLehrkraft(s.quizSpeichern))
	mux.HandleFunc("POST /api/lehrkraft/als-text", s.nurLehrkraft(s.alsText))
	mux.HandleFunc("POST /api/lehrkraft/aus-text", s.nurLehrkraft(s.ausText))
	mux.HandleFunc("POST /api/lehrkraft/loeschen", s.nurLehrkraft(s.quizLoeschen))
	mux.HandleFunc("POST /api/lehrkraft/kopieren", s.nurLehrkraft(s.quizKopieren))
	mux.HandleFunc("GET /api/lehrkraft/weitergeben", s.nurLehrkraft(s.quizWeitergeben))
	mux.HandleFunc("POST /api/lehrkraft/uebernehmen", s.nurLehrkraft(s.quizUebernehmen))
	mux.HandleFunc("GET /api/lehrkraft/quizze", s.nurLehrkraft(s.quizListe))
	mux.HandleFunc("GET /api/lehrkraft/faecher", s.nurLehrkraft(s.faecher))
	mux.HandleFunc("GET /api/lehrkraft/bild", s.nurLehrkraft(s.bildVorschau))
	mux.HandleFunc("POST /api/lehrkraft/bild", s.nurLehrkraft(s.bildHochladen))
	mux.HandleFunc("GET /api/lehrkraft/ton", s.nurLehrkraft(s.tonVorschau))
	mux.HandleFunc("POST /api/lehrkraft/ton", s.nurLehrkraft(s.tonHochladen))
	mux.HandleFunc("POST /api/lehrkraft/aufdecken", s.nurLehrkraft(s.aufdeckenSteuern))
	mux.HandleFunc("GET /api/lehrkraft/fragen", s.nurLehrkraft(s.fragenLaden))
	mux.HandleFunc("POST /api/lehrkraft/einreichen", s.nurLehrkraft(s.einreichenSchalten))
	mux.HandleFunc("POST /api/lehrkraft/aufnehmen", s.nurLehrkraft(s.aufnehmen))
	mux.HandleFunc("POST /api/lehrkraft/ablehnen", s.nurLehrkraft(s.einreichungAblehnen))
	mux.HandleFunc("POST /api/lehrkraft/pool-aendern", s.nurLehrkraft(s.poolAendern))
	mux.HandleFunc("POST /api/lehrkraft/pool-loeschen", s.nurLehrkraft(s.poolLoeschen))

	// Fremde Websites dürfen im Browser der Lehrkraft nichts auslösen
	geschuetzt := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		rahmen := "'none'"
		if einbettbar(r) {
			rahmen = "'self'"
		}
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob:; frame-ancestors "+rahmen+"; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		grenze := int64(4096)
		switch r.URL.Path {
		case "/api/lehrkraft/speichern", "/api/lehrkraft/als-text", "/api/lehrkraft/aus-text":
			grenze = maxQuizGroesse
		case "/api/lehrkraft/bild":
			grenze = maxBildGroesse
		case "/api/lehrkraft/ton":
			grenze = maxTonGroesse
		case "/api/schueler/einreichen", "/api/lehrkraft/aufnehmen", "/api/lehrkraft/pool-aendern":
			grenze = maxFrageGroesse
		case "/api/zentrale/anmelden", "/api/zentrale/abmelden":
			grenze = 64 << 10 // Admins bringen alle Klassen mit
		case "/api/lehrkraft/uebernehmen":
			grenze = maxAustausch
		}
		r.Body = http.MaxBytesReader(w, r.Body, grenze)
		geschuetzt.ServeHTTP(w, r)
	})
}

// Feste Inhaltstypen: Windows liest sie sonst aus der Registry, und dort stehen teils falsche.
var inhaltstypen = map[string]string{"html": "text/html; charset=utf-8", "css": "text/css; charset=utf-8",
	"js": "text/javascript; charset=utf-8", "svg": "image/svg+xml", "woff2": "font/woff2"}

func statisch(datei string) http.HandlerFunc {
	inhalt, err := web.Dateien.ReadFile(datei)
	if err != nil {
		panic(err)
	}
	typ := inhaltstypen[datei[strings.LastIndex(datei, ".")+1:]]
	merken := "no-cache"
	if typ == "font/woff2" {
		merken = "max-age=604800" // Die Schrift ändert sich nicht, das spart Last im WLAN
	}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", typ)
		w.Header().Set("Cache-Control", merken)
		w.Write(inhalt)
	}
}

func antworten(w http.ResponseWriter, status int, daten any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(daten)
}

func ablehnen(w http.ResponseWriter, status int, text string) {
	antworten(w, status, map[string]string{"fehler": text})
}

func lesen(w http.ResponseWriter, r *http.Request, ziel any) bool {
	if err := json.NewDecoder(r.Body).Decode(ziel); err != nil {
		ablehnen(w, http.StatusBadRequest, "Die Anfrage war nicht lesbar.")
		return false
	}
	return true
}
