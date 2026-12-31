package server

import (
	"testing"
	"time"

	"klassenquiz/internal/spiel"
)

func TestVonSelbstWeiter(t *testing.T) {
	alt1, alt2 := wartesekunde, spiel.WartenAufGeraet
	wartesekunde, spiel.WartenAufGeraet = 50*time.Millisecond, 150*time.Millisecond // 3 und 10 „Sekunden“: 150 und 500 ms
	t.Cleanup(func() { wartesekunde, spiel.WartenAufGeraet = alt1, alt2 })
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
	wartet := func(phase string) spiel.Ansicht {
		t.Helper()
		v, _ := lehrer.live("/api/lehrkraft/live", func(v spiel.Ansicht) bool { return v.Phase == phase })
		return v
	}

	lehrer.weiter()
	a.soll(200, "/api/schueler/antwort", `{"frage":0,"wahl":[0]}`)
	bleibt(spiel.PhaseFrage, 0) // B fehlt noch
	b.soll(200, "/api/schueler/antwort", `{"frage":0,"wahl":[1]}`)
	if v, _ := lehrer.live("/api/beamer/live", jede); v.WeiterUm-v.WeiterAb != 150 {
		t.Errorf("%+v", v)
	}
	wartet(spiel.PhaseAufloesung)
	bleibt(spiel.PhaseAufloesung, 0) // hier entscheidet die Lehrkraft

	lehrer.weiter()
	if v := wartet(spiel.PhaseFrage); v.Frage.Nr != 1 {
		t.Error(v.Frage.Nr)
	}
	// B verliert die Verbindung: kurz warten, dann ohne B auflösen
	bWeg()
	a.soll(200, "/api/schueler/antwort", `{"frage":1,"wahl":[0]}`)
	wartet(spiel.PhaseAufloesung)

	// Pausiert bleibt der Zwischenstand stehen, fortgesetzt zählt er von vorn
	lehrer.weiter()
	lehrer.soll(200, "/api/lehrkraft/pausieren", `{"pausiert":true}`)
	bleibt(spiel.PhaseZwischenstand, 0)
	lehrer.soll(200, "/api/lehrkraft/effekte", `{"weiter":5}`)
	lehrer.soll(200, "/api/lehrkraft/pausieren", `{"pausiert":false}`)
	if v := wartet(spiel.PhaseZwischenstand); v.WeiterUm-v.WeiterAb != 250 || v.Pausiert {
		t.Errorf("%+v", v)
	}
	wartet(spiel.PhaseFrage)

	// Die Pause gilt über den Schritt hinaus
	lehrer.soll(200, "/api/lehrkraft/pausieren", `{"pausiert":true}`)
	a.soll(200, "/api/schueler/antwort", `{"frage":2,"wahl":[0]}`)
	bleibt(spiel.PhaseFrage, 2)

	// Abgeschaltet löst nur die Lehrkraft auf, wieder eingeschaltet gilt es sofort
	lehrer.soll(200, "/api/lehrkraft/effekte", `{"aufloesen":0}`)
	lehrer.soll(200, "/api/lehrkraft/pausieren", `{"pausiert":false}`)
	bleibt(spiel.PhaseFrage, 2)
	lehrer.soll(200, "/api/lehrkraft/effekte", `{"aufloesen":3}`)
	wartet(spiel.PhaseAufloesung)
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
		s.spiel.Ende = time.Now().Add(100 * time.Millisecond)
		s.weckerStellen()
		s.mu.Unlock()
	}
	lehrer.weiter()
	v, _ := kind.live("/api/schueler/live", jede)
	if v.Frage.Ende-v.Frage.Beginn != 5000 || v.TempoMax != spiel.PunkteTempo {
		t.Errorf("%+v", v.Frage)
	}
	verkuerzen()
	kind.live("/api/schueler/live", func(a spiel.Ansicht) bool { return a.Phase == spiel.PhaseAufloesung })
	kind.soll(409, "/api/schueler/antwort", `{"frage":0,"wahl":[0]}`)

	lehrer.weiter()
	lehrer.weiter()
	a, _ := lehrer.live("/api/lehrkraft/live", jede)
	verkuerzen()
	lehrer.soll(200, "/api/lehrkraft/uhr-stoppen", `{"stand":"`+a.Stand+`"}`)
	time.Sleep(300 * time.Millisecond)
	if v, _ := kind.live("/api/schueler/live", jede); v.Phase != spiel.PhaseFrage || v.Frage.Nr != 1 || v.Frage.Ende != 0 {
		t.Errorf("Uhr gestoppt, trotzdem %+v", v)
	}
}
