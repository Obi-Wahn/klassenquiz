package spiel

import (
	"fmt"
	"testing"

	"klassenquiz/internal/quiz"
)

func TestVereinfacht(t *testing.T) {
	for a, b := range map[string]string{"Der Eiffelturm": "eiffel-turm!", "Käse": "KAESE", "Ka\u0308se": "käse", "die": "Die", "New York": "newyork"} {
		if vereinfacht(a) != vereinfacht(b) {
			t.Errorf("%q und %q", a, b)
		}
	}
	for a, b := range map[string]string{"-5": "5", "3,5": "35", "Fuchs": "Luchs", "?": "!", "C++": "C"} {
		if vereinfacht(a) == vereinfacht(b) {
			t.Errorf("%q und %q sind verschieden", a, b)
		}
	}
	vereinfacht("'\u00a0'")
}

// rundeMit baut ein Spiel mit einer Frage je Punktestufe. richtig nennt je Person die Zahl richtiger Antworten.
func rundeMit(t *testing.T, fragen int, richtig ...int) *Spiel {
	q := &quiz.Quiz{OhneTempo: true}
	for range fragen {
		q.Fragen = append(q.Fragen, quiz.Frage{Typ: quiz.TypWahrFalsch, Antworten: []string{"Wahr", "Falsch"}, Richtig: []int{0}})
	}
	s := Neu(q)
	for i, n := range richtig {
		p, err := s.Beitreten(fmt.Sprint("Kind ", i))
		if err != nil {
			t.Fatal(err)
		}
		for nr := range n {
			p.antworten[nr] = abgabe{wahl: []int{0}}
		}
	}
	s.Phase, s.Nr = PhaseAufloesung, fragen-1
	return s
}

func TestSiegerehrung(t *testing.T) {
	for _, f := range []struct {
		richtig []int
		plaetze string // Reihenfolge der gezeigten Plätze
		podest  int    // Personen auf dem Podest
	}{
		{[]int{4, 3, 2, 1}, "[3 2 1]", 3},
		{[]int{4, 4, 2, 1}, "[3 1]", 3},
		{[]int{4, 3, 3, 3}, "[2 1]", 4},
		{[]int{2, 2, 2, 2}, "[1]", 4},
		{[]int{4, 0, 0}, "[1]", 1},
		{[]int{0, 0}, "[]", 0},
		{nil, "[]", 0},
	} {
		s := rundeMit(t, 4, f.richtig...)
		gezeigt := []int{}
		for s.Weiter(); s.Phase == PhaseSiegerehrung; s.Weiter() {
			gezeigt = append(gezeigt, s.enthuellt)
			for _, r := range s.BeamerAnsicht().Podest {
				if r.Platz < s.enthuellt {
					t.Errorf("%v: Platz %d ist zu früh zu sehen", f.richtig, r.Platz)
				}
			}
			if s.BeamerAnsicht().Rangliste != nil {
				t.Error("Die Tabelle verrät die Sieger")
			}
		}
		if fmt.Sprint(gezeigt) != f.plaetze || s.Phase != PhaseEnde || len(s.BeamerAnsicht().Podest) != f.podest {
			t.Errorf("%v: %v, Phase %s", f.richtig, gezeigt, s.Phase)
		}
	}
}

func TestZwischenstandZaehltOffeneFrageNicht(t *testing.T) {
	s := rundeMit(t, 2, 2)
	s.Phase = PhaseFrage
	if r := s.Rangliste()[0]; r.Punkte != PunkteRichtig {
		t.Errorf("%+v", r)
	}
}

func TestSchaetzPunkte(t *testing.T) {
	alle := []float64{5, 0, 2, 2, 9}
	ist := []int{}
	for _, a := range alle {
		ist = append(ist, schaetzPunkte(a, alle))
	}
	if fmt.Sprint(ist) != "[3 10 6 6 0]" {
		t.Error(ist)
	}
	loesung, a, b := 3.2, 3.1, 3.3
	knapp := []float64{loesung - a, b - loesung}
	if schaetzPunkte(knapp[0], knapp) != 10 || schaetzPunkte(knapp[1], knapp) != 10 {
		t.Error("Gleich weit weg muss gleich viele Punkte geben")
	}
}
