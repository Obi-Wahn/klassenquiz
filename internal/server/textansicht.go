package server

import (
	"errors"
	"fmt"
	"net/http"

	"klassenquiz/internal/quiz"
)

// alsText und ausText rechnen zwischen Feldern und Text um. Gespeichert wird dabei nichts.
func (s *Server) alsText(w http.ResponseWriter, r *http.Request) {
	var ein quiz.Eingabe
	if !lesen(w, r, &ein) {
		return
	}
	q, nr, err := s.quizAus(&ein, false)
	if err != nil {
		inhalt := map[string]any{"fehler": err.Error()}
		if nr >= 0 {
			inhalt["frage"] = nr
		}
		antworten(w, http.StatusUnprocessableEntity, inhalt)
		return
	}
	antworten(w, http.StatusOK, map[string]string{"text": string(quiz.Schreiben(q))})
}

func (s *Server) ausText(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Text string }
	if !lesen(w, r, &ein) {
		return
	}
	q, err := quiz.Lesen([]byte(ein.Text))
	if err != nil && !errors.Is(err, quiz.ErrKeineFrage) { // ohne Fragen lässt sich noch weiterarbeiten
		ablehnen(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	hinweise := []string{}
	for i := range q.Fragen {
		if err := quiz.DateienFehlen(s.quizOrdner, &q.Fragen[i]); err != nil {
			hinweise = append(hinweise, fmt.Sprintf("Frage %d: %v.", i+1, err))
		}
	}
	antworten(w, http.StatusOK, map[string]any{"quiz": quiz.EingabeAus(q), "hinweise": hinweise})
}
