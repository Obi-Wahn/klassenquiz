package quiz

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestZeitTextformat(t *testing.T) {
	q := &Quiz{Titel: "T", Zeit: 30, OhneTempo: true}
	for _, zeit := range []int{0, 60, ohneZeitlimit} {
		q.Fragen = append(q.Fragen, Frage{Typ: TypText, Text: "A", Loesungen: []string{"x"}, Zeit: zeit})
	}
	zurueck, err := Lesen(Schreiben(q))
	if err != nil || !reflect.DeepEqual(q, zurueck) {
		t.Fatalf("%v\n%+v\n%+v", err, q, zurueck)
	}
	if ist := fmt.Sprint(q.Zeitlimit(0), q.Zeitlimit(1), q.Zeitlimit(2)); ist != "30s 1m0s 0s" {
		t.Error(ist)
	}
	for text, soll := range map[string]int{"30": 30, " 45 s": 45, "20 Sekunden": 20, "Ohne": ohneZeitlimit} {
		if ist, err := zeitLesen(text); err != nil || ist != soll {
			t.Error(text, ist, err)
		}
	}
	for text, teil := range map[string]string{
		"Zeit: 2\nFrage: A\nWahr":     "Zeile 1: Das Zeitlimit",
		"Frage: A\nWahr\nZeit: lang":  "Zeile 3: Bei „Zeit:“",
		"Frage: A\nWahr\nTempo: aus":  "ganze Quiz",
		"Tempo: viel\nFrage: A\nWahr": "„an“ oder „aus“",
	} {
		if _, err := Lesen([]byte(text)); err == nil || !strings.Contains(err.Error(), teil) {
			t.Errorf("%q: %v", text, err)
		}
	}
}
