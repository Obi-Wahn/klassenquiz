package server

import (
	"mime"
	"net/http"
	"strings"
	"time"

	"klassenquiz/internal/quiz"
	"klassenquiz/internal/spiel"
	"klassenquiz/internal/zufall"
)

func (s *Server) auswertungLaden(w http.ResponseWriter, r *http.Request) {
	if s.spiel == nil || s.spiel.Phase != spiel.PhaseEnde {
		ablehnen(w, http.StatusConflict, "Die Auswertung gibt es am Ende eines Quiz.")
		return
	}
	titel := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < ' ' {
			return -1
		}
		return r
	}, s.spiel.Quiz.Titel)
	name := "Auswertung " + strings.TrimSpace(titel) + " " + time.Now().Format("2006-01-02") + ".csv"
	h := w.Header()
	h.Set("Content-Type", "text/csv; charset=utf-8")
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	h.Set("Cache-Control", "no-store")
	w.Write(spiel.AlsTabelle(s.spiel.Auswertung()))
}

// ---------- Schüler ----------

func (s *Server) beitreten(w http.ResponseWriter, r *http.Request) {
	var ein struct {
		Code, Name string
		Zurueck    bool // war mit diesem Namen schon dabei
	}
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
	if s.spiel.NachToken(token) == nil {
		var t *spiel.Teilnehmer
		var err error
		if ein.Zurueck {
			if k == nil {
				token = zufall.Text()
			}
			if err := s.spiel.RueckkehrAnfragen(ein.Name, token); err != nil {
				ablehnen(w, http.StatusConflict, err.Error())
				return
			}
			keksSetzen(w, keksSchueler, token)
			s.melden()
			antworten(w, http.StatusOK, map[string]bool{"ok": true})
			return
		}
		if k != nil && k.name != "" {
			t, err = s.spiel.KindBeitreten(k.id, k.name, token)
		} else {
			t, err = s.spiel.Beitreten(ein.Name)
		}
		if err != nil {
			antworten(w, http.StatusConflict, map[string]any{"fehler": err.Error(), "vergeben": err == spiel.ErrNameVergeben})
			return
		}
		s.spiel.RueckkehrZurueckziehen(token)
		t.OhneCode = ohneCode
		if k != nil {
			t.Token = token // die Anmeldung der Zentrale gilt auch für das nächste Quiz
		}
		keksSetzen(w, keksSchueler, t.Token)
		s.melden()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

// zurueckziehen: Das Kind nimmt doch lieber einen anderen Namen.
func (s *Server) zurueckziehen(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.spiel != nil {
		s.spiel.RueckkehrZurueckziehen(keks(r, keksSchueler))
		s.melden()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

// rueckkehr: Die Lehrkraft lässt ein Kind mit seinen Punkten wieder herein oder lehnt ab.
func (s *Server) rueckkehr(w http.ResponseWriter, r *http.Request) {
	var ein struct {
		Nr int
		Ja bool
	}
	if !lesen(w, r, &ein) {
		return
	}
	if s.spiel != nil {
		s.spiel.RueckkehrEntscheiden(ein.Nr, ein.Ja)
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
	var t *spiel.Teilnehmer
	if s.spiel != nil {
		t = s.spiel.NachToken(keks(r, keksSchueler))
	}
	if t == nil {
		ablehnen(w, http.StatusForbidden, "Du bist nicht mehr im Quiz. Tritt bitte neu bei.")
		return
	}
	if err := s.spiel.AntwortVon(t, ein.Frage, ein.Wahl, ein.Text); err != nil {
		ablehnen(w, http.StatusConflict, err.Error())
		return
	}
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
	liste, _ := quiz.Liste(s.quizOrdner)
	for _, e := range liste {
		if e.Datei == ein.Datei && e.Fehler == "" {
			s.spiel = spiel.Neu(e.Quiz)
			if klassen := s.sitzungen[keks(r, keksLehrkraft)].klassen; len(klassen) == 1 {
				s.spiel.Klasse = klassen[0]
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
	if s.spiel != nil && ein.Stand == s.spiel.Stand() {
		s.weiterschalten()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

// weiterschalten geht einen Schritt vor, von Hand oder von selbst. Braucht die gehaltene Sperre.
func (s *Server) weiterschalten() {
	s.spiel.Weiter()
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
		for _, t := range s.spiel.Teilnehmer {
			if t.ID == ein.ID && t.Kind != "" {
				s.spiel.Entfernt[t.Kind] = true
			}
		}
		s.spiel.Entfernen(ein.ID)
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
	if s.spiel != nil && ein.Stand == s.spiel.Stand() {
		s.spiel.Gelten(ein.ID)
		s.melden()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) ueben(w http.ResponseWriter, r *http.Request) {
	var ein struct {
		Was string // alles, falsche, weiter oder schluss
		Pos int
	}
	if !lesen(w, r, &ein) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var t *spiel.Teilnehmer
	if s.spiel != nil {
		t = s.spiel.NachToken(keks(r, keksSchueler))
	}
	if t == nil {
		ablehnen(w, http.StatusForbidden, "Du bist nicht mehr im Quiz.")
		return
	}
	switch ein.Was {
	case "alles", "falsche":
		if err := s.spiel.UebenStarten(t, ein.Was == "falsche"); err != nil {
			ablehnen(w, http.StatusConflict, err.Error())
			return
		}
	case "weiter":
		if t.Uebung != nil {
			t.Uebung.Weiter(ein.Pos)
		}
	case "schluss":
		t.Uebung = nil
	default:
		ablehnen(w, http.StatusBadRequest, "Die Anfrage war nicht lesbar.")
		return
	}
	s.melden()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}
