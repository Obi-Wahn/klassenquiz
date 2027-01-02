package spiel

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"

	"klassenquiz/internal/quiz"
)

func (s *Spiel) hatRichtig(t *Teilnehmer, nr int) bool {
	f := &s.Quiz.Fragen[nr]
	a, da := t.antworten[nr]
	if !da {
		return false
	}
	switch f.Typ {
	case quiz.TypSchaetzen:
		var grenze float64
		if f.Toleranz != nil {
			grenze = *f.Toleranz
		} else {
			grenze = slices.Min(s.abstaende(nr))
		}
		return hoechstens(math.Abs(a.zahl-f.Zahl), grenze)
	case quiz.TypText:
		return slices.ContainsFunc(f.Loesungen, func(l string) bool { return vereinfacht(l) == vereinfacht(a.text) })
	case quiz.TypReihenfolge, quiz.TypZuordnen, quiz.TypZeitstrahl:
		return anzahlRichtig(s.richtigeStellen(t, nr)) == len(f.Antworten)
	}
	return slices.Equal(a.wahl, f.Richtig)
}

// abstaende sagt, wie weit die Schätzungen der Klasse von der Lösung weg sind.
func (s *Spiel) abstaende(nr int) []float64 {
	var alle []float64
	for _, t := range s.Teilnehmer {
		if a, da := t.antworten[nr]; da {
			alle = append(alle, math.Abs(a.zahl-s.Quiz.Fragen[nr].Zahl))
		}
	}
	return alle
}

var Umlaute = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss", "\u0308", "e")

// vereinfacht macht eingetippte Antworten vergleichbar: Groß- und Kleinschreibung, Umlaute,
// Leerzeichen, Bindestriche, Satzzeichen am Rand und ein Artikel davor sind egal.
func vereinfacht(text string) string {
	kern := strings.Trim(strings.ToLower(text), " .,;:!?\"'„“”‚‘’»«")
	worte := strings.Fields(Umlaute.Replace(kern))
	if len(worte) == 0 {
		return text // nur Satzzeichen
	}
	if len(worte) > 1 && slices.Contains([]string{"der", "die", "das", "ein", "eine", "the"}, worte[0]) {
		worte = worte[1:]
	}
	kern = strings.Join(worte, "")
	return kern[:1] + strings.ReplaceAll(kern[1:], "-", "") // vorn kann es ein Minus sein
}

// Hier steht, wie viele Punkte es gibt. Zum Ändern reichen diese Zahlen.
const PunkteRichtig = 10

// Schätzfragen: Punkte für den nächsten, zweitnächsten und drittnächsten Tipp
var punkteSchaetzen = []int{10, 6, 3}

const (
	topZwischenstand = 5 // so viele Plätze zeigt der Beamer zwischen den Fragen
	letzterPodest    = 3
)

// punkte sind die Punkte einer Person für eine Frage.
func (s *Spiel) punkte(t *Teilnehmer, nr int) int {
	if f := &s.Quiz.Fragen[nr]; f.Typ == quiz.TypSchaetzen && f.Toleranz == nil {
		a, da := t.antworten[nr]
		if !da {
			return 0
		}
		return schaetzPunkte(math.Abs(a.zahl-f.Zahl), s.abstaende(nr))
	}
	if s.hatRichtig(t, nr) {
		return PunkteRichtig + s.tempoBonus(t, nr)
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
	switch s.Phase {
	case PhaseWarten:
		return 0
	case PhaseFrage:
		return s.Nr // die offene Frage würde sonst die Lösung verraten
	}
	return s.Nr + 1
}

type rang struct {
	id      int
	Platz   int    `json:"platz"`
	Name    string `json:"name"`
	Punkte  int    `json:"punkte"`
	Richtig int    `json:"richtig"`
}

// Rangliste ordnet nach Punkten. Bei Gleichstand teilen sich mehrere einen Platz (1, 1, 3).
func (s *Spiel) Rangliste() []rang {
	liste := make([]rang, 0, len(s.Teilnehmer))
	for _, t := range s.Teilnehmer {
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
	return slices.DeleteFunc(s.Rangliste(), func(r rang) bool {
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
		s.Phase, s.enthuellt = PhaseSiegerehrung, platz
	} else {
		s.Phase = PhaseEnde
	}
}

// hoechstens vergleicht mit etwas Luft: 0,1 + 0,2 ist im Rechner nicht genau 0,3.
func hoechstens(a, b float64) bool {
	return a <= b || gleichWeit(a, b)
}

// runden entfernt Rechenreste wie 0,30000000000000004.
func runden(z float64) float64 {
	r, _ := strconv.ParseFloat(strconv.FormatFloat(z, 'g', 14, 64), 64)
	return r
}
