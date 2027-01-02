package quiz

import (
	"slices"
	"strconv"
	"strings"
)

// Schreiben ist die Umkehrung von Lesen. Alle Texte müssen einzeilig sein.
func Schreiben(q *Quiz) []byte {
	var b strings.Builder
	zeile := func(teile ...string) { b.WriteString(strings.Join(teile, " ") + "\n") }
	for _, n := range q.Notizen {
		zeile(n)
	}
	zeile("Titel:", q.Titel)
	if q.Fach != "" {
		zeile("Fach:", q.Fach)
	}
	if q.Klasse != "" {
		zeile("Klasse:", q.Klasse)
	}
	if q.Zeit > 0 {
		zeile("Zeit:", zeitText(q.Zeit))
	}
	if q.OhneTempo {
		zeile("Tempo: aus")
	}
	for _, f := range q.Fragen {
		zeile()
		for _, n := range f.Notizen {
			zeile(n)
		}
		zeile("Frage:", f.Text)
		for _, z := range [][2]string{{"Fach:", f.Fach}, {"Klasse:", f.Klasse}, {"Thema:", f.Thema}} {
			if z[1] != "" {
				zeile(z[0], z[1])
			}
		}
		if f.Bild != "" {
			zeile("Bild:", f.Bild)
		}
		if f.Aufdecken != 0 {
			zeile("Aufdecken:", aufdeckenText(f.Aufdecken))
		}
		if f.Ton != "" {
			zeile("Ton:", f.Ton)
		}
		if f.TonGeraete {
			zeile("Ton auf Geräten:", "ja")
		}
		if f.Zeit != 0 {
			zeile("Zeit:", zeitText(f.Zeit))
		}
		switch f.Typ {
		case TypAuswahl:
			for i, a := range f.Antworten {
				if slices.Contains(f.Richtig, i) {
					zeile("+", a)
				} else {
					zeile("-", a)
				}
			}
		case TypWahrFalsch:
			zeile(f.Antworten[f.Richtig[0]])
		case TypSchaetzen:
			zeile("Schätzen:", ZahlText(f.Zahl))
			if f.Toleranz != nil {
				zeile("Toleranz:", ZahlText(*f.Toleranz))
			}
			if f.Einheit != "" {
				zeile("Einheit:", f.Einheit)
			}
		case TypText:
			for _, l := range f.Loesungen {
				zeile("Lösung:", l)
			}
		case TypReihenfolge:
			for i, a := range f.Antworten {
				zeile(strconv.Itoa(i+1)+".", a)
			}
		case TypZeitstrahl:
			zeile("Zeitstrahl:", zeitstrahlText(&f))
			for i, a := range f.Antworten {
				zeit := ""
				if f.Links != nil {
					zeit = f.Links[i]
				}
				zeile(strconv.Itoa(i+1)+".", ereignisZeile(zeit, a))
			}
		case TypZuordnen:
			for i, a := range f.Antworten {
				zeile("Paar:", PaarText(f.Links[i], a))
			}
		}
		if f.Erklaerung != "" {
			zeile("Erklärung:", f.Erklaerung)
		}
	}
	return []byte(b.String())
}
