package spiel

import (
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"klassenquiz/internal/quiz"
)

// mischungen legt je Frage fest, in welcher Reihenfolge die Texte zu sehen sind: gezeigte Stelle -> Antwort.
// Alle Geräte und der Beamer zeigen dieselbe Mischung, und nie gleich die Lösung.
func mischungen(q *quiz.Quiz) [][]int {
	alle := make([][]int, len(q.Fragen))
	for nr := range q.Fragen {
		f := &q.Fragen[nr]
		if !f.ZumOrdnen() {
			continue
		}
		for range 50 { // sind alle Texte gleich, gibt es keine andere Reihenfolge
			alle[nr] = rand.Perm(len(f.Antworten))
			if !slices.Equal(gemischt(f, alle[nr]), f.Antworten) {
				break
			}
		}
	}
	return alle
}

func gemischt(f *quiz.Frage, mischung []int) []string {
	texte := make([]string, len(mischung))
	for i, m := range mischung {
		texte[i] = f.Antworten[m]
	}
	return texte
}

const stelleOffen = -1

// ordnungGueltig: Jede gezeigte Antwort kommt höchstens einmal vor. Offene Stellen gibt es,
// wenn die Zeit um ist, bevor ein Kind fertig wurde.
func ordnungGueltig(wahl []int, n int) bool {
	belegt := map[int]bool{}
	for _, w := range wahl {
		if w == stelleOffen {
			continue
		}
		if w < 0 || w >= n || belegt[w] {
			return false
		}
		belegt[w] = true
	}
	return len(wahl) == n && len(belegt) > 0
}

// ordnungText ist die Lösung in Worten, mit a stattdessen die Antwort eines Kindes.
// Beim Zuordnen stehen dann nur die falschen Paare da.
func (s *Spiel) ordnungText(nr int, a *abgabe) string {
	f := &s.Quiz.Fragen[nr]
	var teile []string
	for i, richtig := range f.Antworten {
		text := richtig
		if f.Typ == quiz.TypZeitstrahl {
			text = f.Ereignis(i)
		}
		if a != nil {
			if text = "?"; a.wahl[i] != stelleOffen {
				text = f.Antworten[s.mischung[nr][a.wahl[i]]]
			}
		}
		if f.Typ == quiz.TypZuordnen {
			if a != nil && text == richtig {
				continue
			}
			text = quiz.PaarText(f.Links[i], text)
		}
		teile = append(teile, text)
	}
	if f.Typ == quiz.TypZuordnen {
		return strings.Join(teile, ", ")
	}
	return strings.Join(teile, " → ")
}

// richtigeStellen sagt für jede Stelle, ob dort der richtige Text steht. Gleiche Texte sind austauschbar,
// auf dem Zeitstrahl auch Ereignisse mit derselben Zeitangabe.
func (s *Spiel) richtigeStellen(t *Teilnehmer, nr int) []bool {
	f := &s.Quiz.Fragen[nr]
	stellen := make([]bool, len(f.Antworten))
	for i, w := range t.antworten[nr].wahl {
		if w == stelleOffen {
			continue
		}
		text := f.Antworten[s.mischung[nr][w]]
		stellen[i] = text == f.Antworten[i]
		if f.Typ == quiz.TypZeitstrahl && f.Links != nil && f.Links[i] != "" {
			// Kommt ein Ereignis mehrfach vor, sehen alle gleich aus. Es zählt jede Zeit, zu der es gehört.
			for x, a := range f.Antworten {
				stellen[i] = stellen[i] || a == text && f.Links[x] == f.Links[i]
			}
		}
	}
	return stellen
}

func anzahlRichtig(stellen []bool) int {
	n := 0
	for _, r := range stellen {
		if r {
			n++
		}
	}
	return n
}

// teilpunkte gibt es beim Ordnen für jede richtige Stelle, anteilig von PunkteRichtig.
func (s *Spiel) teilpunkte(t *Teilnehmer, nr int) int {
	f := &s.Quiz.Fragen[nr]
	if _, da := t.antworten[nr]; !da || !f.ZumOrdnen() {
		return 0
	}
	return int(math.Round(PunkteRichtig * float64(anzahlRichtig(s.richtigeStellen(t, nr))) / float64(len(f.Antworten))))
}
