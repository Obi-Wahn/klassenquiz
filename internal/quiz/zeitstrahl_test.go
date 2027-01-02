package quiz

import (
	"reflect"
	"strings"
	"testing"
)

func TestZeitstrahlHinUndZurueck(t *testing.T) {
	q := &Quiz{Titel: "Neu", Fragen: []Frage{
		{Typ: TypZeitstrahl, Text: "A", Links: []string{"44 v. Chr.", "um 800", "14. Juli 1789"}, Antworten: []string{"a", "b = c", "1. d"}, ZeitenZeigen: true},
		{Typ: TypZeitstrahl, Text: "B", Antworten: []string{"E = mc²", "b", "= c"}},
		{Typ: TypZeitstrahl, Text: "C", Links: []string{"", "1900"}, Antworten: []string{"x=y", "z"}},
	}}
	zurueck, err := Lesen(Schreiben(q))
	if err != nil || !reflect.DeepEqual(q, zurueck) {
		t.Fatalf("%v\n%s\n%+v\n%+v", err, Schreiben(q), q, zurueck)
	}
	for i, f := range q.Fragen {
		e := FrageEingabeAus(f)
		if g, err := e.Frage(); err != nil || !reflect.DeepEqual(*g, f) {
			t.Errorf("Editor, Frage %d: %v\n%+v\n%+v", i, err, g, f)
		}
		if k, err := e.VonSchuelern(); err != nil || k.ZeitenZeigen != f.ZeitenZeigen || !reflect.DeepEqual(k.Links, f.Links) {
			t.Errorf("Einreichen, Frage %d: %v\n%+v", i, err, k)
		}
	}
}

func TestZeitstrahlKurzform(t *testing.T) {
	q, err := Lesen([]byte("Ordne.\n\nZeitstrahl: mit Daten\n\n1. 1492=Kolumbus\n\n2. 1517 = Luther\n\nNächste Frage\nWahr\n"))
	if err != nil || len(q.Fragen) != 2 || !q.Fragen[0].ZeitenZeigen || !reflect.DeepEqual(q.Fragen[0].Links, []string{"1492", "1517"}) {
		t.Fatalf("%v %+v", err, q)
	}
}

func TestZeitstrahlFehler(t *testing.T) {
	const mit, nur = "Zeitstrahl: mit Jahreszahlen\n", "Zeitstrahl: nur Ereignisse\n"
	for text, teil := range map[string]string{
		mit:                              "mindestens zwei Ereignisse",
		nur + "1. a":                     "mindestens zwei Ereignisse",
		mit + "1. a\n2. b":               "fehlen die Zeitangaben",
		mit + "1. 1492 = a\n2. b":        "Bei „b“ fehlt die Zeitangabe",
		nur + "1. =":                     "fehlt das Ereignis",
		"1. a\nZeitstrahl:\n2. b":        "steht vor den nummerierten",
		"Wahr\n" + mit:                   "schon Antworten",
		"Zeitstrahl: bunt":               "mit Jahreszahlen“ oder",
		nur + "1. 1517 = a\n2. 1492 = b": "1492 steht hinter 1517",
		nur + "1. 44 v. Chr. = a\n2. 100 v.Chr. = b": "steht hinter",
	} {
		if _, err := Lesen([]byte("Frage: A\n" + text)); err == nil || !strings.Contains(err.Error(), teil) {
			t.Errorf("%q: %v", text, err)
		}
	}
	halb := FrageEingabe{Typ: TypZeitstrahl, Text: "A", Links: []string{"1", "2"}, Antworten: []string{"a", ""}}
	if _, err := halb.Frage(); err == nil || !strings.Contains(err.Error(), "fehlt das Ereignis") {
		t.Error(err)
	}
}
