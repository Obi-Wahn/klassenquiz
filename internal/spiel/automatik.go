package spiel

import (
	"time"
)

// So lange wird auf ein Gerät gewartet, dessen Verbindung gerade abgerissen ist.
// Variable für die Tests.
var WartenAufGeraet = 10 * time.Second

// Automatik zählt für einen Stand des Spiels herunter und beginnt mit dem nächsten von vorn.
type Automatik struct {
	Pausiert bool // bis die Lehrkraft fortsetzt, auch über mehrere Fragen
	Stand    string
	Dauer    time.Duration
	Seit, Um time.Time // um: dann geht es weiter, leer: nicht von selbst
}

// AlleFertig sagt, ob alle verbundenen Geräte geantwortet haben. Fehlt nur noch jemand, dessen
// Verbindung eben erst abgerissen ist, nennt spaeter den Zeitpunkt für die nächste Prüfung.
func (s *Spiel) AlleFertig(jetzt time.Time) (fertig bool, spaeter time.Time) {
	verbunden, fehlt := false, false
	for _, t := range s.Teilnehmer {
		verbunden = verbunden || t.Verbunden > 0
		if _, da := t.antworten[s.Nr]; da {
			continue
		}
		if t.Verbunden > 0 {
			return false, time.Time{}
		}
		fehlt = true
		if bis := t.Getrennt.Add(WartenAufGeraet); bis.After(jetzt) && bis.After(spaeter) {
			spaeter = bis
		}
	}
	// Sind alle Geräte auf einmal weg, ist wohl das WLAN ausgefallen
	if len(s.Teilnehmer) == 0 || fehlt && !verbunden {
		return false, time.Time{}
	}
	return spaeter.IsZero(), spaeter
}

// zeiten nennt Beginn und Ende der Wartezeit in Millisekunden, 0 heißt: Es geht nicht von selbst weiter.
func (a Automatik) zeiten() (seit, um int64) {
	if a.Um.IsZero() {
		return 0, 0
	}
	return a.Seit.UnixMilli(), a.Um.UnixMilli()
}
