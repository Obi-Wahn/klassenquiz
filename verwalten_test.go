package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func packen(t *testing.T, dateien map[string]string) string {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, inhalt := range dateien {
		d, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		d.Write([]byte(inhalt))
	}
	z.Close()
	return b.String()
}

func TestKlassen(t *testing.T) {
	if k := klasseSaeubern(" 7a ,, 7A, 8  b,"); k != "7a, 8 b" {
		t.Error(k)
	}
}

func TestKopierenUndWeitergeben(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, kind := neu(), neu()
	for _, pfad := range []string{"kopieren", "uebernehmen"} {
		kind.soll(401, "/api/lehrkraft/"+pfad, `{}`)
	}
	for _, pfad := range []string{"weitergeben?datei=beispiel-schaetzen-und-bilder.txt", "faecher"} {
		if st, _ := kind.holen("/api/lehrkraft/" + pfad); st != 401 {
			t.Error("offen für die Klasse:", pfad)
		}
	}
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)

	_, m := lehrer.postLesen("/api/lehrkraft/speichern", `{"titel":"Brüche","fach":" Mathe ","klasse":"7,8 ,7","fragen":[{"typ":"wahr-falsch","text":"A","richtig":[0]}]}`)
	datei := m["datei"].(string)
	lehrer.soll(200, "/api/lehrkraft/kopieren", `{"datei":"`+datei+`"}`)
	lehrer.soll(200, "/api/lehrkraft/kopieren", `{"datei":"`+datei+`"}`)
	lehrer.soll(404, "/api/lehrkraft/kopieren", `{"datei":"../pin.json"}`)
	for name, titel := range map[string]string{"quiz-brueche-kopie.txt": "Brüche (Kopie)", "quiz-brueche-kopie-2.txt": "Brüche (Kopie 2)"} {
		if e := s.quizEintrag(name); e == nil || e.Titel != titel || e.Fach != "Mathe" || e.Klasse != "7, 8" {
			t.Errorf("%s: %+v", name, e)
		}
	}
	_, roh := lehrer.holen("/api/lehrkraft/faecher")
	if strings.TrimSpace(string(roh)) != `{"faecher":["Mathe"],"klassen":["7, 8"]}` {
		t.Error(string(roh))
	}

	// Weitergeben und auf einem anderen Rechner übernehmen
	if st, _ := lehrer.holen("/api/lehrkraft/weitergeben?datei=../pin.json"); st != 404 {
		t.Error(st)
	}
	st, paket := lehrer.holen("/api/lehrkraft/weitergeben?datei=beispiel-schaetzen-und-bilder.txt")
	if st != 200 {
		t.Fatal(st)
	}
	s2, neu2 := aufbau(t)
	os.RemoveAll(filepath.Join(s2.quizOrdner, bilderOrdner))
	kollege := neu2()
	kollege.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	st, m = kollege.postLesen("/api/lehrkraft/uebernehmen", string(paket))
	if st != 200 || m["titel"] != "Beispiel: Schätzen und Bilder" {
		t.Fatal(st, m)
	}
	e := s2.quizEintrag(m["datei"].(string))
	if e == nil || e.Fehler != "" || e.Fragen != 4 || !hochgeladen.MatchString(e.quiz.Fragen[2].Bild) {
		t.Fatalf("%+v", e)
	}
	kollege.soll(200, "/api/lehrkraft/start", `{"datei":"`+e.Datei+`"}`)
}

func TestUebernehmenLehntAb(t *testing.T) {
	s, neu := aufbau(t)
	lehrer := neu()
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	vorher, _ := quizListe(s.quizOrdner)
	mitBild := "Titel: X\nFrage: A\nBild: a.png\nWahr"
	for name, inhalt := range map[string]string{
		"kein Text":     "\x00\x01",
		"kaputt":        "PK\x03\x04kaputt",
		"kein Quiz":     packen(t, map[string]string{"a.txt": "Frage: A\nWahr"}),
		"Fehler":        "Frage: A",
		"Bild fehlt":    packen(t, map[string]string{"quiz.txt": mitBild}),
		"kein Bild":     packen(t, map[string]string{"quiz.txt": mitBild, "bilder/a.png": "<svg onload=alert(1)>"}),
		"Ausbruch":      packen(t, map[string]string{"quiz.txt": mitBild, "bilder/../a.png": winzigesPng}),
		"Bild zu groß":  packen(t, map[string]string{"quiz.txt": mitBild, "bilder/a.png": winzigesPng + strings.Repeat("0", maxBildGroesse)}),
		"Text zu lang":  "Frage: A\nWahr\n" + strings.Repeat("# x\n", maxQuizGroesse/4),
		"Bild in .txt":  mitBild,
		"fremder Pfad ": strings.Replace(mitBild, "a.png", "../pin.json", 1),
	} {
		st, m := lehrer.postLesen("/api/lehrkraft/uebernehmen", inhalt)
		if text, _ := json.Marshal(m["fehler"]); st != 422 || len(text) < 10 {
			t.Errorf("%s: %d %v", name, st, m)
		}
	}
	if nachher, _ := quizListe(s.quizOrdner); len(nachher) != len(vorher) {
		t.Error("Eine abgelehnte Datei hat ein Quiz hinterlassen")
	}
	// Eine Textdatei ohne Bilder geht, auch zweimal
	for _, datei := range []string{"quiz-bio.txt", "quiz-bio-2.txt"} {
		if _, m := lehrer.postLesen("/api/lehrkraft/uebernehmen", "Titel: Bio\nFach: Biologie\nFrage: A\nWahr"); m["datei"] != datei {
			t.Error(m)
		}
	}
}
