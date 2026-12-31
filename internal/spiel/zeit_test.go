package spiel

import (
	"fmt"
	"testing"
	"time"

	"klassenquiz/internal/quiz"
)

func TestTempoPunkte(t *testing.T) {
	ist := []int{}
	for _, s := range []int{0, 3, 4, 8, 19, 20, 99} {
		ist = append(ist, tempoPunkte(time.Duration(s)*time.Second, 20*time.Second))
	}
	if fmt.Sprint(ist) != "[5 5 4 3 1 0 0]" {
		t.Error(ist)
	}
	if p := tempoPunkte(1<<63-1, 20*time.Second); p != 0 {
		t.Error(p)
	}
}

func TestTempoZaehltLetzteAenderung(t *testing.T) {
	null := 0.0
	s := Neu(&quiz.Quiz{Zeit: 20, Fragen: []quiz.Frage{
		{Typ: quiz.TypAuswahl, Antworten: []string{"a", "b"}, Richtig: []int{1}},
		{Typ: quiz.TypSchaetzen, Zahl: 5}, {Typ: quiz.TypSchaetzen, Zahl: 5, Toleranz: &null}}})
	k, _ := s.Beitreten("K")
	// nach setzt den Beginn der Frage so, dass jetzt so viele Sekunden vergangen sind
	nach := func(sekunden int, wahl []int, text string) {
		t.Helper()
		s.beginn = time.Now().Add(-time.Duration(sekunden) * time.Second)
		if err := s.Antworten(k, s.Nr, wahl, text); err != nil {
			t.Fatal(err)
		}
	}
	punkte := func(soll int) {
		t.Helper()
		if ist := s.punkte(k, s.Nr); ist != soll {
			t.Errorf("%d statt %d Punkte", ist, soll)
		}
	}
	s.Weiter()
	nach(1, []int{0}, "")
	punkte(0) // schnell, aber falsch
	nach(9, []int{1}, "")
	punkte(13)
	nach(18, []int{1}, "") // dieselbe Antwort noch einmal
	punkte(13)
	nach(10, []int{0}, "")
	nach(18, []int{1}, "")
	punkte(11)
	s.Quiz.OhneTempo = true
	punkte(10)
	s.Quiz.OhneTempo = false
	s.Phase, s.Nr = PhaseFrage, 1
	nach(1, nil, "7")
	punkte(10) // am nächsten dran: nur Genauigkeit
	s.Nr = 2
	nach(1, nil, "5")
	punkte(15)
}
