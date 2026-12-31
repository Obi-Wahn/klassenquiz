package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"klassenquiz/internal/quiz"
)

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
		q, _ := quiz.Lesen(roh)
		st, m := hin(string(roh))
		if st != 200 || len(m["hinweise"].([]any)) != 0 {
			t.Fatal(d, st, m)
		}
		felder, _ := json.Marshal(m["quiz"])
		if _, m = lehrer.postLesen("/api/lehrkraft/als-text", string(felder)); m["text"] != string(quiz.Schreiben(q)) {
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
