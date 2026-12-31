package main

import (
	"encoding/json"
	"net/http"
	"os"
)

const effekteDatei = "effekte.json"

// effekte sind die beiden Schalter der Lehrkraft. Sie gelten für alle Quizze und bleiben nach einem Neustart.
type effekte struct {
	Toene  bool `json:"toene"`  // auf dem Beamer
	Bilder bool `json:"bilder"` // Bewegung, Konfetti und die Pause vor der Lösung
}

// effekteLaden läuft einmal beim Start. Ohne lesbare Datei ist alles an.
func (s *Server) effekteLaden() {
	s.effekte = effekte{Toene: true, Bilder: true}
	roh, err := os.ReadFile(s.daneben(effekteDatei))
	if err == nil && json.Unmarshal(roh, &s.effekte) != nil {
		s.effekte = effekte{Toene: true, Bilder: true}
	}
}

func (s *Server) effekteSetzen(w http.ResponseWriter, r *http.Request) {
	neu := s.effekte // was fehlt, bleibt
	if !lesen(w, r, &neu) {
		return
	}
	s.effekte = neu // gilt auch, wenn das Speichern scheitert
	s.melden()
	roh, err := json.Marshal(neu)
	if err == nil {
		err = dateiSchreiben(s.daneben(effekteDatei), roh)
	}
	if err != nil {
		ablehnen(w, http.StatusInternalServerError, "Umgeschaltet, aber nur bis zum nächsten Start: "+err.Error())
		return
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}
