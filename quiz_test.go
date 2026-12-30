package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestQuizLesen(t *testing.T) {
	q, err := quizLesen([]byte("\xef\xbb\xbf# Notiz\r\nTitel: Probe\r\n\r\nFrage: A?\r\n+ 2\r\n- -9\r\n+ 11\r\nFRAGE: B.\r\n  falsch\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	soll := &Quiz{Titel: "Probe", Notizen: []string{"# Notiz"}, Fragen: []Frage{
		{Typ: typAuswahl, Text: "A?", Antworten: []string{"2", "-9", "11"}, Richtig: []int{0, 2}},
		{Typ: typWahrFalsch, Text: "B.", Antworten: []string{"Wahr", "Falsch"}, Richtig: []int{1}}}}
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
		if _, err := quizLesen([]byte(text)); err == nil || !strings.Contains(err.Error(), teil) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestBeispieleSindGueltig(t *testing.T) {
	ordner := filepath.Join(t.TempDir(), "daten", "quizze")
	if err := beispieleAnlegen(ordner); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(ordner, "kaputt.txt"), []byte("Frage: ?"), 0o644)
	liste, err := quizListe(ordner)
	if err != nil || len(liste) != 4 {
		t.Fatal(liste, err)
	}
	for _, e := range liste {
		if (e.Fehler != "") != (e.Datei == "kaputt.txt") {
			t.Errorf("%+v", e)
		}
	}
}
