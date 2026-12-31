package main

import (
	"net/http"
	"slices"
)

// Demo: Die Lehrkraft geht ein Quiz vor dem Unterricht allein durch und sieht dabei Beamer und
// Schülergerät. Dafür gibt es wie beim Üben ein eigenes kleines Spiel mit ihr als einziger
// Teilnehmerin. Ein laufendes Quiz merkt davon nichts, und von selbst geht hier nichts weiter.

const maxDemos = 10 // Die älteste fällt weg, wenn mehr offen sind

type demo struct {
	id    string
	spiel *Spiel
	ich   *Teilnehmer
}

type demoFrage struct {
	Text string `json:"text"`
	Zeit int    `json:"zeit"` // Sekunden, 0: ohne
	// Beim Eintippen alles, was gilt. Der Beamer zeigt nur die erste Lösung.
	Loesungen []string `json:"loesungen,omitempty"`
}

type demoStand struct {
	Nr         int  `json:"nr"`
	Loesung    bool `json:"loesung"`
	Teile      int  `json:"teile"` // Bild aufdecken, sonst 0
	Aufgedeckt int  `json:"aufgedeckt"`
}

func (d *demo) stand() demoStand {
	st := demoStand{Nr: d.spiel.nr, Loesung: d.spiel.phase == phaseAufloesung}
	if d.spiel.frage().Aufdecken != 0 {
		st.Teile, st.Aufgedeckt = aufdeckTeile, d.spiel.aufgedeckt
	}
	return st
}

func (s *Server) demoStarten(w http.ResponseWriter, r *http.Request) {
	var ein struct {
		Datei string
		Frage int // ab 0
	}
	if !lesen(w, r, &ein) {
		return
	}
	e := s.quizEintrag(ein.Datei)
	if e == nil || e.Fehler != "" {
		ablehnen(w, http.StatusNotFound, "Dieses Quiz gibt es nicht (mehr) oder es enthält einen Fehler.")
		return
	}
	spiel := neuesSpiel(e.quiz)
	spiel.Code = "Demo" // damit niemand versucht beizutreten
	ich, err := spiel.beitreten("Demo")
	if err != nil {
		ablehnen(w, http.StatusConflict, err.Error())
		return
	}
	d := &demo{id: zufallsText(), spiel: spiel, ich: ich}
	if ein.Frage > 0 && ein.Frage < len(e.quiz.Fragen) {
		spiel.nr = ein.Frage
	}
	spiel.frageZeigen()
	if s.demos = append(s.demos, d); len(s.demos) > maxDemos {
		s.demos = slices.Delete(s.demos, 0, 1)
	}
	fragen := []demoFrage{}
	for nr, f := range e.quiz.Fragen {
		fragen = append(fragen, demoFrage{f.Text, int(e.quiz.zeitlimit(nr).Seconds()), f.Loesungen})
	}
	antworten(w, http.StatusOK, map[string]any{"demo": d.id, "titel": e.quiz.Titel, "fragen": fragen, "stand": d.stand()})
}

// demoVon braucht die gehaltene Sperre.
func (s *Server) demoVon(id string) *demo {
	for _, d := range s.demos {
		if d.id == id {
			return d
		}
	}
	return nil
}

func demoFehlt(w http.ResponseWriter) {
	ablehnen(w, http.StatusNotFound, "Diese Demo ist nicht mehr offen. Bitte lade die Seite neu.")
}

// demoZeigen springt zu einer Frage oder ihrer Lösung oder deckt beim Bild weitere Teile auf.
func (s *Server) demoZeigen(w http.ResponseWriter, r *http.Request) {
	var ein struct {
		Demo       string
		Nr         int
		Loesung    bool
		Aufgedeckt int // 0: von vorn
	}
	if !lesen(w, r, &ein) {
		return
	}
	d := s.demoVon(ein.Demo)
	if d == nil {
		demoFehlt(w)
		return
	}
	if ein.Nr < 0 || ein.Nr >= len(d.spiel.quiz.Fragen) {
		ablehnen(w, http.StatusBadRequest, "Diese Frage gibt es nicht.")
		return
	}
	switch {
	case ein.Aufgedeckt > 0:
		if ein.Nr == d.spiel.nr && d.spiel.frage().Aufdecken != 0 {
			d.spiel.aufgedeckt = min(ein.Aufgedeckt, aufdeckTeile)
		}
	case ein.Loesung:
		d.spiel.nr, d.spiel.phase = ein.Nr, phaseAufloesung
	default:
		d.spiel.nr = ein.Nr
		d.spiel.frageZeigen()
	}
	s.wecken()
	antworten(w, http.StatusOK, d.stand())
}

func (s *Server) demoAntwort(w http.ResponseWriter, r *http.Request) {
	var ein struct {
		Demo  string
		Frage int
		Wahl  []int
		Text  string
	}
	if !lesen(w, r, &ein) {
		return
	}
	d := s.demoVon(ein.Demo)
	if d == nil {
		demoFehlt(w)
		return
	}
	if err := d.spiel.antworten(d.ich, ein.Frage, ein.Wahl, ein.Text); err != nil {
		ablehnen(w, http.StatusConflict, err.Error())
		return
	}
	s.wecken()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

// demoLive zeigt dieselben Ansichten wie im Unterricht, nur aus dem Spiel der Demo.
func (s *Server) demoLive(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	darf, d := s.angemeldet(r), s.demoVon(r.URL.Query().Get("demo"))
	s.mu.Unlock()
	if !darf {
		ablehnen(w, http.StatusUnauthorized, "Bitte neu anmelden.")
		return
	}
	if d == nil {
		demoFehlt(w)
		return
	}
	if r.PathValue("seite") == "schueler" {
		s.live(w, r, func() ansicht { return d.spiel.schuelerAnsicht(d.ich) })
		return
	}
	adresse := s.basis(r) + "/schueler"
	s.live(w, r, func() ansicht {
		a := d.spiel.beamerAnsicht()
		a.Adresse = adresse
		return a
	})
}

// spielZuMarke findet das Spiel zu einem Bild oder Ton, auch in einer Demo. Braucht die gehaltene Sperre.
func (s *Server) spielZuMarke(name string) *Spiel {
	if s.spiel != nil {
		if spiel := s.spiel.zuMarke(name); spiel != nil {
			return spiel
		}
	}
	for _, d := range s.demos {
		if d.spiel.zuMarke(name) != nil {
			return d.spiel
		}
	}
	return nil
}

// einbettbar: Nur die Demo zeigt Beamer und Schülergerät in einem Rahmen auf der eigenen Seite.
func einbettbar(r *http.Request) bool {
	return r.URL.Query().Has("demo") && (r.URL.Path == "/beamer" || r.URL.Path == "/schueler")
}
