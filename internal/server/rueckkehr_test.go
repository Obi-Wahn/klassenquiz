package server

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"klassenquiz/internal/netz"
	"klassenquiz/internal/spiel"
)

func TestWiederHereinkommen(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, mia, wieder, fremd := neu(), neu(), neu(), neu()
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"beispiel-allgemeinwissen.txt"}`)
	ein := func(name, mehr string) string {
		return `{"code":"` + s.spiel.Code + `","name":"` + name + `"` + mehr + `}`
	}
	const zurueck = `,"zurueck":true`
	mia.soll(200, "/api/schueler/beitreten", ein("Mia", ""))
	lehrer.weiter()
	mia.soll(200, "/api/schueler/antwort", `{"frage":0,"wahl":[2]}`)
	wieder.soll(409, "/api/schueler/beitreten", ein("Mia", ""))
	wieder.soll(403, "/api/schueler/beitreten", `{"code":"x","name":"Mia","zurueck":true}`)
	wieder.soll(409, "/api/schueler/beitreten", ein("Ben", zurueck))
	wieder.soll(200, "/api/schueler/beitreten", ein(" mia ", zurueck))
	fremd.soll(409, "/api/schueler/beitreten", ein("Mia", zurueck)) // drängelt sich nicht vor

	// Ohne die Lehrkraft geht nichts
	if v, _ := wieder.live("/api/schueler/live", jede); v.Weg != "rueckkehr" || v.Name != "Mia" || v.Frage != nil {
		t.Errorf("%+v", v)
	}
	wieder.soll(403, "/api/schueler/antwort", `{"frage":0,"wahl":[1]}`)
	wieder.soll(401, "/api/lehrkraft/rueckkehr", `{"nr":1,"ja":true}`)
	if _, roh := fremd.live("/api/beamer/live", jede); strings.Contains(roh, "rueckkehr") {
		t.Error("Die Anfrage geht nur die Lehrkraft etwas an")
	}

	entscheiden := func(ja bool) {
		t.Helper()
		v, _ := lehrer.live("/api/lehrkraft/live", func(v spiel.Ansicht) bool { return len(v.Rueckkehr) == 1 })
		if len(v.Rueckkehr) == 1 {
			lehrer.soll(200, "/api/lehrkraft/rueckkehr", fmt.Sprintf(`{"nr":%d,"ja":%t}`, v.Rueckkehr[0].Nr, ja))
		}
	}
	entscheiden(false)
	wieder.live("/api/schueler/live", func(v spiel.Ansicht) bool { return v.Phase == "beitreten" && v.Weg == "" })
	wieder.soll(200, "/api/schueler/beitreten", ein("Mia", zurueck))
	wieder.soll(200, "/api/schueler/zurueckziehen", ``)
	fremd.soll(200, "/api/schueler/beitreten", ein("Mia", zurueck)) // jetzt ist der Platz in der Schlange frei
	fremd.soll(200, "/api/schueler/zurueckziehen", ``)
	wieder.soll(200, "/api/schueler/beitreten", ein("Mia", zurueck))
	entscheiden(true)
	if v, _ := wieder.live("/api/schueler/live", jede); v.Name != "Mia" || len(v.Wahl) != 1 || v.Wahl[0] != 2 {
		t.Errorf("Die Antwort fehlt: %+v", v)
	}
	mia.soll(403, "/api/schueler/antwort", `{"frage":0,"wahl":[1]}`)
	if len(s.spiel.Teilnehmer) != 1 {
		t.Error("Niemand kommt doppelt dazu")
	}
}

func TestOhneNetzKeineAdresse(t *testing.T) {
	ip := ""
	lanAdresse = func() string { return ip }
	t.Cleanup(func() { lanAdresse = netz.LanAdresse })
	s, neu := aufbau(t)
	lehrer := neu()
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"beispiel-allgemeinwissen.txt"}`)
	qr := func(soll int) {
		t.Helper()
		if a, err := lehrer.c.Get(lehrer.url + "/api/qr.svg?code=1"); err != nil || a.StatusCode != soll {
			t.Errorf("QR-Code: %v %v", a, err)
		}
	}
	if v, _ := lehrer.live("/api/beamer/live", jede); v.Adresse != "" {
		t.Error(v.Adresse)
	}
	qr(409)
	ip, s.netz.bis = "192.168.1.20", time.Time{}
	if v, _ := lehrer.live("/api/beamer/live", jede); v.Adresse != "http://192.168.1.20:8500/schueler" {
		t.Error(v.Adresse)
	}
	qr(200)
}
