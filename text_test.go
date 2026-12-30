package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const kurzText = `Titel: Frankreich

1. Wie heißt die Hauptstadt?
+ Paris
– Lyon
•	Nizza

Welche Aussage stimmt: Es grenzt an Spanien?
Wahr

# Notiz
Wie hoch ist der Eiffelturm?
Schätzen: 330 m ± 20

Sortiere nach der Zeit.

1. Karl der Große

2. Napoleon

Was gehört zusammen?

Seine = Paris
Paar: Rhône = Lyon

7) Wie viel ist x, wenn 2x = 6?
Lösung: 3
`

const langText = `Titel: Frankreich

Frage: Wie heißt die Hauptstadt?
+ Paris
- Lyon
- Nizza

Frage: Welche Aussage stimmt: Es grenzt an Spanien?
Wahr

# Notiz
Frage: Wie hoch ist der Eiffelturm?
Schätzen: 330
Toleranz: 20
Einheit: m

Frage: Sortiere nach der Zeit.
1. Karl der Große
2. Napoleon

Frage: Was gehört zusammen?
Paar: Seine = Paris
Paar: Rhône = Lyon

Frage: Wie viel ist x, wenn 2x = 6?
Lösung: 3
`

func TestKurzformen(t *testing.T) {
	kurz, err := quizLesen([]byte(kurzText))
	if err != nil {
		t.Fatal(err)
	}
	if text := string(quizSchreiben(kurz)); text != langText {
		t.Error(text)
	}
	lang, err := quizLesen([]byte(langText))
	if err != nil || !reflect.DeepEqual(kurz, lang) {
		t.Errorf("%v\n%+v\n%+v", err, kurz, lang)
	}
	for text, teil := range map[string]string{
		"A?\n+ x\n- y\nB?\nWahr":       "Zeile 4: Antworten beginnen",
		"A?\n+ x\n- y\n\nLosung: z":    "Zeile 5: Zu dieser Frage fehlen",
		"A?\nSchätzen: 1/2":            "Zeile 2: Bitte eine Zahl",
		"A?\nSchätzen: 5 ± x":          "Zeile 2: Bitte eine Zahl",
		"A?\n1. x\n2. y\n\n4. B?\n+ x": "Zeile 5: Diese Frage braucht",
	} {
		if _, err := quizLesen([]byte(text)); err == nil || !strings.Contains(err.Error(), teil) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestSchaetzungLesen(t *testing.T) {
	for text, soll := range map[string]string{
		"330": "330||", "10 000 km": "10.000||km", "-5 °C": "-5||°C", "3,5 % +/- 0,5": "3,5|0,5|%",
		"330 ± 20 m": "330|20|m", "1.234,5+-10": "1234,5|10|", "12 m2": "12||m2",
	} {
		zahl, toleranz, einheit, err := schaetzungLesen(text)
		ist := zahlText(zahl) + "|"
		if toleranz != nil {
			ist += zahlText(*toleranz)
		}
		if ist += "|" + einheit; err != nil || ist != soll {
			t.Errorf("%s: %s %v", text, ist, err)
		}
	}
}

func TestTextansicht(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, kind := neu(), neu()
	kind.soll(401, "/api/lehrkraft/als-text", `{}`)
	kind.soll(401, "/api/lehrkraft/aus-text", `{}`)
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	hin := func(text string) (int, map[string]any) {
		roh, _ := json.Marshal(map[string]string{"text": text})
		return lehrer.postLesen("/api/lehrkraft/aus-text", string(roh))
	}

	// Jedes Beispiel übersteht den Weg Text -> Felder -> Text
	dateien, _ := filepath.Glob(filepath.Join(s.quizOrdner, "*.txt"))
	for _, d := range dateien {
		roh, _ := os.ReadFile(d)
		q, _ := quizLesen(roh)
		st, m := hin(string(roh))
		if st != 200 || len(m["hinweise"].([]any)) != 0 {
			t.Fatal(d, st, m)
		}
		felder, _ := json.Marshal(m["quiz"])
		if _, m = lehrer.postLesen("/api/lehrkraft/als-text", string(felder)); m["text"] != string(quizSchreiben(q)) {
			t.Error(d, m)
		}
	}
	if len(dateien) != 3 {
		t.Error(dateien)
	}

	if st, m := hin("Titel: Leer\n# Notiz"); st != 200 || len(m["quiz"].(map[string]any)["fragen"].([]any)) != 0 {
		t.Error("Ein Quiz ohne Fragen lässt sich nicht weiterschreiben:", st, m)
	}
	if st, m := hin("A?\nBild: fehlt.png\nWahr"); st != 200 || len(m["hinweise"].([]any)) != 1 {
		t.Error(st, m)
	}
	if st, m := hin("A?\n+ x"); st != 422 || !strings.HasPrefix(m["fehler"].(string), "Zeile 1:") {
		t.Error(st, m)
	}
	if st, m := lehrer.postLesen("/api/lehrkraft/als-text", `{"fragen":[{"typ":"wahr-falsch","text":"A","richtig":[0]},{"typ":"text","text":"B"}]}`); st != 422 || m["frage"] != 1.0 {
		t.Error(st, m)
	}
}
