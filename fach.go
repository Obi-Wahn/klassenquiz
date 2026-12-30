package main

import "strings"

// Fach und Klasse sind freiwillig und Freitext. Mehrere Klassen stehen mit Komma: „7, 8b“.

func klassenTeilen(text string) []string {
	var klassen []string
	da := map[string]bool{}
	for _, k := range strings.Split(text, ",") {
		k = einzeilig(k)
		if klein := strings.ToLower(k); k != "" && !da[klein] {
			da[klein] = true
			klassen = append(klassen, k)
		}
	}
	return klassen
}

func klasseSaeubern(text string) string { return strings.Join(klassenTeilen(text), ", ") }
