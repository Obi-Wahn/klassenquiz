package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"klassenquiz/beispiele"
	"klassenquiz/internal/pin"
	"klassenquiz/internal/spiel"
)

type geraet struct {
	t   *testing.T
	c   *http.Client
	url string
}

func aufbau(t *testing.T) (*Server, func() *geraet) {
	ordner := t.TempDir()
	quizze := filepath.Join(ordner, "quizze")
	if err := beispiele.Anlegen(quizze); err != nil {
		t.Fatal(err)
	}
	speicher := &pin.Speicher{Pfad: filepath.Join(ordner, "pin.json")}
	if err := speicher.Setzen("4711"); err != nil {
		t.Fatal(err)
	}
	s := Neu(quizze, speicher, 8500, "")
	web := httptest.NewServer(s.Routen())
	t.Cleanup(func() { web.CloseClientConnections(); web.Close() })
	return s, func() *geraet {
		dose, _ := cookiejar.New(nil)
		return &geraet{t, &http.Client{Jar: dose, Transport: &http.Transport{}}, web.URL}
	}
}

func (g *geraet) post(pfad, inhalt string) int {
	g.t.Helper()
	a, err := g.c.Post(g.url+pfad, "application/json", strings.NewReader(inhalt))
	if err != nil {
		g.t.Error(err)
		return 0
	}
	a.Body.Close()
	return a.StatusCode
}

func (g *geraet) soll(status int, pfad, inhalt string) {
	g.t.Helper()
	if ist := g.post(pfad, inhalt); ist != status {
		g.t.Errorf("%s %s: %d statt %d", pfad, inhalt, ist, status)
	}
}

// live liest Ansichten, bis passt zutrifft, und gibt auch den Rohtext zurück.
func (g *geraet) live(pfad string, passt func(spiel.Ansicht) bool) (spiel.Ansicht, string) {
	g.t.Helper()
	a, err := g.c.Get(g.url + pfad)
	if err != nil {
		g.t.Error(err)
		return spiel.Ansicht{}, ""
	}
	defer a.Body.Close()
	frist := time.AfterFunc(5*time.Second, func() { a.Body.Close() })
	defer frist.Stop()
	zeilen := bufio.NewScanner(a.Body)
	for zeilen.Scan() {
		if roh, ok := strings.CutPrefix(zeilen.Text(), "data: {"); ok {
			var v spiel.Ansicht
			json.Unmarshal([]byte("{"+roh), &v)
			if passt(v) {
				return v, roh
			}
		}
	}
	g.t.Errorf("%s: erwartete Ansicht kam nicht", pfad)
	return spiel.Ansicht{}, ""
}

func jede(spiel.Ansicht) bool { return true }

func (g *geraet) weiter() {
	a, _ := g.live("/api/lehrkraft/live", jede)
	g.soll(200, "/api/lehrkraft/weiter", `{"stand":"`+a.Stand+`"}`)
	g.soll(200, "/api/lehrkraft/weiter", `{"stand":"`+a.Stand+`"}`) // Doppelklick zählt nicht
}

func TestGanzeRunde(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, anna, ben := neu(), neu(), neu()
	const start = `{"datei":"beispiel-allgemeinwissen.txt"}`

	anna.soll(409, "/api/schueler/beitreten", `{"code":"1","name":"Anna"}`)
	lehrer.soll(401, "/api/lehrkraft/start", start)
	lehrer.soll(401, "/api/lehrkraft/anmelden", `{"pin":"0000"}`)
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	lehrer.soll(404, "/api/lehrkraft/start", `{"datei":"../pin.json"}`)
	lehrer.soll(200, "/api/lehrkraft/start", start)
	code := s.spiel.Code

	anna.soll(403, "/api/schueler/beitreten", `{"code":"x","name":"Anna"}`)
	anna.soll(200, "/api/schueler/beitreten", `{"code":"`+code+`","name":" Anna "}`)
	ben.soll(409, "/api/schueler/beitreten", `{"code":"`+code+`","name":"anna"}`)
	ben.soll(409, "/api/schueler/beitreten", `{"code":"`+code+`","name":"  "}`)
	ben.soll(200, "/api/schueler/beitreten", `{"code":"`+code+`","name":"Ben"}`)
	anna.soll(409, "/api/schueler/antwort", `{"frage":0,"wahl":[2]}`)

	lehrer.weiter()
	for pfad, g := range map[string]*geraet{"/api/schueler/live": anna, "/api/beamer/live": ben, "/api/lehrkraft/live": lehrer} {
		if v, roh := g.live(pfad, jede); v.Phase != spiel.PhaseFrage || strings.Contains(roh, `"richtig"`) || strings.Contains(roh, `"verteilung"`) {
			t.Errorf("%s verrät die Lösung oder steht falsch: %s", pfad, roh)
		}
	}
	if v, _ := lehrer.live("/api/lehrkraft/live", jede); v.Vorab != "C Canberra" {
		t.Errorf("Die Lehrkraft sieht die Lösung vorab: %q", v.Vorab)
	}
	for pfad, g := range map[string]*geraet{"/api/schueler/live": anna, "/api/beamer/live": ben} {
		if _, roh := g.live(pfad, jede); strings.Contains(roh, `"vorab"`) {
			t.Errorf("%s verrät die Lösung: %s", pfad, roh)
		}
	}
	anna.soll(200, "/api/schueler/antwort", `{"frage":0,"wahl":[1]}`)
	anna.soll(200, "/api/schueler/antwort", `{"frage":0,"wahl":[2]}`) // umentschieden
	ben.soll(200, "/api/schueler/antwort", `{"frage":0,"wahl":[0]}`)
	ben.soll(409, "/api/schueler/antwort", `{"frage":0,"wahl":[0,2]}`)
	ben.soll(409, "/api/schueler/antwort", `{"frage":0,"wahl":[9]}`)
	ben.soll(409, "/api/schueler/antwort", `{"frage":1,"wahl":[0]}`)

	lehrer.weiter()
	ben.soll(409, "/api/schueler/antwort", `{"frage":0,"wahl":[2]}`)
	b, _ := ben.live("/api/beamer/live", jede)
	if fmt.Sprint(b.Frage.Verteilung, b.Frage.AllesRichtig, b.Geantwortet) != "[1 0 1 0] 1 2" {
		t.Errorf("%+v", b.Frage)
	}
	if v, _ := anna.live("/api/schueler/live", jede); !*v.WarRichtig || v.Plus != spiel.PunkteRichtig+spiel.PunkteTempo || v.PlusTempo != spiel.PunkteTempo {
		t.Error("Anna lag richtig")
	}

	lehrer.weiter()
	if v, _ := ben.live("/api/beamer/live", jede); v.Phase != spiel.PhaseZwischenstand || len(v.Rangliste) != 2 || v.Rangliste[0].Name != "Anna" {
		t.Errorf("%+v", v)
	}
	if v, _ := ben.live("/api/schueler/live", jede); v.Ich == nil || v.Ich.Platz != 2 {
		t.Errorf("%+v", v.Ich)
	}
	for range 4 { // Frage 2 bis zum Zwischenstand, dann Frage 3 mit mehreren richtigen
		lehrer.weiter()
	}
	anna.soll(200, "/api/schueler/antwort", `{"frage":2,"wahl":[2,0]}`)
	ben.soll(200, "/api/schueler/antwort", `{"frage":2,"wahl":[0]}`)
	for range 7 { // bis zur Auflösung von Frage 5
		lehrer.weiter()
	}
	if v, _ := lehrer.live("/api/lehrkraft/live", jede); v.Phase != spiel.PhaseAufloesung || v.NaechsterPlatz != 1 {
		t.Errorf("%+v", v)
	}
	lehrer.weiter()
	if v, _ := anna.live("/api/schueler/live", jede); v.Phase != spiel.PhaseSiegerehrung || v.Ich != nil {
		t.Errorf("%+v", v)
	}
	lehrer.weiter()
	e, _ := lehrer.live("/api/lehrkraft/live", jede)
	if e.Phase != spiel.PhaseEnde || e.Rangliste[0].Richtig != 2 || e.Rangliste[0].Punkte != 2*(spiel.PunkteRichtig+spiel.PunkteTempo) || e.Rangliste[1].Punkte != 0 {
		t.Errorf("%+v", e)
	}
	lehrer.soll(200, "/api/lehrkraft/beenden", `{}`)
	if v, _ := anna.live("/api/schueler/live", jede); v.Phase != "beitreten" {
		t.Error("Nach dem Ende ist niemand mehr im Quiz")
	}
}

func TestEntfernenUndPinWechsel(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, anna := neu(), neu()
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"beispiel-allgemeinwissen.txt"}`)
	anna.soll(200, "/api/schueler/beitreten", `{"code":"`+s.spiel.Code+`","name":"Anna"}`)
	lehrer.soll(200, "/api/lehrkraft/entfernen", `{"id":1}`)
	anna.soll(403, "/api/schueler/antwort", `{"frage":0,"wahl":[0]}`)
	s.pin.Setzen("9999")
	lehrer.soll(401, "/api/lehrkraft/beenden", `{}`)
}

func TestPinSperreUndStartschluessel(t *testing.T) {
	s, neu := aufbau(t)
	g := neu()
	for range maxFehlversuche {
		g.soll(401, "/api/lehrkraft/anmelden", `{"pin":"0000"}`)
	}
	g.soll(429, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	schluessel := `{"schluessel":"` + s.Startschluessel + `"}`
	g.soll(200, "/api/lehrkraft/anmelden", schluessel)
	neu().soll(401, "/api/lehrkraft/anmelden", schluessel)
}

func TestFremdeWebsite(t *testing.T) {
	_, neu := aufbau(t)
	g := neu()
	r, _ := http.NewRequest("POST", g.url+"/api/lehrkraft/anmelden", strings.NewReader(`{"pin":"4711"}`))
	r.Header.Set("Origin", "http://boese.example")
	a, err := g.c.Do(r)
	if err != nil || a.StatusCode != 403 {
		t.Fatal(a, err)
	}
	a.Body.Close()
}

// Eine große Klasse antwortet gleichzeitig, alle hängen an der Live-Verbindung.
func TestGrosseKlasse(t *testing.T) {
	s, neu := aufbau(t)
	lehrer := neu()
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"beispiel-allgemeinwissen.txt"}`)
	code := s.spiel.Code
	const n = 60
	var drin, fertig sync.WaitGroup
	for i := range n {
		g := neu()
		drin.Add(1)
		fertig.Go(func() {
			g.soll(200, "/api/schueler/beitreten", fmt.Sprintf(`{"code":"%s","name":"Kind %d"}`, code, i))
			drin.Done()
			g.live("/api/schueler/live", func(a spiel.Ansicht) bool { return a.Phase == spiel.PhaseFrage })
			g.soll(200, "/api/schueler/antwort", fmt.Sprintf(`{"frage":0,"wahl":[%d]}`, i%4))
		})
	}
	drin.Wait()
	lehrer.weiter()
	a, _ := lehrer.live("/api/lehrkraft/live", func(a spiel.Ansicht) bool { return a.Geantwortet == n })
	fertig.Wait()
	if a.Anzahl != n {
		t.Errorf("%d", a.Anzahl)
	}
}
