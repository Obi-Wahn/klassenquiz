package main

import (
	"cmp"
	"math"
	"slices"
)

// Hier steht, wie viele Punkte es gibt. Zum Ändern reichen diese Zahlen.
const punkteRichtig = 10

// Schätzfragen: Punkte für den nächsten, zweitnächsten und drittnächsten Tipp
var punkteSchaetzen = []int{10, 6, 3}

const (
	topZwischenstand = 5 // so viele Plätze zeigt der Beamer zwischen den Fragen
	letzterPodest    = 3
)

// punkte sind die Punkte einer Person für eine Frage.
func (s *Spiel) punkte(t *Teilnehmer, nr int) int {
	if f := &s.quiz.Fragen[nr]; f.Typ == typSchaetzen && f.Toleranz == nil {
		a, da := t.antworten[nr]
		if !da {
			return 0
		}
		return schaetzPunkte(math.Abs(a.zahl-f.Zahl), s.abstaende(nr))
	}
	if s.hatRichtig(t, nr) {
		return punkteRichtig + s.tempoBonus(t, nr)
	}
	return s.teilpunkte(t, nr)
}

// schaetzPunkte wertet einen Tipp nach seinem Abstand zur Lösung.
// alle enthält die Abstände aller Tipps. Gleicher Abstand gibt gleich viele Punkte.
func schaetzPunkte(abstand float64, alle []float64) int {
	stufen := slices.Clone(alle)
	slices.Sort(stufen)
	stufen = slices.CompactFunc(stufen, gleichWeit)
	for i, punkte := range punkteSchaetzen {
		if i < len(stufen) && gleichWeit(stufen[i], abstand) {
			return punkte
		}
	}
	return 0
}

// gleichWeit lässt etwas Luft für Rundungsfehler: 3,1 und 3,3 liegen gleich weit von 3,2 weg.
func gleichWeit(a, b float64) bool {
	return math.Abs(a-b) <= 1e-9*max(1, math.Abs(a), math.Abs(b))
}

// gewertet ist die Zahl der schon aufgelösten Fragen.
func (s *Spiel) gewertet() int {
	switch s.phase {
	case phaseWarten:
		return 0
	case phaseFrage:
		return s.nr // die offene Frage würde sonst die Lösung verraten
	}
	return s.nr + 1
}

type rang struct {
	id      int
	Platz   int    `json:"platz"`
	Name    string `json:"name"`
	Punkte  int    `json:"punkte"`
	Richtig int    `json:"richtig"`
}

// rangliste ordnet nach Punkten. Bei Gleichstand teilen sich mehrere einen Platz (1, 1, 3).
func (s *Spiel) rangliste() []rang {
	liste := make([]rang, 0, len(s.teilnehmer))
	for _, t := range s.teilnehmer {
		r := rang{id: t.ID, Name: t.Name}
		for nr := range s.gewertet() {
			r.Punkte += s.punkte(t, nr)
			if s.hatRichtig(t, nr) {
				r.Richtig++
			}
		}
		liste = append(liste, r)
	}
	slices.SortStableFunc(liste, func(a, b rang) int { return cmp.Compare(b.Punkte, a.Punkte) })
	for i := range liste {
		liste[i].Platz = i + 1
		if i > 0 && liste[i].Punkte == liste[i-1].Punkte {
			liste[i].Platz = liste[i-1].Platz
		}
	}
	return liste
}

// podest sind die Plätze 1 bis 3 ab dem Platz „ab“. Ohne Punkte kommt niemand aufs Podest.
func (s *Spiel) podest(ab int) []rang {
	return slices.DeleteFunc(s.rangliste(), func(r rang) bool {
		return r.Platz > letzterPodest || r.Platz < ab || r.Punkte == 0
	})
}

// naechsterPlatz ist der Platz, den die Siegerehrung als Nächstes zeigt, oder 0.
func (s *Spiel) naechsterPlatz() int {
	platz := 0
	for _, r := range s.podest(1) {
		if r.Platz < s.enthuellt {
			platz = max(platz, r.Platz)
		}
	}
	return platz
}

// ehren zeigt den nächsten Platz, vom dritten zum ersten, danach die Tabelle.
func (s *Spiel) ehren() {
	if platz := s.naechsterPlatz(); platz > 0 {
		s.phase, s.enthuellt = phaseSiegerehrung, platz
	} else {
		s.phase = phaseEnde
	}
}
