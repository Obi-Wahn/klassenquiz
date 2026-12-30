package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type fragenSeite struct {
	Offen       bool
	Code        string
	Fach        string
	Eingereicht []eingereichteFrage
	Pool        []poolFrage
	Fehler      string
}

func (g *geraet) fragen() (f fragenSeite) {
	g.t.Helper()
	st, roh := g.holen("/api/lehrkraft/fragen")
	if st != 200 || json.Unmarshal(roh, &f) != nil {
		g.t.Fatal(st, string(roh))
	}
	return
}

func alsText(v any) string { roh, _ := json.Marshal(v); return string(roh) }

func TestPoolFormat(t *testing.T) {
	q := &Quiz{Titel: "Fragenpool", Fragen: []Frage{
		{Typ: typText, Text: "E", Loesungen: []string{"x"}, Zuordnung: Zuordnung{"Bio", "7b, 8", "Zelle: Kern"}},
		{Typ: typWahrFalsch, Text: "B", Antworten: []string{"Wahr", "Falsch"}, Richtig: []int{1}},
	}}
	roh := quizSchreiben(q)
	if zurueck, err := fragenLesen(roh, true); err != nil || !reflect.DeepEqual(q, zurueck) {
		t.Errorf("%v\n%+v", err, zurueck)
	}
	if _, err := quizLesen(roh); err == nil {
		t.Error("Im Quiz stehen Fach und Klasse nur oben")
	}
}

func TestEinreichenUndPool(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, kind := neu(), neu()
	for _, pfad := range []string{"einreichen", "aufnehmen", "ablehnen", "pool-aendern", "pool-loeschen"} {
		kind.soll(401, "/api/lehrkraft/"+pfad, `{}`)
	}
	if st, _ := kind.holen("/api/lehrkraft/fragen"); st != 401 {
		t.Error("Die Klasse darf eingereichte Fragen nicht sehen")
	}
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)

	ein := func(code, name, frage string) string {
		return `{"code":"` + code + `","name":"` + name + `","frage":` + frage + `}`
	}
	const gut = `{"typ":"auswahl","text":"Was hat jede Zelle?","antworten":["Kern","Membran","",""],"richtig":[1]}`
	kind.soll(409, "/api/schueler/einreichen", ein("", "Mia", gut)) // geschlossen
	lehrer.soll(422, "/api/lehrkraft/einreichen", `{"offen":true,"thema":"`+strings.Repeat("x", 61)+`"}`)
	lehrer.soll(200, "/api/lehrkraft/einreichen", `{"offen":true,"fach":"Bio","klasse":"7b,8","thema":"Zelle"}`)
	code := lehrer.fragen().Code
	if v, text := kind.live("/api/schueler/live", jede); !v.Einreichen || strings.Contains(text, code) {
		t.Error(text)
	}
	if v, _ := kind.live("/api/beamer/live", jede); v.Phase != "einreichen" || v.Titel != "Bio · 7b, 8 · Zelle" || v.Code != code {
		t.Errorf("%+v", v)
	}

	kind.soll(403, "/api/schueler/einreichen", ein("x", "Mia", gut))
	for _, schlecht := range []string{
		`{"typ":"auswahl","text":"?","antworten":["a","b"],"richtig":[]}`,
		`{"typ":"auswahl","text":"?","antworten":["a","` + strings.Repeat("b", 201) + `"],"richtig":[0]}`,
		`{"typ":"text","text":"?","loesungen":["` + strings.Repeat("ü", 81) + `"]}`,
		`{"typ":"text","text":" ","loesungen":["a"]}`,
		`{"typ":"schaetzen","text":"?","zahl":"viel"}`,
	} {
		kind.soll(422, "/api/schueler/einreichen", ein(code, "Mia", schlecht))
	}
	kind.soll(422, "/api/schueler/einreichen", ein(code, strings.Repeat("M", 21), gut))
	kind.soll(400, "/api/schueler/einreichen", ein(code, "Mia", `{"text":"`+strings.Repeat("x", maxFrageGroesse)+`"}`))

	kind.soll(200, "/api/schueler/einreichen", ein(code, " Mia ", gut))
	kind.soll(200, "/api/schueler/einreichen", ein(code, "Mia", gut)) // doppelt
	// Bild, Notizen und Fach vom Schülergerät zählen nicht
	kind.soll(200, "/api/schueler/einreichen", ein(code, "", `{"typ":"wahr-falsch","text":"Blöd\nzwei","richtig":[0],"bild":"../pin.json","notizen":["x"],"fach":"Unfug"}`))
	kind.soll(200, "/api/schueler/einreichen", ein(code, "", `{"typ":"schaetzen","text":"Wie viele?","zahl":"3,5"}`))
	f := lehrer.fragen()
	if len(f.Eingereicht) != 3 || f.Eingereicht[0].Name != "Mia" || f.Eingereicht[0].Frage.Thema != "Zelle" {
		t.Fatalf("%+v", f)
	}
	if e := f.Eingereicht[1].Frage; e.Text != "Blöd zwei" || e.Bild != "" || e.Notizen != nil || e.Fach != "Bio" {
		t.Errorf("%+v", e)
	}
	if v, _ := lehrer.live("/api/lehrkraft/live", jede); v.Eingereicht != 3 {
		t.Errorf("%+v", v)
	}
	// Ungeprüfte Fragen überstehen einen Neustart
	if n := neuerServer(s.quizOrdner, s.pin, 1, ""); len(n.einreichung.Fragen) != 3 || !n.einreichung.Offen || n.einreichung.Code != code {
		t.Errorf("%+v", n.einreichung)
	}

	// Annehmen mit Bild und Korrektur, ablehnen
	_, m := lehrer.postLesen("/api/lehrkraft/bild", winzigesPng)
	bild := fmt.Sprint(m["bild"])
	e := f.Eingereicht[0]
	e.Frage.Text, e.Frage.Bild = "Was umgibt jede Zelle?", bild
	leer := e
	leer.Frage.Text = ""
	lehrer.soll(422, "/api/lehrkraft/aufnehmen", alsText(leer))
	lehrer.soll(200, "/api/lehrkraft/aufnehmen", alsText(e))
	lehrer.soll(404, "/api/lehrkraft/aufnehmen", alsText(e))
	lehrer.soll(200, "/api/lehrkraft/ablehnen", `{"id":"`+f.Eingereicht[1].ID+`"}`)
	lehrer.soll(200, "/api/lehrkraft/aufnehmen", alsText(f.Eingereicht[2]))
	if f = lehrer.fragen(); len(f.Eingereicht) != 0 || len(f.Pool) != 2 || f.Pool[0].Frage.Text != "Was umgibt jede Zelle?" || f.Pool[0].Frage.Klasse != "7b, 8" {
		t.Fatalf("%+v", f)
	}
	ordner := filepath.Dir(s.quizOrdner)
	for _, datei := range []string{poolDatei, eingereichtDatei} {
		if roh, err := os.ReadFile(filepath.Join(ordner, datei)); err != nil || strings.Contains(string(roh), "Mia") || strings.Contains(string(roh), "Blöd") {
			t.Errorf("%s: %v\n%s", datei, err, roh)
		}
	}
	lehrer.soll(200, "/api/lehrkraft/einreichen", `{"offen":false}`)
	kind.soll(409, "/api/schueler/einreichen", ein(code, "Mia", gut))

	// Ändern, daraus ein Quiz machen, löschen
	p := f.Pool[0]
	p.Frage.Text = "Was umgibt eine Zelle?"
	lehrer.soll(200, "/api/lehrkraft/pool-aendern", alsText(p))
	lehrer.soll(404, "/api/lehrkraft/pool-aendern", alsText(p)) // alter Stand
	p = lehrer.fragen().Pool[0]
	if st, m := lehrer.postLesen("/api/lehrkraft/speichern", `{"titel":"Zelle","fragen":[`+alsText(p.Frage)+`]}`); st != 200 {
		t.Error(st, m)
	}
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"quiz-zelle.txt"}`)
	lehrer.soll(200, "/api/lehrkraft/beenden", `{}`)

	pfad := filepath.Join(s.quizOrdner, bilderOrdner, bild)
	gestern := time.Now().Add(-48 * time.Hour)
	os.Chtimes(pfad, gestern, gestern)
	lehrer.soll(200, "/api/lehrkraft/loeschen", `{"datei":"quiz-zelle.txt"}`)
	if _, err := os.Stat(pfad); err != nil {
		t.Error("Der Fragenpool braucht das Bild noch")
	}
	for _, p := range lehrer.fragen().Pool {
		lehrer.soll(200, "/api/lehrkraft/pool-loeschen", `{"id":"`+p.ID+`"}`)
	}
	if _, err := os.Stat(pfad); err == nil || len(lehrer.fragen().Pool) != 0 {
		t.Error("Bild oder Frage ist übrig geblieben")
	}
}

func TestBeschaedigteDateienBleiben(t *testing.T) {
	s, _ := aufbau(t)
	pfad := s.daneben(eingereichtDatei)
	os.WriteFile(pfad, []byte("{kaputt"), 0o644)
	n := neuerServer(s.quizOrdner, s.pin, 1, "")
	if n.einreichFehler == nil || n.einreichungSetzen(einreichung{}) == nil {
		t.Error("Die Datei darf nicht überschrieben werden")
	}
	os.WriteFile(s.daneben(poolDatei), []byte("Unsinn"), 0o644)
	if _, err := s.poolLesen(); err == nil {
		t.Error("Fehler im Pool bleibt unbemerkt")
	}
}
