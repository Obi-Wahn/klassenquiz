package main

import (
	"net/http"
	"time"
)

// Von selbst weiter: Haben alle geantwortet, folgt die Auflösung, nach dem Zwischenstand die nächste Frage.
// Die Lehrkraft stellt beide Wartezeiten ein (effekte.go) und kann pausieren.

const maxWartezeit = 600 // Sekunden

// Variablen für die Tests
var (
	// So lange wird auf ein Gerät gewartet, dessen Verbindung gerade abgerissen ist
	wartenAufGeraet = 10 * time.Second
	wartesekunde    = time.Second
)

// automatik zählt für einen Stand des Spiels herunter und beginnt mit dem nächsten von vorn.
type automatik struct {
	pausiert bool // bis die Lehrkraft fortsetzt, auch über mehrere Fragen
	stand    string
	dauer    time.Duration
	seit, um time.Time // um: dann geht es weiter, leer: nicht von selbst
}

// alleFertig sagt, ob alle verbundenen Geräte geantwortet haben. Fehlt nur noch jemand, dessen
// Verbindung eben erst abgerissen ist, nennt spaeter den Zeitpunkt für die nächste Prüfung.
func (s *Spiel) alleFertig(jetzt time.Time) (fertig bool, spaeter time.Time) {
	verbunden, fehlt := false, false
	for _, t := range s.teilnehmer {
		verbunden = verbunden || t.verbunden > 0
		if _, da := t.antworten[s.nr]; da {
			continue
		}
		if t.verbunden > 0 {
			return false, time.Time{}
		}
		fehlt = true
		if bis := t.getrennt.Add(wartenAufGeraet); bis.After(jetzt) && bis.After(spaeter) {
			spaeter = bis
		}
	}
	// Sind alle Geräte auf einmal weg, ist wohl das WLAN ausgefallen
	if len(s.teilnehmer) == 0 || fehlt && !verbunden {
		return false, time.Time{}
	}
	return spaeter.IsZero(), spaeter
}

// automatikPlanen stellt den Wecker neu. Es läuft bei jeder Änderung, siehe melden. Braucht die gehaltene Sperre.
func (s *Server) automatikPlanen() {
	if s.autoWecker != nil {
		s.autoWecker.Stop()
		s.autoWecker = nil
	}
	spiel := s.spiel
	if spiel == nil {
		return
	}
	a, jetzt := &spiel.automatik, time.Now()
	if stand := spiel.stand(); a.stand != stand {
		*a = automatik{pausiert: a.pausiert, stand: stand}
	}
	var dauer time.Duration // 0: nicht von selbst weiter
	var pruefen time.Time
	switch {
	case a.pausiert:
	case spiel.phase == phaseFrage && s.effekte.Aufloesen > 0:
		var fertig bool
		if fertig, pruefen = spiel.alleFertig(jetzt); fertig {
			dauer = time.Duration(s.effekte.Aufloesen) * wartesekunde
		}
	case spiel.phase == phaseZwischenstand && s.effekte.Weiter > 0:
		dauer = time.Duration(s.effekte.Weiter) * wartesekunde
	}
	if dauer == 0 {
		a.seit, a.um = time.Time{}, time.Time{}
	} else {
		if a.um.IsZero() || a.dauer != dauer { // neu eingestellt: von vorn
			a.dauer, a.seit, a.um = dauer, jetzt, jetzt.Add(dauer)
		}
		pruefen = a.um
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
		if !a.um.IsZero() {
			s.weiterschalten()
		} else {
			s.melden()
		}
	})
	s.autoWecker = wecker
}

// zeiten nennt Beginn und Ende der Wartezeit in Millisekunden, 0 heißt: Es geht nicht von selbst weiter.
func (a automatik) zeiten() (seit, um int64) {
	if a.um.IsZero() {
		return 0, 0
	}
	return a.seit.UnixMilli(), a.um.UnixMilli()
}

// automatikPausieren hält das Weiterschalten an oder setzt es fort. Danach zählt die Wartezeit von vorn.
func (s *Server) automatikPausieren(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Pausiert bool }
	if !lesen(w, r, &ein) {
		return
	}
	if s.spiel != nil {
		s.spiel.automatik.pausiert = ein.Pausiert
		s.melden()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}
