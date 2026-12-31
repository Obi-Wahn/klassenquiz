package server

import (
	"io"
	"strings"
	"testing"

	"klassenquiz/internal/quiz"
	"klassenquiz/internal/spiel"
)

func TestAuswertungAlsDatei(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, kind := neu(), neu()
	const pfad = "/api/lehrkraft/auswertung.csv"
	holen := func(g *geraet, soll int) (string, string) {
		t.Helper()
		a, err := g.c.Get(g.url + pfad)
		if err != nil {
			t.Fatal(err)
		}
		defer a.Body.Close()
		if a.StatusCode != soll {
			t.Errorf("%d statt %d", a.StatusCode, soll)
		}
		roh, _ := io.ReadAll(a.Body)
		return string(roh), a.Header.Get("Content-Disposition")
	}
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	holen(lehrer, 409)
	s.mu.Lock()
	s.spiel = spiel.Neu(&quiz.Quiz{Titel: "Test: 1/2", Fragen: []quiz.Frage{{Typ: quiz.TypWahrFalsch, Text: "Schwer", Antworten: []string{"Wahr", "Falsch"}, Richtig: []int{0}}}})
	s.spiel.Beitreten("Kind")
	s.spiel.Phase = spiel.PhaseEnde
	s.mu.Unlock()
	holen(kind, 401)
	text, name := holen(lehrer, 200)
	if !strings.HasPrefix(text, "\ufeffNr.;Frage;") || !strings.Contains(text, "\r\n1;Schwer;Wahr;") || strings.Contains(text, "Kind") {
		t.Error(text)
	}
	if !strings.Contains(name, "Test%201%202") && !strings.Contains(name, "Test 12") {
		t.Error(name)
	}
}
