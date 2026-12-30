package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestZahlen(t *testing.T) {
	for text, soll := range map[string]string{
		"42": "42", " 3,50 ": "3,5", "3.14": "3,14", "1.234": "1234", "1.234.567,5": "1.234.567,5",
		"12 000": "12.000", "-7": "-7", "−0,5": "-0,5", "+3": "3", "1989": "1989",
	} {
		z, err := zahlLesen(text)
		if err != nil || zahlText(z) != soll {
			t.Errorf("%q: %q %v", text, zahlText(z), err)
		}
		if nochmal, _ := zahlLesen(zahlText(z)); nochmal != z {
			t.Errorf("%q geht nicht hin und zurück", text)
		}
	}
	for _, text := range []string{"", "abc", "1e9", "NaN", "0x10", "1,2,3", "5 km", strings.Repeat("9", 30)} {
		if _, err := zahlLesen(text); err == nil {
			t.Errorf("%q ist keine Zahl", text)
		}
	}
}

func TestQuizHinUndZurueck(t *testing.T) {
	zehn := 10.5
	q := &Quiz{Titel: "Alles: +", Fach: "Mathe", Klasse: "7, 8b", Notizen: []string{"# oben"}, Fragen: []Frage{
		{Typ: typAuswahl, Text: "# Frage: A?", Antworten: []string{"-9", "+ zwei", "Wahr"}, Richtig: []int{0, 2}, Notizen: []string{"# eins", "#zwei"}},
		{Typ: typWahrFalsch, Text: "B", Antworten: []string{"Wahr", "Falsch"}, Richtig: []int{1}, Bild: "ein bild.png"},
		{Typ: typSchaetzen, Text: "C", Zahl: -1234567.25, Toleranz: &zehn, Einheit: "°C"},
		{Typ: typSchaetzen, Text: "D", Zahl: 0.1},
		{Typ: typText, Text: "E", Loesungen: []string{"Lösung: x", "# y"}, Bild: "b.jpg"},
	}}
	zurueck, err := quizLesen(quizSchreiben(q))
	if err != nil || !reflect.DeepEqual(q, zurueck) {
		t.Fatalf("%v\n%+v\n%+v", err, q, zurueck)
	}
}

func TestNeueArtenFehler(t *testing.T) {
	for text, teil := range map[string]string{
		"Frage: A\nSchätzen: viel":              "Zeile 2: Bitte eine Zahl",
		"Frage: A\nSchätzen: 1\nToleranz: -1":   "nicht negativ",
		"Frage: A\nWahr\nEinheit: m":            "Schätzfrage",
		"Frage: A\nWahr\nFach: Bio":             "vor der ersten Frage",
		"Frage: A\n+ x\nLösung: y":              "schon Antworten",
		"Frage: A\nLösung: y\nBild: ../pin.jpg": "Ordner bilder",
	} {
		if _, err := quizLesen([]byte(text)); err == nil || !strings.Contains(err.Error(), teil) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestVereinfacht(t *testing.T) {
	for a, b := range map[string]string{"Der Eiffelturm": "eiffel-turm!", "Käse": "KAESE", "Ka\u0308se": "käse", "die": "Die", "New York": "newyork"} {
		if vereinfacht(a) != vereinfacht(b) {
			t.Errorf("%q und %q", a, b)
		}
	}
	for a, b := range map[string]string{"-5": "5", "3,5": "35", "Fuchs": "Luchs", "?": "!", "C++": "C"} {
		if vereinfacht(a) == vereinfacht(b) {
			t.Errorf("%q und %q sind verschieden", a, b)
		}
	}
	vereinfacht("'\u00a0'")
}

func (g *geraet) holen(pfad string) (int, []byte) {
	a, err := g.c.Get(g.url + pfad)
	if err != nil {
		g.t.Fatal(err)
	}
	defer a.Body.Close()
	roh, _ := io.ReadAll(a.Body)
	return a.StatusCode, roh
}

func (g *geraet) postLesen(pfad, inhalt string) (int, map[string]any) {
	a, err := g.c.Post(g.url+pfad, "application/json", strings.NewReader(inhalt))
	if err != nil {
		g.t.Fatal(err)
	}
	defer a.Body.Close()
	var m map[string]any
	json.NewDecoder(a.Body).Decode(&m)
	return a.StatusCode, m
}

const winzigesPng = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"

func TestEditor(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, kind := neu(), neu()
	for _, pfad := range []string{"speichern", "loeschen", "bild", "gelten"} {
		kind.soll(401, "/api/lehrkraft/"+pfad, `{}`)
	}
	if st, _ := kind.holen("/api/lehrkraft/quiz?datei=beispiel-allgemeinwissen.txt"); st != 401 {
		t.Error("Die Klasse darf keine Lösungen laden")
	}
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)

	lehrer.soll(422, "/api/lehrkraft/bild", "<svg onload=alert(1)>")
	lehrer.soll(400, "/api/lehrkraft/bild", strings.Repeat("x", maxBildGroesse+1))
	_, m := lehrer.postLesen("/api/lehrkraft/bild", winzigesPng)
	bild := fmt.Sprint(m["bild"])

	// Fehler nennen die Frage
	st, m := lehrer.postLesen("/api/lehrkraft/speichern", `{"titel":"T","fragen":[{"typ":"wahr-falsch","text":"A","richtig":[0]},{"typ":"auswahl","text":"B","antworten":["x","y","",""],"richtig":[2]}]}`)
	if st != 422 || m["frage"] != 1.0 {
		t.Error(st, m)
	}
	lehrer.soll(422, "/api/lehrkraft/speichern", `{"titel":" ","fragen":[]}`)
	lehrer.soll(422, "/api/lehrkraft/speichern", `{"titel":"T","fragen":[{"typ":"text","text":"A","loesungen":["x"],"bild":"../../pin.json"}]}`)

	fragen := `[{"typ":"auswahl","text":"Mehr\nzeilig?","antworten":["","ja"," ","nein"],"richtig":[3]},
		{"typ":"text","text":"Was ist das?","loesungen":["Fuchs",""],"bild":"` + bild + `"},
		{"typ":"schaetzen","text":"Wie viel?","zahl":"1.000","einheit":"m"},
		{"typ":"schaetzen","text":"Wie viel?","zahl":"10","toleranz":"2"}]`
	st, m = lehrer.postLesen("/api/lehrkraft/speichern", `{"titel":"Größe & Co.","fragen":`+fragen+`}`)
	if st != 200 || m["datei"] != "quiz-groesse-co.txt" {
		t.Fatal(st, m)
	}
	_, roh := lehrer.holen("/api/lehrkraft/quiz?datei=quiz-groesse-co.txt")
	var q quizEingabe
	json.Unmarshal(roh, &q)
	if f := q.Fragen[0]; f.Text != "Mehr zeilig?" || fmt.Sprint(f.Antworten, f.Richtig) != "[ja nein] [1]" || q.Fragen[2].Zahl != "1000" || q.Stand != m["stand"] {
		t.Errorf("%+v", q)
	}
	// Gleicher Titel überschreibt nichts, ein alter Stand auch nicht
	if _, m := lehrer.postLesen("/api/lehrkraft/speichern", `{"titel":"Größe & Co.","fragen":`+fragen+`}`); m["datei"] != "quiz-groesse-co-2.txt" {
		t.Error(m)
	}
	lehrer.soll(409, "/api/lehrkraft/speichern", `{"datei":"quiz-groesse-co.txt","stand":"alt","titel":"T","fragen":`+fragen+`}`)
	lehrer.soll(404, "/api/lehrkraft/speichern", `{"datei":"../pin.json","titel":"T","fragen":`+fragen+`}`)

	// Spielen
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"quiz-groesse-co.txt"}`)
	s.spiel.quiz.OhneTempo = true // hier geht es um die Grundpunkte
	kinder := []*geraet{kind, neu(), neu(), neu()}
	for i, k := range kinder {
		k.soll(200, "/api/schueler/beitreten", fmt.Sprintf(`{"code":"%s","name":"K%d"}`, s.spiel.Code, i))
	}
	bildAdresse := func(nr int) string { return fmt.Sprintf("/api/bild/%s-%d", s.spiel.bildmarke, nr) }
	for range 3 {
		if st, _ := kind.holen(bildAdresse(1)); st != 404 {
			t.Error("Das Bild ist zu früh zu sehen")
		}
		lehrer.weiter()
	}
	lehrer.weiter() // Frage 2
	v, text := kind.live("/api/schueler/live", jede)
	if v.Frage.Bild != bildAdresse(1) || strings.Contains(text, "Fuchs") || strings.Contains(text, bild) {
		t.Error(text)
	}
	if st, roh := kind.holen(v.Frage.Bild); st != 200 || string(roh) != winzigesPng {
		t.Error(st)
	}
	kinder[0].soll(200, "/api/schueler/antwort", `{"frage":1,"text":"ein FUCHS"}`)
	kinder[1].soll(200, "/api/schueler/antwort", `{"frage":1,"text":"Fuks"}`)
	kinder[2].soll(200, "/api/schueler/antwort", `{"frage":1,"text":"fuks"}`)
	kinder[3].soll(409, "/api/schueler/antwort", `{"frage":1,"text":" "}`)
	if _, text := lehrer.live("/api/beamer/live", jede); strings.Contains(text, "Fuks") {
		t.Error("Der Beamer zeigt getippte Antworten")
	}
	lehrer.weiter()
	a, _ := lehrer.live("/api/lehrkraft/live", jede)
	if a.Frage.Loesung != "Fuchs" || a.Frage.AllesRichtig != 1 || a.Teilnehmer[1].Eingabe != "Fuks" {
		t.Errorf("%+v %+v", a.Frage, a.Teilnehmer)
	}
	lehrer.soll(200, "/api/lehrkraft/gelten", `{"id":2,"stand":"`+a.Stand+`"}`)
	if a, _ = lehrer.live("/api/lehrkraft/live", jede); a.Frage.AllesRichtig != 3 || a.Frage.Loesung != "Fuchs" {
		t.Errorf("%+v", a.Frage)
	}
	if _, roh := lehrer.holen("/api/lehrkraft/quiz?datei=quiz-groesse-co.txt"); strings.Contains(string(roh), "Fuks") {
		t.Error("Gelten lassen ändert nur das laufende Spiel")
	}
	lehrer.weiter()
	lehrer.weiter() // Frage 3: die nächsten Schätzungen
	kind.soll(409, "/api/schueler/antwort", `{"frage":2,"text":"viel"}`)
	for i, w := range []string{"990", "1.010", "1100", "5000"} {
		kinder[i].soll(200, "/api/schueler/antwort", fmt.Sprintf(`{"frage":2,"text":"%s"}`, w))
	}
	lehrer.weiter()
	if a, _ = lehrer.live("/api/lehrkraft/live", jede); a.Frage.Loesung != "1000 m" || a.Frage.Hinweis != "Am nächsten dran: 990 m und 1010 m" {
		t.Errorf("%+v", a.Frage)
	}
	plus := func() (p []int) {
		for _, k := range kinder {
			v, _ := k.live("/api/schueler/live", jede)
			p = append(p, v.Plus)
		}
		return
	}
	if p := plus(); fmt.Sprint(p) != "[10 10 6 3]" {
		t.Error(p)
	}
	lehrer.weiter()
	lehrer.weiter() // Frage 4: Toleranz
	for i, w := range []string{"8", "12", "12,1"} {
		kinder[i].soll(200, "/api/schueler/antwort", fmt.Sprintf(`{"frage":3,"text":"%s"}`, w))
	}
	lehrer.weiter()
	if p := plus(); fmt.Sprint(p) != "[10 10 0 0]" {
		t.Error(p)
	}
	lehrer.soll(200, "/api/lehrkraft/beenden", `{}`)

	// Bilder verschwinden erst, wenn kein Quiz sie mehr nennt und sie alt genug sind
	pfad := filepath.Join(s.quizOrdner, bilderOrdner, bild)
	gestern := time.Now().Add(-48 * time.Hour)
	os.Chtimes(pfad, gestern, gestern)
	lehrer.soll(200, "/api/lehrkraft/loeschen", `{"datei":"quiz-groesse-co.txt"}`)
	if _, err := os.Stat(pfad); err != nil {
		t.Error("Das zweite Quiz braucht das Bild noch")
	}
	lehrer.soll(200, "/api/lehrkraft/loeschen", `{"datei":"quiz-groesse-co-2.txt"}`)
	if _, err := os.Stat(pfad); err == nil {
		t.Error("Das Bild ist übrig geblieben")
	}
	if _, err := os.Stat(filepath.Join(s.quizOrdner, bilderOrdner, "beispiel-flagge.png")); err != nil {
		t.Error("Von Hand abgelegte Bilder bleiben")
	}
}
