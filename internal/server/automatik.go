package server

import (
	"net/http"
	"time"

	"klassenquiz/internal/spiel"
)

// Von selbst weiter: Haben alle geantwortet, folgt die Auflösung, nach dem Zwischenstand die nächste Frage.
// Die Lehrkraft stellt beide Wartezeiten ein (effekte.go) und kann pausieren.

const maxWartezeit = 600 // Sekunden

// Variable für die Tests
var wartesekunde = time.Second

// automatikPlanen stellt den Wecker neu. Es läuft bei jeder Änderung, siehe melden. Braucht die gehaltene Sperre.
func (s *Server) automatikPlanen() {
	if s.autoWecker != nil {
		s.autoWecker.Stop()
		s.autoWecker = nil
	}
	runde := s.spiel
	if runde == nil {
		return
	}
	a, jetzt := &runde.Automatik, time.Now()
	if stand := runde.Stand(); a.Stand != stand {
		*a = spiel.Automatik{Pausiert: a.Pausiert, Stand: stand}
	}
	var dauer time.Duration // 0: nicht von selbst weiter
	var pruefen time.Time
	switch {
	case a.Pausiert:
	case runde.Phase == spiel.PhaseFrage && s.effekte.Aufloesen > 0:
		var fertig bool
		if fertig, pruefen = runde.AlleFertig(jetzt); fertig {
			dauer = time.Duration(s.effekte.Aufloesen) * wartesekunde
		}
	case runde.Phase == spiel.PhaseZwischenstand && s.effekte.Weiter > 0:
		dauer = time.Duration(s.effekte.Weiter) * wartesekunde
	}
	if dauer == 0 {
		a.Seit, a.Um = time.Time{}, time.Time{}
	} else {
		if a.Um.IsZero() || a.Dauer != dauer { // neu eingestellt: von vorn
			a.Dauer, a.Seit, a.Um = dauer, jetzt, jetzt.Add(dauer)
		}
		pruefen = a.Um
	}
	if pruefen.IsZero() {
		return
	}
	var wecker *time.Timer
	wecker = time.AfterFunc(pruefen.Sub(jetzt), func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.autoWecker != wecker {
			return // inzwischen neu gestellt
		}
		if !a.Um.IsZero() {
			s.weiterschalten()
		} else {
			s.melden()
		}
	})
	s.autoWecker = wecker
}

// automatikPausieren hält das Weiterschalten an oder setzt es fort. Danach zählt die Wartezeit von vorn.
func (s *Server) automatikPausieren(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Pausiert bool }
	if !lesen(w, r, &ein) {
		return
	}
	if s.spiel != nil {
		s.spiel.Automatik.Pausiert = ein.Pausiert
		s.melden()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

// nachfrist lässt Antworten durch, die in der letzten Sekunde noch durchs WLAN unterwegs sind.
// Variable für die Tests.
var nachfrist = 1500 * time.Millisecond

// weckerStellen löst die gerade gezeigte Frage auf, wenn ihre Zeit um ist. Braucht die gehaltene Sperre.
func (s *Server) weckerStellen() {
	runde, stand := s.spiel, s.spiel.Stand()
	if runde.Phase != spiel.PhaseFrage || runde.Ende.IsZero() {
		return
	}
	time.AfterFunc(time.Until(runde.Ende)+nachfrist, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		// Inzwischen von Hand aufgelöst, Uhr gestoppt oder Quiz beendet?
		if s.spiel == runde && runde.Stand() == stand && !runde.Ende.IsZero() {
			runde.Weiter()
			s.melden()
		}
	})
}

// uhrStoppen nimmt das Limit der laufenden Frage weg, zum Beispiel bei einer Störung.
func (s *Server) uhrStoppen(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Stand string }
	if !lesen(w, r, &ein) {
		return
	}
	if s.spiel != nil && ein.Stand == s.spiel.Stand() && s.spiel.Phase == spiel.PhaseFrage {
		s.spiel.Ende = time.Time{}
		s.melden()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}
