package quiz

import (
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
	kurz, err := Lesen([]byte(kurzText))
	if err != nil {
		t.Fatal(err)
	}
	if text := string(Schreiben(kurz)); text != langText {
		t.Error(text)
	}
	lang, err := Lesen([]byte(langText))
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
		if _, err := Lesen([]byte(text)); err == nil || !strings.Contains(err.Error(), teil) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

// So kommt es aus einem KI-Chat: umrahmt, mit einer Leerzeile vor der Erklärung
func TestAusDemChat(t *testing.T) {
	q, err := Lesen([]byte("```text\nFrage: A?\n+ x\n- y\n\nErklärung: Weil\nErklaerung: x.\n\nB.\nWahr\n```\n"))
	if err != nil || len(q.Fragen) != 2 || q.Fragen[0].Erklaerung != "Weil x." || q.Fragen[1].Text != "B." {
		t.Fatalf("%v %+v", err, q)
	}
}

func TestSchaetzungLesen(t *testing.T) {
	for text, soll := range map[string]string{
		"330": "330||", "10 000 km": "10.000||km", "-5 °C": "-5||°C", "3,5 % +/- 0,5": "3,5|0,5|%",
		"330 ± 20 m": "330|20|m", "1.234,5+-10": "1234,5|10|", "12 m2": "12||m2",
	} {
		zahl, toleranz, einheit, err := schaetzungLesen(text)
		ist := ZahlText(zahl) + "|"
		if toleranz != nil {
			ist += ZahlText(*toleranz)
		}
		if ist += "|" + einheit; err != nil || ist != soll {
			t.Errorf("%s: %s %v", text, ist, err)
		}
	}
}
