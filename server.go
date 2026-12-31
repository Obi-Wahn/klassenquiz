package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"rsc.io/qr"
)

//go:embed web
var webDateien embed.FS

const (
	keksLehrkraft   = "klassenquiz_lehrkraft"
	keksSchueler    = "klassenquiz_schueler"
	maxFehlversuche = 5
	sperrzeit       = 30 * time.Second
)

type versuche struct {
	anzahl int
	bis    time.Time
}

type Server struct {
	quizOrdner      string
	pin             *pinSpeicher
	port            int
	festeAdresse    string
	startschluessel string
	geheimnis       string // von der Schulapp-Zentrale, sonst leer

	mu          sync.Mutex
	spiel       *Spiel                  // nil, solange kein Quiz läuft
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

func neuerServer(quizOrdner string, pin *pinSpeicher, port int, adresse string) *Server {
	s := &Server{quizOrdner: quizOrdner, pin: pin, port: port, festeAdresse: adresse,
		startschluessel: zufallsText(), hoerer: map[chan struct{}]bool{},
		sitzungen: map[string]lehrSitzung{}, kinder: map[string]*kindSitzung{}, verbraucht: map[string]int64{},
		fehlversuch: map[string]*versuche{}}
	s.einreichungLaden()
	s.effekteLaden()
	return s
}

const einreichSeite = "/schueler/frage"

func (s *Server) routen() http.Handler {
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
		"/web/lehrkraft.js": "lehrkraft.js", "/web/beamer.js": "beamer.js", "/web/editor.js": "editor.js", "/web/textansicht.js": "textansicht.js", "/web/rangliste.js": "rangliste.js", "/web/auswertung.js": "auswertung.js", "/web/ueben.js": "ueben.js", "/web/uhr.js": "uhr.js", "/web/modus.js": "modus.js",
		"/web/effekte.js": "effekte.js", "/web/toene.js": "toene.js", "/web/effekte.css": "effekte.css",
		"/web/schrift/lexend.woff2": "schrift/lexend.woff2", "/web/schrift/lexend-ext.woff2": "schrift/lexend-ext.woff2", "/web/symbol.svg": "symbol.svg",
	} {
		mux.HandleFunc("GET "+pfad, statisch(datei))
	}
	mux.HandleFunc("GET /api/info", func(w http.ResponseWriter, r *http.Request) {
		// „anmeldung“: wohin die Zentrale Lehrkräfte und Kinder schickt
		antworten(w, http.StatusOK, map[string]any{"name": "Klassenquiz", "app": zentraleApp, "version": version,
			"zentrale": zentraleVersion, "zentraleAktiv": s.geheimnis != "",
			"anmeldung": map[string]any{"lehrkraft": "/lehrkraft", "schueler": "/schueler", "namensliste": false}})
	})
	mux.HandleFunc("GET /api/qr.svg", s.qrCode)

	mux.HandleFunc("POST /api/zentrale/anmelden", s.zentraleAnmelden)
	mux.HandleFunc("POST /api/zentrale/abmelden", s.zentraleAbmelden)
	mux.HandleFunc("POST /api/schueler/abmelden", s.kindAbmelden)
	mux.HandleFunc("GET /api/schueler/live", s.schuelerLive)
	mux.HandleFunc("POST /api/schueler/beitreten", s.beitreten)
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
	inhalt, err := webDateien.ReadFile("web/" + datei)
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

func keks(r *http.Request, name string) string {
	if c, err := r.Cookie(name); err == nil {
		return c.Value
	}
	return ""
}

func keksSetzen(w http.ResponseWriter, name, wert string) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: wert, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

// ---------- Adresse und QR-Code ----------

func (s *Server) netzAdresse() string {
	if s.festeAdresse != "" {
		return s.festeAdresse
	}
	return lanAdresse()
}

// basis ist die Adresse, unter der die Klasse das Quiz erreicht. Hat die Lehrkraft die Seite selbst
// über das Netz geöffnet, gilt deren Adresse. Mit „localhost“ könnten andere Geräte nichts anfangen.
func (s *Server) basis(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = strings.Trim(r.Host, "[]")
	}
	ip := net.ParseIP(host)
	lokal := host == "" || strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback())
	if s.festeAdresse != "" || lokal {
		if netz := s.netzAdresse(); netz != "" {
			return "http://" + net.JoinHostPort(netz, strconv.Itoa(s.port))
		}
	}
	return "http://" + r.Host
}

func (s *Server) qrCode(w http.ResponseWriter, r *http.Request) {
	ziel := s.basis(r) + "/schueler"
	if r.URL.Query().Has("einreichen") {
		ziel = s.basis(r) + einreichSeite
	}
	if code := r.URL.Query().Get("code"); code != "" {
		ziel += "?code=" + url.QueryEscape(code)
	}
	bild, err := qr.Encode(ziel, qr.M)
	if err != nil {
		ablehnen(w, http.StatusBadRequest, "Der QR-Code ließ sich nicht erzeugen.")
		return
	}
	const rand = 4
	var pfad strings.Builder
	for y := range bild.Size {
		for x := range bild.Size {
			if bild.Black(x, y) {
				fmt.Fprintf(&pfad, "M%d %dh1v1h-1z", x+rand, y+rand)
			}
		}
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "no-store")
	n := bild.Size + 2*rand
	fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges"><path fill="#fff" d="M0 0h%dv%dH0z"/><path d="%s"/></svg>`, n, n, n, n, pfad.String())
}

// ---------- Live-Verbindungen (Server-Sent Events) ----------

// melden weckt alle Live-Verbindungen. Nur mit gehaltener Sperre aufrufen.
func (s *Server) melden() {
	s.automatikPlanen()
	s.wecken()
}

// wecken schickt allen die neue Ansicht, ohne die Wartezeiten des laufenden Quiz anzufassen.
func (s *Server) wecken() {
	for h := range s.hoerer {
		select {
		case h <- struct{}{}:
		default: // ist schon geweckt
		}
	}
}

const (
	pulsAbstand  = 10 * time.Second
	schreibfrist = 15 * time.Second
)

// live schickt die Ansicht sofort und danach immer, wenn sie sich geändert hat.
// bauen läuft mit gehaltener Sperre.
func (s *Server) live(w http.ResponseWriter, r *http.Request, bauen func() ansicht) {
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	steuerung := http.NewResponseController(w)

	wecker := make(chan struct{}, 1)
	s.mu.Lock()
	s.hoerer[wecker] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.hoerer, wecker)
		s.mu.Unlock()
	}()

	puls := time.NewTicker(pulsAbstand)
	defer puls.Stop()
	letzte := ""
	for erstes := true; ; erstes = false {
		s.mu.Lock()
		roh, _ := json.Marshal(bauen())
		s.mu.Unlock()
		nachricht := "event: puls\ndata: 1\n\n" // daran merken die Geräte, dass die Verbindung lebt
		neu := string(roh) != letzte
		if neu {
			letzte = string(roh)
			nachricht = uhrzeit() + "data: " + letzte + "\n\n"
		}
		steuerung.SetWriteDeadline(time.Now().Add(schreibfrist))
		if neu || erstes {
			if _, err := w.Write([]byte(nachricht)); err != nil || steuerung.Flush() != nil {
				return
			}
		}
		select {
		case <-r.Context().Done():
			return
		case <-wecker:
		case <-puls.C:
			steuerung.SetWriteDeadline(time.Now().Add(schreibfrist))
			if _, err := w.Write([]byte(uhrzeit() + "event: puls\ndata: 1\n\n")); err != nil || steuerung.Flush() != nil {
				return
			}
		}
	}
}

func (s *Server) schuelerLive(w http.ResponseWriter, r *http.Request) {
	token := keks(r, keksSchueler)
	var ich *Teilnehmer // kann erst während der Verbindung dazukommen, siehe vorDemBeitritt
	bin := func(t *Teilnehmer) {
		if t == ich {
			return
		}
		if ich != nil {
			ich.verbunden--
			ich.getrennt = time.Now()
		}
		if t != nil {
			t.verbunden++
		}
		ich = t
		s.melden()
	}
	defer func() {
		s.mu.Lock()
		bin(nil)
		s.mu.Unlock()
	}()
	s.live(w, r, func() ansicht {
		if s.spiel != nil {
			if t := s.spiel.nachToken(token); t != nil {
				bin(t)
				a := s.spiel.seite(t)
				a.Effekte = s.effekte.Bilder
				return a
			}
		}
		a, t := s.vorDemBeitritt(token)
		bin(t)
		return a
	})
}

func (s *Server) beamerLive(w http.ResponseWriter, r *http.Request) {
	basis := s.basis(r)
	s.live(w, r, func() ansicht {
		if s.spiel == nil {
			if e := s.einreichung; e.Offen {
				return ansicht{Phase: "einreichen", Titel: e.Zuordnung.String(), Code: e.Code, Anzahl: len(e.Fragen), Adresse: basis + einreichSeite, Toene: s.effekte.Toene}
			}
			return ansicht{Phase: "bereit", Toene: s.effekte.Toene, Effekte: s.effekte.Bilder}
		}
		a := s.spiel.beamerAnsicht()
		a.Toene, a.Effekte = s.effekte.Toene, s.effekte.Bilder
		a.Adresse = basis + "/schueler"
		return a
	})
}

func (s *Server) lehrkraftLive(w http.ResponseWriter, r *http.Request) {
	basis := s.basis(r)
	s.live(w, r, func() ansicht {
		if !s.angemeldet(r) {
			return ansicht{Phase: "anmelden"}
		}
		if s.spiel == nil {
			a := ansicht{Phase: "bereit", Ordner: s.quizOrdner,
				Eingereicht: len(s.einreichung.Fragen), Einreichen: s.einreichung.Offen}
			liste, err := quizListe(s.quizOrdner)
			if err != nil {
				a.Fehler = "Der Ordner mit den Quizzen ist nicht lesbar: " + err.Error()
			}
			a.Quizze = liste
			return a
		}
		a := s.spiel.lehrkraftAnsicht()
		a.Toene, a.Effekte = s.effekte.Toene, s.effekte.Bilder
		a.Adresse = basis + "/schueler"
		a.Pausiert = s.spiel.automatik.pausiert
		a.AutoAufloesen, a.AutoWeiter = s.effekte.Aufloesen, s.effekte.Weiter
		a.Klassen, a.KlasseID = s.sitzungen[keks(r, keksLehrkraft)].klassen, s.spiel.klasse.ID
		return a
	})
}

// ---------- Schüler ----------

func (s *Server) beitreten(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Code, Name string }
	if !lesen(w, r, &ein) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.spiel == nil {
		ablehnen(w, http.StatusConflict, "Gerade läuft kein Quiz. Warte, bis deine Lehrkraft eines startet.")
		return
	}
	token := keks(r, keksSchueler)
	k := s.kindVon(token)
	// Ein entferntes Kind braucht den Code, darum hier nur Klassen ohne Kinderliste
	ohneCode := s.ohneCode(k) && k.name == ""
	if !ohneCode && strings.Join(strings.Fields(ein.Code), "") != s.spiel.Code {
		ablehnen(w, http.StatusForbidden, "Dieser Code stimmt nicht. Schau noch einmal nach vorne.")
		return
	}
	// Doppelt getippt oder schon dabei: nicht noch einmal anlegen
	if s.spiel.nachToken(token) == nil {
		var t *Teilnehmer
		var err error
		if k != nil && k.name != "" {
			t, err = s.spiel.kindBeitreten(k, token)
		} else {
			t, err = s.spiel.beitreten(ein.Name)
		}
		if err != nil {
			ablehnen(w, http.StatusConflict, err.Error())
			return
		}
		t.ohneCode = ohneCode
		if k != nil {
			t.token = token // die Anmeldung der Zentrale gilt auch für das nächste Quiz
		}
		keksSetzen(w, keksSchueler, t.token)
		s.melden()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) antwort(w http.ResponseWriter, r *http.Request) {
	var ein struct {
		Frage int
		Wahl  []int
		Text  string
	}
	if !lesen(w, r, &ein) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var t *Teilnehmer
	if s.spiel != nil {
		t = s.spiel.nachToken(keks(r, keksSchueler))
	}
	if t == nil {
		ablehnen(w, http.StatusForbidden, "Du bist nicht mehr im Quiz. Tritt bitte neu bei.")
		return
	}
	if err := s.spiel.antwortVon(t, ein.Frage, ein.Wahl, ein.Text); err != nil {
		ablehnen(w, http.StatusConflict, err.Error())
		return
	}
	s.melden()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---------- Lehrkraft ----------

// angemeldet braucht die gehaltene Sperre. Nach einer neuen PIN gelten alte Anmeldungen mit PIN nicht mehr.
func (s *Server) angemeldet(r *http.Request) bool {
	l, ok := s.sitzungen[keks(r, keksLehrkraft)]
	if !l.bis.IsZero() {
		return time.Now().Before(l.bis)
	}
	return ok && l.pinKennung != "" && l.pinKennung == s.pin.kennung()
}

// nurLehrkraft prüft die Anmeldung und hält während der Aktion die Sperre.
func (s *Server) nurLehrkraft(aktion http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		darf := s.angemeldet(r)
		s.mu.Unlock()
		if !darf {
			ablehnen(w, http.StatusUnauthorized, "Bitte neu anmelden.")
			return
		}
		// Ohne Sperre lesen: Ein langsam hochgeladenes Bild soll kein laufendes Quiz anhalten
		inhalt, err := io.ReadAll(r.Body)
		if err != nil {
			text := "Die Anfrage kam nicht vollständig an."
			if zuGross := (*http.MaxBytesError)(nil); errors.As(err, &zuGross) {
				text = "Das ist zu groß zum Speichern."
			}
			ablehnen(w, http.StatusBadRequest, text)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(inhalt))
		s.mu.Lock()
		defer s.mu.Unlock()
		aktion(w, r)
	}
}

func (s *Server) anmelden(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Pin, Schluessel string }
	if !lesen(w, r, &ein) {
		return
	}
	if ein.Schluessel != "" {
		s.mu.Lock()
		defer s.mu.Unlock()
		// Der Schlüssel kommt beim Start mit dem Browserfenster und gilt einmal
		if s.startschluessel == "" || ein.Schluessel != s.startschluessel {
			ablehnen(w, http.StatusUnauthorized, "Bitte mit der PIN anmelden.")
			return
		}
		s.startschluessel = ""
		s.sitzungAnlegen(w)
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if err := s.versuchZaehlen(ip); err != nil {
		ablehnen(w, http.StatusTooManyRequests, err.Error())
		return
	}
	if !s.pin.pruefen(ein.Pin) { // ohne Sperre: Das Rechnen dauert absichtlich etwas
		ablehnen(w, http.StatusUnauthorized, "Diese PIN stimmt nicht.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.fehlversuch, ip)
	s.sitzungAnlegen(w)
}

// versuchZaehlen zählt vor der Prüfung, damit auch gleichzeitige Versuche nicht durchrutschen.
func (s *Server) versuchZaehlen(ip string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	jetzt := time.Now()
	v := s.fehlversuch[ip]
	if v == nil {
		v = &versuche{}
		s.fehlversuch[ip] = v
	}
	if v.anzahl >= maxFehlversuche {
		if jetzt.Before(v.bis) {
			return errors.New("Zu viele Versuche. Bitte eine halbe Minute warten.")
		}
		v.anzahl = 0
	}
	v.anzahl++
	v.bis = jetzt.Add(sperrzeit)
	return nil
}

func (s *Server) sitzungAnlegen(w http.ResponseWriter) {
	token := zufallsText()
	s.sitzungen[token] = lehrSitzung{pinKennung: s.pin.kennung()}
	keksSetzen(w, keksLehrkraft, token)
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) abmelden(w http.ResponseWriter, r *http.Request) {
	delete(s.sitzungen, keks(r, keksLehrkraft))
	s.melden()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Datei string }
	if !lesen(w, r, &ein) {
		return
	}
	if s.spiel != nil {
		ablehnen(w, http.StatusConflict, "Es läuft schon ein Quiz. Bitte erst beenden.")
		return
	}
	liste, _ := quizListe(s.quizOrdner)
	for _, e := range liste {
		if e.Datei == ein.Datei && e.Fehler == "" {
			s.spiel = neuesSpiel(e.quiz)
			if klassen := s.sitzungen[keks(r, keksLehrkraft)].klassen; len(klassen) == 1 {
				s.spiel.klasse = klassen[0]
			}
			s.melden()
			antworten(w, http.StatusOK, map[string]bool{"ok": true})
			return
		}
	}
	ablehnen(w, http.StatusNotFound, "Dieses Quiz gibt es nicht (mehr) oder es enthält einen Fehler.")
}

func (s *Server) weiter(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Stand string }
	if !lesen(w, r, &ein) {
		return
	}
	// Mit dem Stand überspringt ein Doppelklick keine Frage
	if s.spiel != nil && ein.Stand == s.spiel.stand() {
		s.weiterschalten()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

// weiterschalten geht einen Schritt vor, von Hand oder von selbst. Braucht die gehaltene Sperre.
func (s *Server) weiterschalten() {
	s.spiel.weiter()
	s.aufdeckenPlanen()
	s.weckerStellen()
	s.melden()
}

func (s *Server) beenden(w http.ResponseWriter, r *http.Request) {
	s.spiel = nil // Namen und Antworten sind damit gelöscht
	s.aufdeckenPlanen()
	s.melden()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) entfernen(w http.ResponseWriter, r *http.Request) {
	var ein struct{ ID int }
	if !lesen(w, r, &ein) {
		return
	}
	if s.spiel != nil {
		for _, t := range s.spiel.teilnehmer {
			if t.ID == ein.ID && t.kind != "" {
				s.spiel.entfernt[t.kind] = true
			}
		}
		s.spiel.entfernen(ein.ID)
		s.melden()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) gelten(w http.ResponseWriter, r *http.Request) {
	var ein struct {
		ID    int
		Stand string
	}
	if !lesen(w, r, &ein) {
		return
	}
	if s.spiel != nil && ein.Stand == s.spiel.stand() {
		s.spiel.gelten(ein.ID)
		s.melden()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}
