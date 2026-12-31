package quiz

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Fach und Klasse sind freiwillig und Freitext. Mehrere Klassen stehen mit Komma: „7, 8b“.

func klassenTeilen(text string) []string {
	var klassen []string
	da := map[string]bool{}
	for _, k := range strings.Split(text, ",") {
		k = Einzeilig(k)
		if klein := strings.ToLower(k); k != "" && !da[klein] {
			da[klein] = true
			klassen = append(klassen, k)
		}
	}
	return klassen
}

func KlasseSaeubern(text string) string { return strings.Join(klassenTeilen(text), ", ") }

func (z Zuordnung) Sauber() Zuordnung {
	return Zuordnung{Einzeilig(z.Fach), KlasseSaeubern(z.Klasse), Einzeilig(z.Thema)}
}

func (z Zuordnung) String() string {
	var teile []string
	for _, t := range []string{z.Fach, z.Klasse, z.Thema} {
		if t != "" {
			teile = append(teile, t)
		}
	}
	return strings.Join(teile, " · ")
}

const maxZuordnung = 60 // Zeichen je Feld

func (z Zuordnung) Pruefen() error {
	for _, text := range []string{z.Fach, z.Klasse, z.Thema} {
		if utf8.RuneCountInString(text) > maxZuordnung {
			return fmt.Errorf("Fach, Klasse und Thema dürfen je höchstens %d Zeichen haben", maxZuordnung)
		}
	}
	return nil
}
