package main

import (
	"fmt"
	"testing"
)

// rundeMit baut ein Spiel mit einer Frage je Punktestufe. richtig nennt je Person die Zahl richtiger Antworten.
func rundeMit(t *testing.T, fragen int, richtig ...int) *Spiel {
	q := &Quiz{OhneTempo: true}
	for range fragen {
		q.Fragen = append(q.Fragen, Frage{Typ: typWahrFalsch, Antworten: []string{"Wahr", "Falsch"}, Richtig: []int{0}})
	}
	s := neuesSpiel(q)
	for i, n := range richtig {
		p, err := s.beitreten(fmt.Sprint("Kind ", i))
		if err != nil {
			t.Fatal(err)
		}
		for nr := range n {
			p.antworten[nr] = abgabe{wahl: []int{0}}
		}
	}
	s.phase, s.nr = phaseAufloesung, fragen-1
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
		for s.weiter(); s.phase == phaseSiegerehrung; s.weiter() {
			gezeigt = append(gezeigt, s.enthuellt)
			for _, r := range s.beamerAnsicht().Podest {
				if r.Platz < s.enthuellt {
					t.Errorf("%v: Platz %d ist zu früh zu sehen", f.richtig, r.Platz)
				}
			}
			if s.beamerAnsicht().Rangliste != nil {
				t.Error("Die Tabelle verrät die Sieger")
			}
		}
		if fmt.Sprint(gezeigt) != f.plaetze || s.phase != phaseEnde || len(s.beamerAnsicht().Podest) != f.podest {
			t.Errorf("%v: %v, Phase %s", f.richtig, gezeigt, s.phase)
		}
	}
}

func TestZwischenstandZaehltOffeneFrageNicht(t *testing.T) {
	s := rundeMit(t, 2, 2)
	s.phase = phaseFrage
	if r := s.rangliste()[0]; r.Punkte != punkteRichtig {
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
