package quiz

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Reihenfolge, Zuordnen und Zeitstrahl (zeitstrahl.go). Bei allen stehen in Frage.Antworten die Texte in der richtigen
// Reihenfolge, die Klasse sieht sie gemischt. Beim Zuordnen gehört Antworten[i] zu Links[i].
const (
	TypReihenfolge = "reihenfolge"
	TypZuordnen    = "zuordnen"
)

func (f *Frage) ZumOrdnen() bool {
	return f.Typ == TypReihenfolge || f.Typ == TypZuordnen || f.Typ == TypZeitstrahl
}

var nummernZeile = regexp.MustCompile(`^(\d{1,2})[.)](?:\s+(.*))?$`)

// paarTeilen trennt „Frankreich = Paris“. Mit Leerzeichen um das = darf es auch in den Texten vorkommen.
func paarTeilen(text string) (links, rechts string, ok bool) {
	if links, rechts, ok = strings.Cut(text, " = "); !ok {
		links, rechts, ok = strings.Cut(text, "=")
	}
	links, rechts = strings.TrimSpace(links), strings.TrimSpace(rechts)
	return links, rechts, ok && links != "" && rechts != ""
}

func PaarText(links, rechts string) string { return links + " = " + rechts }

func (f *Frage) ordnenPruefen() error {
	was := "Schritte"
	if f.Typ == TypZuordnen {
		was = "Paare"
	} else if f.Typ == TypZeitstrahl {
		was = "Ereignisse"
	}
	if len(f.Antworten) < 2 {
		return fmt.Errorf("Diese Frage braucht mindestens zwei %s", was)
	}
	if len(f.Antworten) > maxAntworten {
		return fmt.Errorf("Mehr als %d %s gehen nicht", maxAntworten, was)
	}
	if f.Typ == TypZeitstrahl {
		return f.zeitstrahlPruefen()
	}
	for i, links := range f.Links {
		if l, r, ok := paarTeilen(PaarText(links, f.Antworten[i])); !ok || l != links || r != f.Antworten[i] {
			return fmt.Errorf("Bei „%s“ steht ein = an einer Stelle, an der es nicht geht", links)
		}
		if slices.Contains(f.Links[:i], links) {
			return fmt.Errorf("„%s“ steht links doppelt", links)
		}
	}
	return nil
}
