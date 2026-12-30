package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestZeitTextformat(t *testing.T) {
	q := &Quiz{Titel: "T", Zeit: 30, OhneTempo: true}
	for _, zeit := range []int{0, 60, ohneZeitlimit} {
		q.Fragen = append(q.Fragen, Frage{Typ: typText, Text: "A", Loesungen: []string{"x"}, Zeit: zeit})
	}
	zurueck, err := quizLesen(quizSchreiben(q))
	if err != nil || !reflect.DeepEqual(q, zurueck) {
		t.Fatalf("%v\n%+v\n%+v", err, q, zurueck)
	}
	if ist := fmt.Sprint(q.zeitlimit(0), q.zeitlimit(1), q.zeitlimit(2)); ist != "30s 1m0s 0s" {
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
		if _, err := quizLesen([]byte(text)); err == nil || !strings.Contains(err.Error(), teil) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestTempoPunkte(t *testing.T) {
	ist := []int{}
	for _, s := range []int{0, 3, 4, 8, 19, 20, 99} {
		ist = append(ist, tempoPunkte(time.Duration(s)*time.Second, 20*time.Second))
	}
	if fmt.Sprint(ist) != "[5 5 4 3 1 0 0]" {
		t.Error(ist)
	}
	if p := tempoPunkte(1<<63-1, 20*time.Second); p != 0 {
		t.Error(p)
	}
}

func TestTempoZaehltLetzteAenderung(t *testing.T) {
	null := 0.0
	s := neuesSpiel(&Quiz{Zeit: 20, Fragen: []Frage{
		{Typ: typAuswahl, Antworten: []string{"a", "b"}, Richtig: []int{1}},
		{Typ: typSchaetzen, Zahl: 5}, {Typ: typSchaetzen, Zahl: 5, Toleranz: &null}}})
	k, _ := s.beitreten("K")
	// nach setzt den Beginn der Frage so, dass jetzt so viele Sekunden vergangen sind
	nach := func(sekunden int, wahl []int, text string) {
		t.Helper()
		s.beginn = time.Now().Add(-time.Duration(sekunden) * time.Second)
		if err := s.antworten(k, s.nr, wahl, text); err != nil {
			t.Fatal(err)
		}
	}
	punkte := func(soll int) {
		t.Helper()
		if ist := s.punkte(k, s.nr); ist != soll {
			t.Errorf("%d statt %d Punkte", ist, soll)
		}
	}
	s.weiter()
	nach(1, []int{0}, "")
	punkte(0) // schnell, aber falsch
	nach(9, []int{1}, "")
	punkte(13)
	nach(18, []int{1}, "") // dieselbe Antwort noch einmal
	punkte(13)
	nach(10, []int{0}, "")
	nach(18, []int{1}, "")
	punkte(11)
	s.quiz.OhneTempo = true
	punkte(10)
	s.quiz.OhneTempo = false
	s.phase, s.nr = phaseFrage, 1
	nach(1, nil, "7")
	punkte(10) // am nächsten dran: nur Genauigkeit
	s.nr = 2
	nach(1, nil, "5")
	punkte(15)
}

func TestZeitlimitLoestAuf(t *testing.T) {
	alt := nachfrist
	nachfrist = 50 * time.Millisecond
	t.Cleanup(func() { nachfrist = alt })
	s, neu := aufbau(t)
	lehrer, kind := neu(), neu()
	kind.soll(401, "/api/lehrkraft/uhr-stoppen", `{}`)
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	lehrer.soll(422, "/api/lehrkraft/speichern", `{"titel":"T","zeit":3,"fragen":[{"typ":"wahr-falsch","text":"A","richtig":[0]}]}`)
	lehrer.soll(422, "/api/lehrkraft/speichern", `{"titel":"T","fragen":[{"typ":"wahr-falsch","text":"A","richtig":[0],"zeit":-5}]}`)
	frage := `{"typ":"wahr-falsch","text":"A","richtig":[0]}`
	lehrer.soll(200, "/api/lehrkraft/speichern", `{"titel":"T","zeit":5,"fragen":[`+frage+`,`+frage+`]}`)
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"quiz-t.txt"}`)
	kind.soll(200, "/api/schueler/beitreten", `{"code":"`+s.spiel.Code+`","name":"K"}`)

	// Damit der Test nicht fünf Sekunden wartet, ist das Limit fast schon um
	verkuerzen := func() {
		s.mu.Lock()
		s.spiel.ende = time.Now().Add(100 * time.Millisecond)
		s.weckerStellen()
		s.mu.Unlock()
	}
	lehrer.weiter()
	v, _ := kind.live("/api/schueler/live", jede)
	if v.Frage.Ende-v.Frage.Beginn != 5000 || v.TempoMax != punkteTempo {
		t.Errorf("%+v", v.Frage)
	}
	verkuerzen()
	kind.live("/api/schueler/live", func(a ansicht) bool { return a.Phase == phaseAufloesung })
	kind.soll(409, "/api/schueler/antwort", `{"frage":0,"wahl":[0]}`)

	lehrer.weiter()
	lehrer.weiter()
	a, _ := lehrer.live("/api/lehrkraft/live", jede)
	verkuerzen()
	lehrer.soll(200, "/api/lehrkraft/uhr-stoppen", `{"stand":"`+a.Stand+`"}`)
	time.Sleep(300 * time.Millisecond)
	if v, _ := kind.live("/api/schueler/live", jede); v.Phase != phaseFrage || v.Frage.Nr != 1 || v.Frage.Ende != 0 {
		t.Errorf("Uhr gestoppt, trotzdem %+v", v)
	}
}
