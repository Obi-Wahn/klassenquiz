package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	maxQuizGroesse = 1 << 20
	maxBildGroesse = 8 << 20
)

// frageEingabe ist eine Frage, wie der Editor sie schickt und bekommt. Zahlen sind Text („3,5“).
type frageEingabe struct {
	Typ       string   `json:"typ"`
	Text      string   `json:"text"`
	Bild      string   `json:"bild"`
	Antworten []string `json:"antworten"`
	Richtig   []int    `json:"richtig"`
	Zahl      string   `json:"zahl"`
	Toleranz  string   `json:"toleranz"` // leer: Die nächste Schätzung zählt
	Einheit   string   `json:"einheit"`
	Loesungen []string `json:"loesungen"`
	Zeit      int      `json:"zeit"` // Sekunden, 0: wie beim Quiz, -1: ohne
	Notizen   []string `json:"notizen"`

	Links      []string `json:"links"`
	Ton        string   `json:"ton"`
	TonGeraete bool     `json:"tonGeraete"`
	Aufdecken  string   `json:"aufdecken"` // Sekunden je Teil, „von Hand“ oder leer
	Zuordnung           // nur im Fragenpool
}

type quizEingabe struct {
	Datei   string         `json:"datei"` // leer: neues Quiz
	Stand   string         `json:"stand"` // Prüfsumme der Datei beim Öffnen
	Titel   string         `json:"titel"`
	Fach    string         `json:"fach"`
	Klasse  string         `json:"klasse"`
	Notizen []string       `json:"notizen"`
	Zeit    int            `json:"zeit"` // Sekunden, 0: ohne
	Fragen  []frageEingabe `json:"fragen"`
	// Schnelle richtige Antworten bringen keine zusätzlichen Punkte
	OhneTempo bool `json:"ohneTempo"`
}

func einzeilig(text string) string { return strings.Join(strings.Fields(text), " ") }

func notizenSaeubern(notizen []string) []string {
	var sauber []string
	for _, n := range notizen {
		sauber = append(sauber, "#"+strings.TrimPrefix(strings.TrimRight(strings.NewReplacer("\n", " ", "\r", " ").Replace(n), " \t"), "#"))
	}
	return sauber
}

func (e *frageEingabe) frage() (*Frage, error) {
	f := &Frage{Typ: e.Typ, Text: einzeilig(e.Text), Bild: e.Bild, Zeit: e.Zeit, Zuordnung: e.Zuordnung.sauber(), Notizen: notizenSaeubern(e.Notizen)}
	if f.Text == "" {
		return nil, errors.New("Hier fehlt der Text der Frage")
	}
	f.Ton, f.TonGeraete = e.Ton, e.TonGeraete && e.Ton != ""
	if e.Aufdecken != "" {
		var err error
		if f.Aufdecken, err = aufdeckenLesen(e.Aufdecken); err != nil {
			return nil, err
		}
	}
	if e.Zeit != 0 && e.Zeit != ohneZeitlimit && !zeitGueltig(e.Zeit) {
		return nil, errZeit
	}
	switch e.Typ {
	case typAuswahl:
		richtig := map[int]bool{}
		for _, i := range e.Richtig {
			richtig[i] = true
		}
		for i, a := range e.Antworten {
			a = einzeilig(a)
			if a == "" { // leere Felder fallen weg
				if richtig[i] {
					return nil, errors.New("Eine leere Antwort ist als richtig markiert")
				}
				continue
			}
			if richtig[i] {
				f.Richtig = append(f.Richtig, len(f.Antworten))
			}
			f.Antworten = append(f.Antworten, a)
		}
		if len(f.Antworten) > maxAntworten {
			return nil, fmt.Errorf("Mehr als %d Antworten gehen nicht", maxAntworten)
		}
		if len(f.Antworten) >= 2 && len(f.Richtig) == 0 {
			return nil, errors.New("Bitte die richtige Antwort ankreuzen")
		}
	case typWahrFalsch:
		if len(e.Richtig) != 1 || e.Richtig[0] < 0 || e.Richtig[0] > 1 {
			return nil, errors.New("Bitte „Wahr“ oder „Falsch“ auswählen")
		}
		wahrFalsch(f, e.Richtig[0] == 0)
	case typSchaetzen:
		var err error
		if f.Zahl, err = zahlLesen(e.Zahl); err != nil {
			return nil, fmt.Errorf("Richtige Zahl: %w", err)
		}
		if strings.TrimSpace(e.Toleranz) != "" {
			toleranz, err := zahlLesen(e.Toleranz)
			if err != nil {
				return nil, fmt.Errorf("Erlaubte Abweichung: %w", err)
			}
			f.Toleranz = &toleranz
		}
		f.Einheit = einzeilig(e.Einheit)
	case typText:
		for _, l := range e.Loesungen {
			if l = einzeilig(l); l != "" {
				f.Loesungen = append(f.Loesungen, l)
			}
		}
		if len(f.Loesungen) == 0 {
			return nil, errors.New("Hier fehlt die richtige Antwort")
		}
	case typReihenfolge, typZuordnen:
		if err := e.ordnenAusEditor(f); err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("Diese Frageart gibt es nicht")
	}
	return f, f.pruefen()
}

func eingabeAus(f Frage) frageEingabe {
	e := frageEingabe{Typ: f.Typ, Text: f.Text, Bild: f.Bild, Zeit: f.Zeit, Antworten: f.Antworten, Richtig: f.Richtig,
		Einheit: f.Einheit, Loesungen: f.Loesungen, Notizen: f.Notizen, Zuordnung: f.Zuordnung,
		Links: f.Links, Ton: f.Ton, TonGeraete: f.TonGeraete}
	if f.Aufdecken != 0 {
		e.Aufdecken = aufdeckenText(f.Aufdecken)
	}
	if f.Typ == typSchaetzen {
		e.Zahl = zahlText(f.Zahl)
		if f.Toleranz != nil {
			e.Toleranz = zahlText(*f.Toleranz)
		}
	}
	return e
}

func pruefsumme(roh []byte) string {
	summe := sha256.Sum256(roh)
	return hex.EncodeToString(summe[:])
}

// quizPfad lässt nur Dateien zu, die auch in der Liste stehen.
func (s *Server) quizPfad(datei string) (string, bool) {
	liste, _ := quizListe(s.quizOrdner)
	for _, e := range liste {
		if e.Datei == datei {
			return filepath.Join(s.quizOrdner, datei), true
		}
	}
	return "", false
}

const quizFehlt = "Dieses Quiz gibt es nicht mehr."

func (s *Server) quizLaden(w http.ResponseWriter, r *http.Request) {
	datei := r.URL.Query().Get("datei")
	pfad, da := s.quizPfad(datei)
	if !da {
		ablehnen(w, http.StatusNotFound, quizFehlt)
		return
	}
	roh, err := os.ReadFile(pfad)
	if err != nil {
		ablehnen(w, http.StatusInternalServerError, "Die Datei ist nicht lesbar: "+err.Error())
		return
	}
	q, err := quizLesen(roh)
	if err != nil {
		ablehnen(w, http.StatusConflict, "In der Datei "+datei+" steckt ein Fehler. Bitte dort beheben: "+err.Error())
		return
	}
	e := quizEingabeAus(q)
	e.Datei, e.Stand = datei, pruefsumme(roh)
	if e.Titel == "" {
		e.Titel = strings.TrimSuffix(datei, filepath.Ext(datei))
	}
	antworten(w, http.StatusOK, e)
}

func quizEingabeAus(q *Quiz) quizEingabe {
	e := quizEingabe{Titel: q.Titel, Fach: q.Fach, Klasse: q.Klasse, Notizen: q.Notizen, Zeit: q.Zeit, OhneTempo: q.OhneTempo, Fragen: []frageEingabe{}}
	for _, f := range q.Fragen {
		e.Fragen = append(e.Fragen, eingabeAus(f))
	}
	return e
}

// quizAus prüft, was der Editor schickt. Liegt ein Fehler an einer Frage, ist nr ihre Stelle, sonst -1.
func (s *Server) quizAus(ein *quizEingabe, mitDateien bool) (q *Quiz, nr int, err error) {
	q = &Quiz{Titel: einzeilig(ein.Titel), Fach: einzeilig(ein.Fach), Klasse: klasseSaeubern(ein.Klasse), Notizen: notizenSaeubern(ein.Notizen), Zeit: ein.Zeit, OhneTempo: ein.OhneTempo}
	if q.Zeit != 0 && !zeitGueltig(q.Zeit) {
		return nil, -1, fmt.Errorf("%w.", errZeit)
	}
	for i := range ein.Fragen {
		f, err := ein.Fragen[i].frage()
		if err == nil && mitDateien && f.Bild != "" {
			if _, _, fehler := s.bildLesen(f.Bild); fehler != nil {
				err = errors.New("Das Bild fehlt. Bitte neu auswählen")
			}
		}
		if err == nil && mitDateien && f.Ton != "" {
			if _, _, fehler := s.tonLesen(f.Ton); fehler != nil {
				err = errors.New("Der Ton fehlt. Bitte neu auswählen")
			}
		}
		if err != nil {
			return nil, i, err
		}
		f.Zuordnung = Zuordnung{} // gehört zum Fragenpool, das Quiz hat seine eigene
		q.Fragen = append(q.Fragen, *f)
	}
	return q, -1, nil
}

func (s *Server) quizSpeichern(w http.ResponseWriter, r *http.Request) {
	var ein quizEingabe
	if !lesen(w, r, &ein) {
		return
	}
	q, nr, err := s.quizAus(&ein, true)
	if err != nil && nr >= 0 {
		antworten(w, http.StatusUnprocessableEntity, map[string]any{"fehler": err.Error(), "frage": nr})
		return
	}
	if err != nil {
		ablehnen(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if q.Titel == "" {
		ablehnen(w, http.StatusUnprocessableEntity, "Bitte gib dem Quiz einen Titel.")
		return
	}
	if len(q.Fragen) == 0 {
		ablehnen(w, http.StatusUnprocessableEntity, "Das Quiz braucht mindestens eine Frage.")
		return
	}

	pfad := ""
	if ein.Datei == "" {
		ein.Datei = s.freierName(q.Titel)
		pfad = filepath.Join(s.quizOrdner, ein.Datei)
	} else {
		var da bool
		if pfad, da = s.quizPfad(ein.Datei); !da {
			ablehnen(w, http.StatusNotFound, quizFehlt)
			return
		}
		alt, err := os.ReadFile(pfad)
		if err != nil || pruefsumme(alt) != ein.Stand {
			ablehnen(w, http.StatusConflict, "Dieses Quiz wurde inzwischen an anderer Stelle geändert. Öffne es neu, damit nichts verloren geht.")
			return
		}
	}
	roh := quizSchreiben(q)
	if err := dateiSchreiben(pfad, roh); err != nil {
		ablehnen(w, http.StatusInternalServerError, "Das Speichern hat nicht geklappt: "+err.Error())
		return
	}
	s.dateienAufraeumen()
	s.melden()
	antworten(w, http.StatusOK, map[string]string{"datei": ein.Datei, "stand": pruefsumme(roh)})
}

func (s *Server) quizLoeschen(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Datei string }
	if !lesen(w, r, &ein) {
		return
	}
	pfad, da := s.quizPfad(ein.Datei)
	if da {
		if err := os.Remove(pfad); err != nil {
			ablehnen(w, http.StatusInternalServerError, "Das Löschen hat nicht geklappt: "+err.Error())
			return
		}
		s.dateienAufraeumen()
	}
	s.melden()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

// dateiSchreiben ersetzt eine Datei erst, wenn die neue vollständig ist.
func dateiSchreiben(pfad string, roh []byte) error {
	neben := filepath.Join(filepath.Dir(pfad), "."+filepath.Base(pfad)+".neu")
	if err := os.WriteFile(neben, roh, 0o644); err != nil {
		return err
	}
	if err := os.Rename(neben, pfad); err != nil {
		os.Remove(neben)
		return err
	}
	return nil
}

var keinName = regexp.MustCompile(`[^a-z0-9]+`)

func (s *Server) freierName(titel string) string {
	name := strings.Trim(keinName.ReplaceAllString(umlaute.Replace(strings.ToLower(titel)), "-"), "-")
	name = strings.TrimRight("quiz-"+name[:min(len(name), 40)], "-") // „quiz-“ vorn: „con.txt“ geht unter Windows nicht
	for i := 1; ; i++ {
		datei := name + ".txt"
		if i > 1 {
			datei = fmt.Sprintf("%s-%d.txt", name, i)
		}
		if _, err := os.Lstat(filepath.Join(s.quizOrdner, datei)); os.IsNotExist(err) {
			return datei
		}
	}
}

// ---------- Bilder ----------

var bildtypen = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif"}

func (s *Server) bildLesen(name string) (roh []byte, typ string, err error) {
	if !dateinameGueltig(name) {
		return nil, "", errors.New("ungültiger Bildname")
	}
	if roh, err = os.ReadFile(filepath.Join(s.quizOrdner, bilderOrdner, name)); err != nil {
		return nil, "", err
	}
	typ = http.DetectContentType(roh)
	if bildtypen[typ] == "" {
		return nil, "", errors.New("kein Bild")
	}
	return roh, typ, nil
}

func (s *Server) bildSenden(w http.ResponseWriter, name string) {
	roh, typ, err := s.bildLesen(name)
	if err != nil {
		http.Error(w, "Bild nicht gefunden", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Write(roh)
}

// bildDerFrage zeigt der Klasse nur das Bild der laufenden Frage, beim Üben das der eigenen.
func (s *Server) bildDerFrage(w http.ResponseWriter, r *http.Request) {
	name := ""
	var sichtbar []int
	s.mu.Lock()
	if s.spiel != nil {
		if spiel := s.spiel.zuMarke(r.PathValue("name")); spiel != nil {
			name, sichtbar = spiel.frage().Bild, spiel.sichtbar()
		}
	}
	s.mu.Unlock()
	if sichtbar != nil {
		roh, _, err := s.bildLesen(name)
		if err == nil {
			roh, err = s.verdeckteBilder.holen(name, roh, sichtbar)
		}
		if err != nil { // nie ersatzweise das ganze Bild zeigen
			http.Error(w, "Bild nicht lesbar", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "private, max-age=3600") // die Zahl der Teile steht in der Adresse
		w.Write(roh)
		return
	}
	s.bildSenden(w, name)
}

func (s *Server) bildVorschau(w http.ResponseWriter, r *http.Request) {
	s.bildSenden(w, r.URL.Query().Get("name"))
}

func (s *Server) bildHochladen(w http.ResponseWriter, r *http.Request) {
	roh, err := io.ReadAll(r.Body)
	if err != nil {
		ablehnen(w, http.StatusBadRequest, "Das Bild kam nicht vollständig an.")
		return
	}
	endung := bildtypen[http.DetectContentType(roh)]
	if endung == "" {
		ablehnen(w, http.StatusUnprocessableEntity, "Diese Datei ist kein Bild (möglich sind JPG, PNG, WebP und GIF).")
		return
	}
	name, err := s.ablegen(bilderOrdner, "bild-", endung, roh)
	if err != nil {
		ablehnen(w, http.StatusInternalServerError, "Das Bild ließ sich nicht speichern: "+err.Error())
		return
	}
	antworten(w, http.StatusOK, map[string]string{"bild": name})
}

var hochgeladen = regexp.MustCompile(`^(bild|ton)-[0-9a-f]{20}\.[a-z0-9]+$`)

// dateienAufraeumen löscht hochgeladene Bilder und Töne, die weder ein Quiz noch der Fragenpool nennt. Von Hand abgelegte bleiben,
// ebenso Dateien des letzten Tages: Sie können zu einem noch nicht gespeicherten Quiz gehören.
func (s *Server) dateienAufraeumen() {
	var alt []string // Pfade
	for _, unter := range []string{bilderOrdner, tonOrdner} {
		ordner := filepath.Join(s.quizOrdner, unter)
		inhalt, _ := os.ReadDir(ordner)
		for _, d := range inhalt {
			info, err := d.Info()
			if err == nil && hochgeladen.MatchString(d.Name()) && time.Since(info.ModTime()) > 24*time.Hour {
				alt = append(alt, filepath.Join(ordner, d.Name()))
			}
		}
	}
	if len(alt) == 0 {
		return
	}
	// Rohtext statt Quiz: Auch eine Datei mit Fehlern kann eine davon noch brauchen
	var genannt strings.Builder
	dateien, err := os.ReadDir(s.quizOrdner)
	if err != nil {
		return
	}
	for _, d := range dateien {
		if d.IsDir() {
			continue
		}
		roh, err := os.ReadFile(filepath.Join(s.quizOrdner, d.Name()))
		if err != nil {
			return
		}
		genannt.Write(roh)
	}
	pool, err := os.ReadFile(s.daneben(poolDatei))
	if err != nil && !os.IsNotExist(err) {
		return
	}
	genannt.Write(pool)
	if s.spiel != nil {
		genannt.Write(quizSchreiben(s.spiel.quiz))
	}
	for _, pfad := range alt {
		if !strings.Contains(genannt.String(), filepath.Base(pfad)) {
			os.Remove(pfad)
		}
	}
}
