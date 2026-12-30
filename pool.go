package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"unicode/utf8"
)

// Die Klasse reicht eigene Fragen ein, die Lehrkraft prüft sie. Angenommene kommen in den Fragenpool,
// abgelehnte werden gelöscht. Beides liegt neben dem Quiz-Ordner:
//
//	fragenpool.txt    geprüfte Fragen im Format einer Quiz-Datei, dazu „Fach:“, „Klasse:“ und „Thema:“
//	eingereicht.json  ungeprüfte Fragen. Nur hier steht ein Name, und nur bis zur Entscheidung.
const (
	poolDatei        = "fragenpool.txt"
	eingereichtDatei = "eingereicht.json"
	maxEingereicht   = 300
	maxZuordnung     = 60
	maxFrageGroesse  = 32 << 10
)

type eingereichteFrage struct {
	ID    string       `json:"id"`
	Name  string       `json:"name"` // freiwillig
	Frage frageEingabe `json:"frage"`
}

type einreichung struct {
	Offen     bool                `json:"offen"`
	Code      string              `json:"code"`
	Zuordnung                     // bekommt jede neue Frage
	Fragen    []eingereichteFrage `json:"fragen"`
}

func (s *Server) daneben(datei string) string {
	return filepath.Join(filepath.Dir(s.quizOrdner), datei)
}

// einreichungLaden läuft einmal beim Start. Eine beschädigte Datei bleibt unangetastet.
func (s *Server) einreichungLaden() {
	roh, err := os.ReadFile(s.daneben(eingereichtDatei))
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err == nil {
		err = json.Unmarshal(roh, &s.einreichung)
	}
	if err != nil {
		s.einreichung = einreichung{}
		s.einreichFehler = fmt.Errorf("die Datei %s ist nicht lesbar: %w. Bitte reparieren oder löschen und das Quiz-Programm neu starten", eingereichtDatei, err)
	}
}

// einreichungSetzen übernimmt den neuen Stand erst, wenn er auf der Platte liegt.
func (s *Server) einreichungSetzen(neu einreichung) error {
	if s.einreichFehler != nil {
		return s.einreichFehler
	}
	roh, err := json.MarshalIndent(neu, "", "  ")
	if err == nil {
		err = dateiSchreiben(s.daneben(eingereichtDatei), roh)
	}
	if err == nil {
		s.einreichung = neu
		s.melden()
	}
	return err
}

// ---------- Schüler ----------

func (s *Server) einreichenInfo(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	antworten(w, http.StatusOK, map[string]any{"offen": s.einreichung.Offen,
		"fach": s.einreichung.Fach, "klasse": s.einreichung.Klasse, "thema": s.einreichung.Thema})
}

// vonSchuelern lässt nur durch, was die Lehrkraft in Ruhe prüfen kann: kurze Texte, keine Bilder und Töne, keine Notizen.
func (e frageEingabe) vonSchuelern() (frageEingabe, error) {
	sauber := frageEingabe{Typ: e.Typ, Text: nameSaeubern(e.Text), Richtig: e.Richtig,
		Zahl: e.Zahl, Toleranz: e.Toleranz, Einheit: nameSaeubern(e.Einheit)}
	for _, a := range e.Antworten {
		sauber.Antworten = append(sauber.Antworten, nameSaeubern(a))
	}
	for _, l := range e.Links {
		sauber.Links = append(sauber.Links, nameSaeubern(l))
	}
	for _, l := range e.Loesungen {
		sauber.Loesungen = append(sauber.Loesungen, nameSaeubern(l))
	}
	f, err := sauber.frage()
	if err != nil {
		return sauber, err
	}
	zuLang := func(max int, texte ...string) bool {
		return slices.ContainsFunc(texte, func(t string) bool { return utf8.RuneCountInString(t) > max })
	}
	switch {
	case zuLang(500, f.Text):
		err = errors.New("Die Frage ist zu lang.")
	case zuLang(200, f.Antworten...), zuLang(200, f.Links...):
		err = errors.New("Eine Antwort ist zu lang.")
	case zuLang(maxEingabe, f.Loesungen...):
		err = fmt.Errorf("Eine Antwort zum Eintippen darf höchstens %d Zeichen haben.", maxEingabe)
	case zuLang(20, f.Einheit):
		err = errors.New("Die Einheit ist zu lang.")
	case len(f.Loesungen) > 10:
		err = errors.New("Mehr als 10 Schreibweisen gehen nicht.")
	}
	return eingabeAus(*f), err
}

func (s *Server) einreichen(w http.ResponseWriter, r *http.Request) {
	var ein struct {
		Code, Name string
		Frage      frageEingabe
	}
	if !lesen(w, r, &ein) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.einreichung.Offen {
		ablehnen(w, http.StatusConflict, "Gerade kannst du keine Fragen einreichen. Frag deine Lehrkraft.")
		return
	}
	if nameSaeubern(ein.Code) != s.einreichung.Code {
		ablehnen(w, http.StatusForbidden, "Dieser Code stimmt nicht. Frag deine Lehrkraft nach dem Code zum Einreichen.")
		return
	}
	name := nameSaeubern(ein.Name)
	if utf8.RuneCountInString(name) > maxName {
		ablehnen(w, http.StatusUnprocessableEntity, "Der Name darf höchstens 20 Zeichen lang sein.")
		return
	}
	frage, err := ein.Frage.vonSchuelern()
	if err != nil {
		ablehnen(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	frage.Zuordnung = s.einreichung.Zuordnung
	neu := s.einreichung
	// Doppelt abgeschickt: nicht noch einmal anlegen
	if !slices.ContainsFunc(neu.Fragen, func(e eingereichteFrage) bool { return e.Name == name && gleicheFrage(e.Frage, frage) }) {
		if len(neu.Fragen) >= maxEingereicht {
			ablehnen(w, http.StatusConflict, "Es warten schon sehr viele Fragen. Deine Lehrkraft muss erst einige prüfen.")
			return
		}
		neu.Fragen = append(slices.Clone(neu.Fragen), eingereichteFrage{ID: zufallsText(), Name: name, Frage: frage})
		if err := s.einreichungSetzen(neu); err != nil {
			ablehnen(w, http.StatusInternalServerError, "Deine Frage ließ sich nicht speichern. Sag bitte deiner Lehrkraft Bescheid.")
			return
		}
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

func gleicheFrage(a, b frageEingabe) bool {
	x, err1 := a.frage()
	y, err2 := b.frage()
	return err1 == nil && err2 == nil && reflect.DeepEqual(x, y)
}

// ---------- Fragenpool ----------

func (s *Server) poolLesen() (*Quiz, error) {
	roh, err := os.ReadFile(s.daneben(poolDatei))
	if errors.Is(err, fs.ErrNotExist) {
		return &Quiz{Titel: "Fragenpool"}, nil
	}
	if err != nil {
		return nil, err
	}
	q, err := fragenLesen(roh, true)
	if err != nil {
		return nil, fmt.Errorf("In der Datei %s steckt ein Fehler. Bitte dort beheben: %w", poolDatei, err)
	}
	return q, nil
}

func (s *Server) poolSchreiben(q *Quiz) error {
	pfad := s.daneben(poolDatei)
	if len(q.Fragen) == 0 { // eine Datei ohne Fragen wäre nicht lesbar
		if err := os.Remove(pfad); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	return dateiSchreiben(pfad, quizSchreiben(q))
}

// poolKennung ändert sich mit dem Inhalt. So überschreibt ein alter Stand keine neuere Änderung.
func poolKennung(f Frage) string {
	return pruefsumme(quizSchreiben(&Quiz{Fragen: []Frage{f}}))[:16]
}

func poolStelle(q *Quiz, id string) int {
	return slices.IndexFunc(q.Fragen, func(f Frage) bool { return poolKennung(f) == id })
}

type poolFrage struct {
	ID    string       `json:"id"`
	Frage frageEingabe `json:"frage"`
}

// fragenLaden liefert alles für die Seite „Fragen der Klasse“ und für die Auswahl im Frageneditor.
func (s *Server) fragenLaden(w http.ResponseWriter, r *http.Request) {
	e := s.einreichung
	liste, pool := e.Fragen, []poolFrage{}
	if liste == nil {
		liste = []eingereichteFrage{}
	}
	fehler := ""
	if s.einreichFehler != nil {
		fehler = s.einreichFehler.Error()
	}
	q, err := s.poolLesen()
	if err != nil {
		fehler = err.Error()
	} else {
		for _, f := range q.Fragen {
			pool = append(pool, poolFrage{poolKennung(f), eingabeAus(f)})
		}
	}
	antworten(w, http.StatusOK, map[string]any{"offen": e.Offen, "code": e.Code, "fach": e.Fach, "klasse": e.Klasse, "thema": e.Thema,
		"adresse": s.basis(r) + einreichSeite, "eingereicht": liste, "pool": pool, "fehler": fehler})
}

// einreichenSchalten öffnet oder schließt das Einreichen. Jedes Öffnen hat einen neuen Code.
func (s *Server) einreichenSchalten(w http.ResponseWriter, r *http.Request) {
	var ein struct {
		Offen bool
		Zuordnung
	}
	if !lesen(w, r, &ein) {
		return
	}
	neu := s.einreichung
	if ein.Offen && !neu.Offen {
		z := ein.Zuordnung.sauber()
		if err := z.pruefen(); err != nil {
			ablehnen(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		neu.Code, neu.Zuordnung = zufallsZiffern(4), z
	}
	neu.Offen = ein.Offen
	if err := s.einreichungSetzen(neu); err != nil {
		ablehnen(w, http.StatusInternalServerError, "Das hat nicht geklappt: "+err.Error())
		return
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

const schonGeprueft = "Diese Frage ist schon geprüft. Lade die Seite neu."

func (s *Server) ohneEingereichte(id string) (einreichung, bool) {
	neu := s.einreichung
	neu.Fragen = slices.DeleteFunc(slices.Clone(neu.Fragen), func(e eingereichteFrage) bool { return e.ID == id })
	return neu, len(neu.Fragen) < len(s.einreichung.Fragen)
}

func (z Zuordnung) pruefen() error {
	for _, text := range []string{z.Fach, z.Klasse, z.Thema} {
		if utf8.RuneCountInString(text) > maxZuordnung {
			return fmt.Errorf("Fach, Klasse und Thema dürfen je höchstens %d Zeichen haben", maxZuordnung)
		}
	}
	return nil
}

// geprueft wandelt die Frage der Lehrkraft um und meldet Fehler selbst.
func (s *Server) geprueft(w http.ResponseWriter, e *frageEingabe) *Frage {
	f, err := e.frage()
	if err == nil && f.Bild != "" {
		if _, _, fehler := s.bildLesen(f.Bild); fehler != nil {
			err = errors.New("Das Bild fehlt. Bitte neu auswählen")
		}
	}
	if err == nil && f.Ton != "" {
		if _, _, fehler := s.tonLesen(f.Ton); fehler != nil {
			err = errors.New("Der Ton fehlt. Bitte neu auswählen")
		}
	}
	if err == nil {
		err = f.Zuordnung.pruefen()
	}
	if err != nil {
		ablehnen(w, http.StatusUnprocessableEntity, err.Error())
		return nil
	}
	return f
}

// aufnehmen übernimmt eine eingereichte Frage, wie die Lehrkraft sie geändert hat. Der Name fällt weg.
func (s *Server) aufnehmen(w http.ResponseWriter, r *http.Request) {
	var ein poolFrage
	if !lesen(w, r, &ein) {
		return
	}
	neu, da := s.ohneEingereichte(ein.ID)
	if !da {
		ablehnen(w, http.StatusNotFound, schonGeprueft)
		return
	}
	f := s.geprueft(w, &ein.Frage)
	if f == nil {
		return
	}
	q, err := s.poolLesen()
	// Erst in den Pool, dann aus der Liste: So geht bei einem Fehler nichts verloren
	if err == nil && poolStelle(q, poolKennung(*f)) < 0 {
		q.Fragen = append(q.Fragen, *f)
		err = s.poolSchreiben(q)
	}
	if err == nil {
		err = s.einreichungSetzen(neu)
	}
	if err != nil {
		ablehnen(w, http.StatusInternalServerError, "Das Aufnehmen hat nicht geklappt: "+err.Error())
		return
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) einreichungAblehnen(w http.ResponseWriter, r *http.Request) {
	var ein struct{ ID string }
	if !lesen(w, r, &ein) {
		return
	}
	if neu, da := s.ohneEingereichte(ein.ID); da {
		if err := s.einreichungSetzen(neu); err != nil {
			ablehnen(w, http.StatusInternalServerError, "Das Ablehnen hat nicht geklappt: "+err.Error())
			return
		}
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) poolAendern(w http.ResponseWriter, r *http.Request) {
	s.poolStelleAendern(w, r, false)
}
func (s *Server) poolLoeschen(w http.ResponseWriter, r *http.Request) {
	s.poolStelleAendern(w, r, true)
}

func (s *Server) poolStelleAendern(w http.ResponseWriter, r *http.Request, weg bool) {
	var ein poolFrage
	if !lesen(w, r, &ein) {
		return
	}
	q, err := s.poolLesen()
	if err != nil {
		ablehnen(w, http.StatusConflict, err.Error())
		return
	}
	i := poolStelle(q, ein.ID)
	if i < 0 {
		ablehnen(w, http.StatusNotFound, "Diese Frage wurde inzwischen geändert oder gelöscht. Lade die Seite neu.")
		return
	}
	if weg {
		q.Fragen = slices.Delete(q.Fragen, i, i+1)
	} else {
		f := s.geprueft(w, &ein.Frage)
		if f == nil {
			return
		}
		q.Fragen[i] = *f
	}
	if err := s.poolSchreiben(q); err != nil {
		ablehnen(w, http.StatusInternalServerError, "Das Speichern hat nicht geklappt: "+err.Error())
		return
	}
	s.dateienAufraeumen()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}
