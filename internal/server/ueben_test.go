package server

import (
	"slices"
	"strings"
	"testing"

	"klassenquiz/internal/spiel"
)

func TestUeben(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, anna, ben := neu(), neu(), neu()
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"beispiel-schaetzen-und-bilder.txt"}`)
	anna.soll(200, "/api/schueler/beitreten", `{"code":"`+s.spiel.Code+`","name":"Anna"}`)
	ben.soll(200, "/api/schueler/beitreten", `{"code":"`+s.spiel.Code+`","name":"Ben"}`)
	seite := func(g *geraet) spiel.Ansicht { v, _ := g.live("/api/schueler/live", jede); return v }
	const alles, falsche = `{"was":"alles"}`, `{"was":"falsche"}`

	lehrer.weiter()
	anna.soll(409, "/api/schueler/ueben", alles) // erst nach dem Quiz
	anna.soll(200, "/api/schueler/antwort", `{"frage":0,"text":"320"}`)
	for s.spiel.Phase != spiel.PhaseEnde {
		lehrer.weiter()
	}
	if v := seite(anna); v.Falsche != 3 || v.Ueben != nil {
		t.Fatalf("%+v", v)
	}
	vorher := s.spiel.Rangliste()

	// Alle Fragen: Die Lösung kommt erst nach der Antwort
	anna.soll(200, "/api/schueler/ueben", alles)
	anna.soll(200, "/api/schueler/ueben", alles)              // doppelt getippt
	anna.soll(200, "/api/schueler/ueben", `{"was":"weiter"}`) // ohne Antwort geht es nicht weiter
	v, roh := anna.live("/api/schueler/live", jede)
	if v.Phase != spiel.PhaseFrage || v.Ueben.Pos != 0 || v.Ueben.Von != 4 || v.Frage.AmNaechsten || strings.Contains(roh, "loesung") {
		t.Errorf("%s", roh)
	}
	anna.soll(200, "/api/schueler/antwort", `{"frage":0,"text":"339"}`) // so nah wie Annas 320 im Quiz
	if v := seite(anna); v.Phase != spiel.PhaseAufloesung || !*v.WarRichtig || v.Plus != 0 {
		t.Errorf("%+v", v)
	}
	anna.soll(409, "/api/schueler/antwort", `{"frage":0,"text":"330"}`) // beim Üben zählt die erste Antwort
	anna.soll(200, "/api/schueler/ueben", `{"was":"weiter","pos":0}`)
	anna.soll(200, "/api/schueler/ueben", `{"was":"weiter","pos":0}`)
	anna.soll(200, "/api/schueler/antwort", `{"frage":1,"text":"500"}`)
	anna.soll(200, "/api/schueler/ueben", `{"was":"weiter","pos":1}`)

	// Ben übt gleichzeitig und steht woanders, jeder sieht sein Bild
	if v := seite(ben); v.Phase != spiel.PhaseEnde {
		t.Errorf("%+v", v)
	}
	ben.soll(200, "/api/schueler/ueben", falsche)
	bild := seite(anna).Frage.Bild
	if a, err := anna.c.Get(anna.url + bild); err != nil || a.StatusCode != 200 {
		t.Error("Das Bild fehlt beim Üben", a, err)
	} else {
		a.Body.Close()
	}
	if v := seite(ben); v.Ueben.Von != 4 || v.Ueben.Pos != 0 {
		t.Errorf("%+v", v.Ueben)
	}
	ben.soll(200, "/api/schueler/ueben", `{"was":"schluss"}`)

	anna.soll(200, "/api/schueler/antwort", `{"frage":2,"wahl":[1]}`)
	anna.soll(200, "/api/schueler/ueben", `{"was":"weiter","pos":2}`)
	anna.soll(200, "/api/schueler/antwort", `{"frage":3,"text":"das hexagon"}`)
	anna.soll(200, "/api/schueler/ueben", `{"was":"weiter","pos":3}`)
	if v := seite(anna); v.Phase != spiel.PhaseUebungsende || v.Ueben.Richtig != 3 {
		t.Errorf("%+v", v)
	}

	// Nur die falsche noch einmal
	anna.soll(200, "/api/schueler/ueben", falsche)
	if v := seite(anna); v.Frage.Nr != 1 || v.Ueben.Von != 1 {
		t.Errorf("%+v", v)
	}
	anna.soll(200, "/api/schueler/antwort", `{"frage":1,"text":"206"}`)
	anna.soll(200, "/api/schueler/ueben", `{"was":"weiter","pos":0}`)
	anna.soll(409, "/api/schueler/ueben", falsche) // nichts mehr falsch
	anna.soll(200, "/api/schueler/ueben", `{"was":"schluss"}`)

	if v := seite(anna); v.Phase != spiel.PhaseEnde || v.Falsche != 3 || v.Ich.Platz != 1 || !slices.Equal(vorher, s.spiel.Rangliste()) {
		t.Errorf("Üben darf das Ergebnis nicht ändern: %+v", v)
	}
	lehrer.soll(200, "/api/lehrkraft/beenden", `{}`)
	anna.soll(403, "/api/schueler/ueben", alles)
}
