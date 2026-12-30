package main

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Zeitlimit je Frage und Punkte für schnelle richtige Antworten.

const (
	ohneZeitlimit = -1 // Frage.Zeit: kein Limit, auch wenn das Quiz eines hat
	minZeit       = 5
	maxZeit       = 600

	// Das ist der höchste Bonus. Die Zeit ist in ebenso viele gleiche Abschnitte geteilt,
	// in jedem gibt es einen Punkt weniger.
	punkteTempo = 5
	// So lange gibt es Tempo-Punkte bei Fragen ohne Zeitlimit
	tempoOhneLimit = 30 * time.Second
)

// nachfrist lässt Antworten durch, die in der letzten Sekunde noch durchs WLAN unterwegs sind.
// Variable für die Tests.
var nachfrist = 1500 * time.Millisecond

var errZeit = fmt.Errorf("Das Zeitlimit muss zwischen %d und %d Sekunden liegen", minZeit, maxZeit)

func zeitGueltig(sekunden int) bool { return sekunden >= minZeit && sekunden <= maxZeit }

// zeitLesen versteht „30“, „30 s“, „30 Sekunden“ und „ohne“.
func zeitLesen(text string) (int, error) {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "ohne" {
		return ohneZeitlimit, nil
	}
	for _, einheit := range []string{"sekunden", "sek.", "sek", "s"} {
		if zahl, ok := strings.CutSuffix(text, einheit); ok {
			text = strings.TrimSpace(zahl)
			break
		}
	}
	sekunden, err := strconv.Atoi(text)
	if err != nil {
		return 0, errors.New("Bei „Zeit:“ steht eine Zahl in Sekunden oder „ohne“")
	}
	if !zeitGueltig(sekunden) {
		return 0, errZeit
	}
	return sekunden, nil
}

func zeitText(sekunden int) string {
	if sekunden == ohneZeitlimit {
		return "ohne"
	}
	return strconv.Itoa(sekunden)
}

// zeitlimit einer Frage, 0 heißt ohne.
func (q *Quiz) zeitlimit(nr int) time.Duration {
	sekunden := q.Fragen[nr].Zeit
	if sekunden == 0 {
		sekunden = q.Zeit
	}
	return time.Duration(max(sekunden, 0)) * time.Second
}

// ---------- Im Spiel ----------

func (s *Spiel) frageZeigen() {
	s.phase, s.beginn, s.ende = phaseFrage, time.Now(), time.Time{}
	s.aufdeckenBeginnen()
	if limit := s.quiz.zeitlimit(s.nr); limit > 0 {
		s.ende = s.beginn.Add(limit)
	}
}

// abgeben merkt sich die Antwort auf die aktuelle Frage und wie lange sie gedauert hat.
// Dieselbe Antwort noch einmal zu schicken, kostet keine Zeit.
func (s *Spiel) abgeben(t *Teilnehmer, neu abgabe) {
	neu.dauer = time.Since(s.beginn)
	if alt, da := t.antworten[s.nr]; da && slices.Equal(alt.wahl, neu.wahl) && alt.text == neu.text && alt.zahl == neu.zahl {
		neu.dauer = alt.dauer
	}
	t.antworten[s.nr] = neu
}

func (s *Spiel) tempoMax() int {
	if s.quiz.OhneTempo {
		return 0
	}
	return punkteTempo
}

// tempoBonus gibt es nur für richtige Antworten. Bei „am nächsten dran“ zählt die Genauigkeit, nicht das Tempo.
func (s *Spiel) tempoBonus(t *Teilnehmer, nr int) int {
	f := &s.quiz.Fragen[nr]
	if s.quiz.OhneTempo || f.Typ == typSchaetzen && f.Toleranz == nil || !s.hatRichtig(t, nr) {
		return 0
	}
	zeit := s.quiz.zeitlimit(nr)
	if zeit == 0 {
		zeit = tempoOhneLimit
	}
	return tempoPunkte(t.antworten[nr].dauer, zeit)
}

func tempoPunkte(dauer, zeit time.Duration) int {
	if dauer >= zeit {
		return 0
	}
	return punkteTempo - int(dauer*punkteTempo/zeit)
}

// ---------- Im Server ----------

// uhrzeit schickt den Geräten die Zeit des Servers. Ihre eigenen Uhren gehen oft falsch.
func uhrzeit() string { return fmt.Sprintf("event: uhr\ndata: %d\n\n", time.Now().UnixMilli()) }

// weckerStellen löst die gerade gezeigte Frage auf, wenn ihre Zeit um ist. Braucht die gehaltene Sperre.
func (s *Server) weckerStellen() {
	spiel, stand := s.spiel, s.spiel.stand()
	if spiel.phase != phaseFrage || spiel.ende.IsZero() {
		return
	}
	time.AfterFunc(time.Until(spiel.ende)+nachfrist, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		// Inzwischen von Hand aufgelöst, Uhr gestoppt oder Quiz beendet?
		if s.spiel == spiel && spiel.stand() == stand && !spiel.ende.IsZero() {
			spiel.weiter()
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
	if s.spiel != nil && ein.Stand == s.spiel.stand() && s.spiel.phase == phaseFrage {
		s.spiel.ende = time.Time{}
		s.melden()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}
