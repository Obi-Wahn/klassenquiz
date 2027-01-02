package quiz

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"klassenquiz/beispiele"
)

func TestQuizHinUndZurueck(t *testing.T) {
	zehn := 10.5
	q := &Quiz{Titel: "Alles: +", Fach: "Mathe", Klasse: "7, 8b", Notizen: []string{"# oben"}, Fragen: []Frage{
		{Typ: TypAuswahl, Text: "# Frage: A?", Antworten: []string{"-9", "+ zwei", "Wahr"}, Richtig: []int{0, 2}, Notizen: []string{"# eins", "#zwei"}},
		{Typ: TypWahrFalsch, Text: "B", Antworten: []string{"Wahr", "Falsch"}, Richtig: []int{1}, Bild: "ein bild.png"},
		{Typ: TypSchaetzen, Text: "C", Zahl: -1234567.25, Toleranz: &zehn, Einheit: "°C"},
		{Typ: TypSchaetzen, Text: "D", Zahl: 0.1, Erklaerung: "Darum: + so"},
		{Typ: TypText, Text: "E", Loesungen: []string{"Lösung: x", "# y"}, Bild: "b.jpg"},
	}}
	zurueck, err := Lesen(Schreiben(q))
	if err != nil || !reflect.DeepEqual(q, zurueck) {
		t.Fatalf("%v\n%+v\n%+v", err, q, zurueck)
	}
}

func TestNeueArtenFehler(t *testing.T) {
	for text, teil := range map[string]string{
		"Frage: A\nSchätzen: viel":              "Zeile 2: Bitte eine Zahl",
		"Frage: A\nSchätzen: 1\nToleranz: -1":   "nicht negativ",
		"Frage: A\nWahr\nEinheit: m":            "Schätzfrage",
		"Frage: A\nWahr\nFach: Bio":             "vor der ersten Frage",
		"Frage: A\nWahr\nErklärung:":            "Text der Erklärung",
		"Frage: A\n+ x\nLösung: y":              "schon Antworten",
		"Frage: A\nLösung: y\nBild: ../pin.jpg": "Ordner bilder",
	} {
		if _, err := Lesen([]byte(text)); err == nil || !strings.Contains(err.Error(), teil) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestPoolFormat(t *testing.T) {
	q := &Quiz{Titel: "Fragenpool", Fragen: []Frage{
		{Typ: TypText, Text: "E", Loesungen: []string{"x"}, Zuordnung: Zuordnung{"Bio", "7b, 8", "Zelle: Kern"}},
		{Typ: TypWahrFalsch, Text: "B", Antworten: []string{"Wahr", "Falsch"}, Richtig: []int{1}},
	}}
	roh := Schreiben(q)
	if zurueck, err := FragenLesen(roh, true); err != nil || !reflect.DeepEqual(q, zurueck) {
		t.Errorf("%v\n%+v", err, zurueck)
	}
	if _, err := Lesen(roh); err == nil {
		t.Error("Im Quiz stehen Fach und Klasse nur oben")
	}
}

func TestQuizLesen(t *testing.T) {
	q, err := Lesen([]byte("\xef\xbb\xbf# Notiz\r\nTitel: Probe\r\n\r\nFrage: A?\r\n+ 2\r\n- -9\r\n+ 11\r\nFRAGE: B.\r\n  falsch\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	soll := &Quiz{Titel: "Probe", Notizen: []string{"# Notiz"}, Fragen: []Frage{
		{Typ: TypAuswahl, Text: "A?", Antworten: []string{"2", "-9", "11"}, Richtig: []int{0, 2}},
		{Typ: TypWahrFalsch, Text: "B.", Antworten: []string{"Wahr", "Falsch"}, Richtig: []int{1}}}}
	if !reflect.DeepEqual(q, soll) {
		t.Fatalf("%+v", q)
	}
}

func TestQuizFehler(t *testing.T) {
	for text, teil := range map[string]string{
		"":                     "noch keine Frage",
		"Frage: A?":            "Zeile 1: Zu dieser Frage fehlen",
		"Frage: A?\n- x\n- y":  "keine Antwort mit +",
		"Frage: A?\n+ x":       "mindestens zwei",
		"Frage: A?\n+ x\nWahr": "schon Antworten",
		"Frage: A?\nWahr\n+ x": "Zeile 3",
		"Hallo":                "Zeile 1",
		"Frage: A?\nHallo":     "Zeile 2",
		"Frage:\nWahr":         "fehlt der Text",
		"Frage: \xe4?\nWahr":   "UTF-8",
		"Frage: A?\n" + strings.Repeat("+ x\n", 7): "Mehr als 6",
	} {
		if _, err := Lesen([]byte(text)); err == nil || !strings.Contains(err.Error(), teil) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestBeispieleSindGueltig(t *testing.T) {
	ordner := filepath.Join(t.TempDir(), "daten", "quizze")
	if err := beispiele.Anlegen(ordner); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(ordner, "kaputt.txt"), []byte("Frage: ?"), 0o644)
	liste, err := Liste(ordner)
	if err != nil || len(liste) != 5 {
		t.Fatal(liste, err)
	}
	for _, e := range liste {
		if (e.Fehler != "") != (e.Datei == "kaputt.txt") {
			t.Errorf("%+v", e)
		}
	}
}
