package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"klassenquiz/internal/spiel"
)

func TestDemo(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, fremd := neu(), neu()
	const start = "/api/lehrkraft/demo/start"
	lehrer.soll(401, start, `{"datei":"beispiel-schaetzen-und-bilder.txt"}`)
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	lehrer.soll(404, start, `{"datei":"../pin.json"}`)

	// Nebenher läuft ein echtes Quiz, das nichts merken darf
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"beispiel-allgemeinwissen.txt"}`)
	echt := s.spiel
	vorher := echt.Stand()

	a, err := lehrer.c.Post(lehrer.url+start, "application/json", strings.NewReader(`{"datei":"beispiel-ordnen-hoeren-aufdecken.txt","frage":3}`))
	if err != nil {
		t.Fatal(err)
	}
	var d struct {
		Demo   string
		Fragen []demoFrage
		Stand  demoStand
	}
	json.NewDecoder(a.Body).Decode(&d)
	a.Body.Close()
	if len(d.Fragen) != 4 || d.Stand != (demoStand{Nr: 3, Teile: 16, Aufgedeckt: 1}) {
		t.Fatalf("%+v", d)
	}
	zeigen := func(status int, rest string) {
		t.Helper()
		lehrer.soll(status, "/api/lehrkraft/demo/zeigen", `{"demo":"`+d.Demo+`",`+rest+`}`)
	}
	beamer, schueler := "/api/lehrkraft/demo/live/beamer?demo="+d.Demo, "/api/lehrkraft/demo/live/schueler?demo="+d.Demo

	// Die Lösung steht erst nach dem Auflösen in den Ansichten, das Bild ist abrufbar
	v, roh := lehrer.live(schueler, jede)
	if v.Phase != spiel.PhaseFrage || strings.Contains(roh, "Leuchtturm") {
		t.Errorf("%s", roh)
	}
	if b, err := lehrer.c.Get(lehrer.url + v.Frage.Bild); err != nil || b.StatusCode != 200 {
		t.Error("Das Bild fehlt in der Demo", b, err)
	} else {
		b.Body.Close()
	}
	zeigen(200, `"nr":3,"aufgedeckt":99`)
	if v, _ := lehrer.live(beamer, jede); v.Frage.Aufgedeckt != 16 {
		t.Errorf("%+v", v.Frage)
	}
	lehrer.soll(200, "/api/lehrkraft/demo/antwort", `{"demo":"`+d.Demo+`","frage":3,"text":"leuchtturm"}`)
	zeigen(200, `"nr":3,"loesung":true`)
	if v, _ := lehrer.live(schueler, jede); v.WarRichtig == nil || !*v.WarRichtig {
		t.Errorf("%+v", v)
	}
	if v, _ := lehrer.live(beamer, jede); v.Frage.Loesung != "Leuchtturm" || v.Frage.AllesRichtig != 1 {
		t.Errorf("%+v", v.Frage)
	}
	zeigen(200, `"nr":0`)
	zeigen(400, `"nr":4`)

	if s.spiel != echt || echt.Stand() != vorher || len(echt.Teilnehmer) != 0 {
		t.Error("Die Demo hat das laufende Quiz verändert")
	}

	// Ohne Anmeldung gibt es nichts zu sehen, und nur die Demo darf in einen Rahmen
	if b, _ := fremd.c.Get(fremd.url + beamer); b.StatusCode != http.StatusUnauthorized {
		t.Error(b.StatusCode)
	}
	for pfad, erlaubt := range map[string]bool{"/beamer?demo=x": true, "/schueler?demo=x": true, "/beamer": false, "/lehrkraft?demo=x": false} {
		b, _ := fremd.c.Get(fremd.url + pfad)
		b.Body.Close()
		if strings.Contains(b.Header.Get("Content-Security-Policy"), "frame-ancestors 'self'") != erlaubt {
			t.Error(pfad)
		}
	}
	for range maxDemos {
		lehrer.soll(200, start, `{"datei":"beispiel-allgemeinwissen.txt"}`)
	}
	zeigen(404, `"nr":0`)
}
