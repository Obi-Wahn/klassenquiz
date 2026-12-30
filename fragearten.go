package main

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
)

// Reihenfolge und Zuordnen. Bei beiden stehen in Frage.Antworten die Texte in der richtigen
// Reihenfolge, die Klasse sieht sie gemischt. Beim Zuordnen gehört Antworten[i] zu Links[i].
const (
	typReihenfolge = "reihenfolge"
	typZuordnen    = "zuordnen"
)

func (f *Frage) zumOrdnen() bool { return f.Typ == typReihenfolge || f.Typ == typZuordnen }

var nummernZeile = regexp.MustCompile(`^(\d{1,2})[.)](?:\s+(.*))?$`)

// paarTeilen trennt „Frankreich = Paris“. Mit Leerzeichen um das = darf es auch in den Texten vorkommen.
func paarTeilen(text string) (links, rechts string, ok bool) {
	if links, rechts, ok = strings.Cut(text, " = "); !ok {
		links, rechts, ok = strings.Cut(text, "=")
	}
	links, rechts = strings.TrimSpace(links), strings.TrimSpace(rechts)
	return links, rechts, ok && links != "" && rechts != ""
}

func paarText(links, rechts string) string { return links + " = " + rechts }

func (f *Frage) ordnenPruefen() error {
	was := "Schritte"
	if f.Typ == typZuordnen {
		was = "Paare"
	}
	if len(f.Antworten) < 2 {
		return fmt.Errorf("Diese Frage braucht mindestens zwei %s", was)
	}
	if len(f.Antworten) > maxAntworten {
		return fmt.Errorf("Mehr als %d %s gehen nicht", maxAntworten, was)
	}
	for i, links := range f.Links {
		if l, r, ok := paarTeilen(paarText(links, f.Antworten[i])); !ok || l != links || r != f.Antworten[i] {
			return fmt.Errorf("Bei „%s“ steht ein = an einer Stelle, an der es nicht geht", links)
		}
		if slices.Contains(f.Links[:i], links) {
			return fmt.Errorf("„%s“ steht links doppelt", links)
		}
	}
	return nil
}

// ordnenAusEditor übernimmt die Felder des Editors, leere Zeilen fallen weg.
func (e *frageEingabe) ordnenAusEditor(f *Frage) error {
	for i, a := range e.Antworten {
		a = einzeilig(a)
		links := ""
		if f.Typ == typZuordnen && i < len(e.Links) {
			links = einzeilig(e.Links[i])
		}
		if a == "" && links == "" {
			continue
		}
		if f.Typ == typZuordnen {
			if a == "" || links == "" {
				return errors.New("Bei einem Paar ist eine Seite leer")
			}
			f.Links = append(f.Links, links)
		}
		f.Antworten = append(f.Antworten, a)
	}
	return nil
}

// mischungen legt je Frage fest, in welcher Reihenfolge die Texte zu sehen sind: gezeigte Stelle -> Antwort.
// Alle Geräte und der Beamer zeigen dieselbe Mischung, und nie gleich die Lösung.
func mischungen(q *Quiz) [][]int {
	alle := make([][]int, len(q.Fragen))
	for nr := range q.Fragen {
		f := &q.Fragen[nr]
		if !f.zumOrdnen() {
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

func gemischt(f *Frage, mischung []int) []string {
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
	f := &s.quiz.Fragen[nr]
	var teile []string
	for i, richtig := range f.Antworten {
		text := richtig
		if a != nil {
			if text = "?"; a.wahl[i] != stelleOffen {
				text = f.Antworten[s.mischung[nr][a.wahl[i]]]
			}
		}
		if f.Typ == typZuordnen {
			if a != nil && text == richtig {
				continue
			}
			text = paarText(f.Links[i], text)
		}
		teile = append(teile, text)
	}
	if f.Typ == typZuordnen {
		return strings.Join(teile, ", ")
	}
	return strings.Join(teile, " → ")
}

// richtigeStellen sagt für jede Stelle, ob dort der richtige Text steht. Gleiche Texte sind austauschbar.
func (s *Spiel) richtigeStellen(t *Teilnehmer, nr int) []bool {
	f := &s.quiz.Fragen[nr]
	stellen := make([]bool, len(f.Antworten))
	for i, w := range t.antworten[nr].wahl {
		stellen[i] = w != stelleOffen && f.Antworten[s.mischung[nr][w]] == f.Antworten[i]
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

// teilpunkte gibt es beim Ordnen für jede richtige Stelle, anteilig von punkteRichtig.
func (s *Spiel) teilpunkte(t *Teilnehmer, nr int) int {
	f := &s.quiz.Fragen[nr]
	if _, da := t.antworten[nr]; !da || !f.zumOrdnen() {
		return 0
	}
	return int(math.Round(punkteRichtig * float64(anzahlRichtig(s.richtigeStellen(t, nr))) / float64(len(f.Antworten))))
}
