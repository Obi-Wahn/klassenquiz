package main

import (
	"testing"
	"time"
)

func TestAlleFertig(t *testing.T) {
	s := neuesSpiel(&Quiz{Fragen: []Frage{{Typ: typAuswahl, Antworten: []string{"a", "b"}, Richtig: []int{0}}}})
	jetzt := time.Now()
	soll := func(was string, fertig, spaeter bool) {
		t.Helper()
		if f, p := s.alleFertig(jetzt); f != fertig || !p.IsZero() != spaeter {
			t.Errorf("%s: %v %v", was, f, p)
		}
	}
	s.weiter()
	soll("niemand da", false, false)
	a, _ := s.beitreten("A")
	b, _ := s.beitreten("B")
	a.verbunden, b.verbunden = 1, 1
	s.antworten(a, 0, []int{0}, "")
	soll("B fehlt", false, false)
	b.verbunden, b.getrennt = 0, jetzt.Add(-time.Second)
	soll("B eben abgerissen", false, true)
	b.getrennt = jetzt.Add(-time.Minute)
	soll("B lange weg", true, false)
	a.verbunden = 0
	soll("WLAN weg", false, false)
	s.antworten(b, 0, []int{1}, "")
	soll("alle geantwortet, Geräte aus", true, false)
}

func TestVonSelbstWeiter(t *testing.T) {
	alt1, alt2 := wartesekunde, wartenAufGeraet
	wartesekunde, wartenAufGeraet = 50*time.Millisecond, 150*time.Millisecond // 3 und 10 „Sekunden“: 150 und 500 ms
	t.Cleanup(func() { wartesekunde, wartenAufGeraet = alt1, alt2 })
	s, neu := aufbau(t)
	lehrer, a, b := neu(), neu(), neu()
	a.soll(401, "/api/lehrkraft/pausieren", `{}`)
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	frage := `{"typ":"wahr-falsch","text":"A","richtig":[0]}`
	lehrer.soll(200, "/api/lehrkraft/speichern", `{"titel":"T","fragen":[`+frage+`,`+frage+`,`+frage+`]}`)
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"quiz-t.txt"}`)
	var bWeg func() error
	for i, g := range []*geraet{a, b} {
		g.soll(200, "/api/schueler/beitreten", `{"code":"`+s.spiel.Code+`","name":"`+string(rune('A'+i))+`"}`)
		offen, err := g.c.Get(g.url + "/api/schueler/live") // bleibt verbunden
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { offen.Body.Close() })
		bWeg = offen.Body.Close // am Ende die von B
	}
	bleibt := func(phase string, nr int) {
		t.Helper()
		time.Sleep(700 * time.Millisecond)
		if v, _ := lehrer.live("/api/lehrkraft/live", jede); v.Phase != phase || v.Frage != nil && v.Frage.Nr != nr || v.WeiterUm != 0 {
			t.Errorf("%s %+v", v.Phase, v.Frage)
		}
	}
	wartet := func(phase string) ansicht {
		t.Helper()
		v, _ := lehrer.live("/api/lehrkraft/live", func(v ansicht) bool { return v.Phase == phase })
		return v
	}

	lehrer.weiter()
	a.soll(200, "/api/schueler/antwort", `{"frage":0,"wahl":[0]}`)
	bleibt(phaseFrage, 0) // B fehlt noch
	b.soll(200, "/api/schueler/antwort", `{"frage":0,"wahl":[1]}`)
	if v, _ := lehrer.live("/api/beamer/live", jede); v.WeiterUm-v.WeiterAb != 150 {
		t.Errorf("%+v", v)
	}
	wartet(phaseAufloesung)
	bleibt(phaseAufloesung, 0) // hier entscheidet die Lehrkraft

	lehrer.weiter()
	if v := wartet(phaseFrage); v.Frage.Nr != 1 {
		t.Error(v.Frage.Nr)
	}
	// B verliert die Verbindung: kurz warten, dann ohne B auflösen
	bWeg()
	a.soll(200, "/api/schueler/antwort", `{"frage":1,"wahl":[0]}`)
	wartet(phaseAufloesung)

	// Pausiert bleibt der Zwischenstand stehen, fortgesetzt zählt er von vorn
	lehrer.weiter()
	lehrer.soll(200, "/api/lehrkraft/pausieren", `{"pausiert":true}`)
	bleibt(phaseZwischenstand, 0)
	lehrer.soll(200, "/api/lehrkraft/effekte", `{"weiter":5}`)
	lehrer.soll(200, "/api/lehrkraft/pausieren", `{"pausiert":false}`)
	if v := wartet(phaseZwischenstand); v.WeiterUm-v.WeiterAb != 250 || v.Pausiert {
		t.Errorf("%+v", v)
	}
	wartet(phaseFrage)

	// Die Pause gilt über den Schritt hinaus
	lehrer.soll(200, "/api/lehrkraft/pausieren", `{"pausiert":true}`)
	a.soll(200, "/api/schueler/antwort", `{"frage":2,"wahl":[0]}`)
	bleibt(phaseFrage, 2)

	// Abgeschaltet löst nur die Lehrkraft auf, wieder eingeschaltet gilt es sofort
	lehrer.soll(200, "/api/lehrkraft/effekte", `{"aufloesen":0}`)
	lehrer.soll(200, "/api/lehrkraft/pausieren", `{"pausiert":false}`)
	bleibt(phaseFrage, 2)
	lehrer.soll(200, "/api/lehrkraft/effekte", `{"aufloesen":3}`)
	wartet(phaseAufloesung)
}
