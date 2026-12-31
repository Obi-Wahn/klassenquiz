package quiz

import (
	"reflect"
	"strings"
	"testing"
)

func TestOrdnenTonAufdeckenHinUndZurueck(t *testing.T) {
	q := &Quiz{Titel: "Neu", Fragen: []Frage{
		{Typ: TypReihenfolge, Text: "A", Antworten: []string{"1. Advent", "Titel: x", "= y"}, Ton: "lied.mp3", TonGeraete: true},
		{Typ: TypZuordnen, Text: "B", Links: []string{"2+3", "a=b", "12:00"}, Antworten: []string{"5", "c = d", "Mittag"}},
		{Typ: TypText, Text: "C", Loesungen: []string{"Turm"}, Bild: "t.png", Aufdecken: 7},
		{Typ: TypAuswahl, Text: "D", Antworten: []string{"x", "y"}, Richtig: []int{1}, Bild: "t.png", Aufdecken: aufdeckVonHand},
	}}
	zurueck, err := Lesen(Schreiben(q))
	if err != nil || !reflect.DeepEqual(q, zurueck) {
		t.Fatalf("%v\n%+v\n%+v", err, q, zurueck)
	}
	for i, f := range q.Fragen {
		e := FrageEingabeAus(f)
		if g, err := e.Frage(); err != nil || !reflect.DeepEqual(*g, f) {
			t.Errorf("Editor, Frage %d: %v\n%+v\n%+v", i, err, g, f)
		}
	}
}

func TestOrdnenTonAufdeckenFehler(t *testing.T) {
	for text, teil := range map[string]string{
		"1. x":                                  "mindestens zwei Schritte",
		"1. x\n3. y":                            "Nummer 2 erwartet",
		"1. x\n2.":                              "fehlt der Text",
		"1. x\nPaar: a = b":                     "schon Antworten",
		"Paar: a":                               "Ein Paar sieht so aus",
		"Paar: a = b\nPaar: a = c":              "links doppelt",
		"Wahr\nTon: ../pin.json":                "Ordner toene",
		"Wahr\nTon auf Geräten: ja":             "zusammen mit",
		"+ a\n- b\nAufdecken: 5":                "fehlt das Bild",
		"Wahr\nBild: a.png\nAufdecken: 5":       "Aufdecken geht nur",
		"Lösung: a\nBild: a.webp\nAufdecken: 5": "JPG oder PNG",
		"Lösung: a\nBild: a.png\nAufdecken: 0":  "1 bis 120",
		strings.Repeat("Paar: a = b\n", 7):      "Mehr als 6 Paare",
	} {
		if _, err := Lesen([]byte("Frage: A\n" + text)); err == nil || !strings.Contains(err.Error(), teil) {
			t.Errorf("%q: %v", text, err)
		}
	}
	halb := FrageEingabe{Typ: TypZuordnen, Text: "A", Links: []string{"a", "", "c"}, Antworten: []string{"b", "", ""}}
	if _, err := halb.Frage(); err == nil || !strings.Contains(err.Error(), "eine Seite leer") {
		t.Error(err)
	}
}
