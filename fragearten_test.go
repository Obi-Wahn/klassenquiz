package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestOrdnenTonAufdeckenHinUndZurueck(t *testing.T) {
	q := &Quiz{Titel: "Neu", Fragen: []Frage{
		{Typ: typReihenfolge, Text: "A", Antworten: []string{"1. Advent", "Titel: x", "= y"}, Ton: "lied.mp3", TonGeraete: true},
		{Typ: typZuordnen, Text: "B", Links: []string{"2+3", "a=b", "12:00"}, Antworten: []string{"5", "c = d", "Mittag"}},
		{Typ: typText, Text: "C", Loesungen: []string{"Turm"}, Bild: "t.png", Aufdecken: 7},
		{Typ: typAuswahl, Text: "D", Antworten: []string{"x", "y"}, Richtig: []int{1}, Bild: "t.png", Aufdecken: aufdeckVonHand},
	}}
	zurueck, err := quizLesen(quizSchreiben(q))
	if err != nil || !reflect.DeepEqual(q, zurueck) {
		t.Fatalf("%v\n%+v\n%+v", err, q, zurueck)
	}
	for i, f := range q.Fragen {
		e := eingabeAus(f)
		if g, err := e.frage(); err != nil || !reflect.DeepEqual(*g, f) {
			t.Errorf("Editor, Frage %d: %v\n%+v\n%+v", i, err, g, f)
		}
	}
}

func TestOrdnenTonAufdeckenFehler(t *testing.T) {
	for text, teil := range map[string]string{
		"1. x":                                  "mindestens zwei Schritte",
		"1. x\n3. y":                            "Nummer 2 erwartet",
		"1. x\n2.":                              "fehlt der Text",
		"1. x\nPaar: a = b":                     "schon Antworten",
		"Paar: a":                               "Ein Paar sieht so aus",
		"Paar: a = b\nPaar: a = c":              "links doppelt",
		"Wahr\nTon: ../pin.json":                "Ordner toene",
		"Wahr\nTon auf Geräten: ja":             "zusammen mit",
		"+ a\n- b\nAufdecken: 5":                "fehlt das Bild",
		"Wahr\nBild: a.png\nAufdecken: 5":       "Aufdecken geht nur",
		"Lösung: a\nBild: a.webp\nAufdecken: 5": "JPG oder PNG",
		"Lösung: a\nBild: a.png\nAufdecken: 0":  "1 bis 120",
		strings.Repeat("Paar: a = b\n", 7):      "Mehr als 6 Paare",
	} {
		if _, err := quizLesen([]byte("Frage: A\n" + text)); err == nil || !strings.Contains(err.Error(), teil) {
			t.Errorf("%q: %v", text, err)
		}
	}
	halb := frageEingabe{Typ: typZuordnen, Text: "A", Links: []string{"a", "", "c"}, Antworten: []string{"b", "", ""}}
	if _, err := halb.frage(); err == nil || !strings.Contains(err.Error(), "eine Seite leer") {
		t.Error(err)
	}
}

func TestOrdnenWerten(t *testing.T) {
	for _, f := range []Frage{
		{Typ: typReihenfolge, Text: "A", Antworten: []string{"a", "b", "c", "d"}},
		{Typ: typZuordnen, Text: "A", Links: []string{"1", "2", "3", "4"}, Antworten: []string{"a", "b", "c", "b"}},
	} {
		s := neuesSpiel(&Quiz{OhneTempo: true, Fragen: []Frage{f}})
		kind, _ := s.beitreten("Kind")
		s.weiter()
		gezeigt := s.frageAnsicht(false).Antworten
		if slices.Equal(gezeigt, f.Antworten) {
			t.Error("Die Klasse sieht gleich die Lösung")
		}
		roh, _ := json.Marshal(s.schuelerAnsicht(kind))
		if strings.Contains(string(roh), "folge\":[") {
			t.Error("Die Lösung ist zu früh dabei:", string(roh))
		}
		// tipp ist, was das Kind an die Stellen legt
		tippen := func(tipp ...string) int {
			var wahl []int
			for _, text := range tipp {
				for i, g := range gezeigt {
					if g == text && !slices.Contains(wahl, i) {
						wahl = append(wahl, i)
						break
					}
				}
			}
			s.phase = phaseFrage
			if err := s.antworten(kind, 0, wahl, ""); err != nil {
				t.Fatal(err)
			}
			s.phase = phaseAufloesung
			return s.punkte(kind, 0)
		}
		if p := tippen(f.Antworten...); p != 10 || !s.hatRichtig(kind, 0) {
			t.Error(f.Typ, "alles richtig:", p)
		}
		falsch := slices.Clone(f.Antworten)
		falsch[0], falsch[2] = falsch[2], falsch[0]
		if p := tippen(falsch...); p != 5 || s.hatRichtig(kind, 0) {
			t.Error(f.Typ, "zwei von vier:", p)
		}
		if v := s.frageAnsicht(true); fmt.Sprint(v.Verteilung) != "[0 1 0 1]" || !slices.Equal(v.Folge, f.Antworten) {
			t.Errorf("%+v", v)
		}
		// Die Zeit war um, bevor das Kind fertig war
		s.phase = phaseFrage
		erste := slices.Index(gezeigt, "a")
		if err := s.antworten(kind, 0, []int{erste, -1, -1, -1}, ""); err != nil || s.punkte(kind, 0) != 3 || s.hatRichtig(kind, 0) {
			t.Error("angefangen:", err, s.punkte(kind, 0))
		}
		s.phase = phaseAufloesung
		if w := s.auswertung()[0]; w.Richtig != 0 || !strings.Contains(w.Loesung, "c") {
			t.Errorf("%+v", w)
		}
		s.phase = phaseFrage
		for _, wahl := range [][]int{nil, {0, 1, 2}, {0, 1, 2, 2}, {0, 1, 2, 4}, {-2, 0, 1, 2}, {-1, -1, -1, -1}, {0, 1, 2, 3, 3}} {
			if s.antworten(kind, 0, wahl, "") == nil {
				t.Error("nicht erlaubt:", wahl)
			}
		}
	}
}

func TestTonUndAufdecken(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, kind := neu(), neu()
	bunt := image.NewRGBA(image.Rect(0, 0, 80, 80))
	for i := range 80 * 80 {
		bunt.Set(i%80, i/80, color.RGBA{255, 0, 0, 255})
	}
	var b bytes.Buffer
	png.Encode(&b, bunt)
	os.WriteFile(filepath.Join(s.quizOrdner, bilderOrdner, "rot.png"), b.Bytes(), 0o644)
	kind.soll(401, "/api/lehrkraft/ton", "x")
	kind.soll(401, "/api/lehrkraft/aufdecken", "{}")
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	lehrer.soll(422, "/api/lehrkraft/ton", "das ist kein Ton, sondern Text")
	const wav = "RIFF\x00\x00\x00\x00WAVEfmt 0123456789"
	_, m := lehrer.postLesen("/api/lehrkraft/ton", wav)
	ton := fmt.Sprint(m["ton"])
	lehrer.soll(422, "/api/lehrkraft/speichern", `{"titel":"T","fragen":[{"typ":"wahr-falsch","text":"A","richtig":[0],"ton":"fehlt.mp3"}]}`)
	st, m := lehrer.postLesen("/api/lehrkraft/speichern", `{"titel":"T","fragen":[
		{"typ":"text","text":"A","loesungen":["x"],"bild":"rot.png","aufdecken":"1","ton":"`+ton+`"},
		{"typ":"wahr-falsch","text":"B","richtig":[0],"ton":"`+ton+`","tonGeraete":true}]}`)
	if st != 200 {
		t.Fatal(m)
	}
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"quiz-t.txt"}`)
	kind.soll(200, "/api/schueler/beitreten", `{"code":"`+s.spiel.Code+`","name":"K"}`)
	if st, _ := kind.holen("/api/ton/" + s.spiel.bildname()); st != 404 {
		t.Error("Der Ton ist zu früh zu hören")
	}
	lehrer.weiter()

	// rot zählt, wie viele der 16 Teile zu sehen sind
	rot := func(v ansicht) (n int) {
		_, roh := kind.holen(v.Frage.Bild)
		bild, _, err := image.Decode(bytes.NewReader(roh))
		if err != nil {
			t.Fatal(err)
		}
		for i := range aufdeckTeile {
			if r, g, _, _ := bild.At(i%4*20+10, i/4*20+10).RGBA(); r > 0xc000 && g < 0x4000 {
				n++
			}
		}
		return
	}
	v, text := kind.live("/api/schueler/live", jede)
	if v.Frage.Ton != "" || !v.Frage.TonVorne || strings.Contains(text, "rot.png") {
		t.Error(text)
	}
	lehrer.soll(200, "/api/lehrkraft/aufdecken", `{"stand":"`+s.spiel.stand()+`","angehalten":true}`)
	v, _ = kind.live("/api/schueler/live", jede)
	erst := v.Frage.Aufgedeckt
	if erst > 2 || rot(v) != erst {
		t.Error(erst, rot(v))
	}
	lehrer.soll(200, "/api/lehrkraft/aufdecken", `{"stand":"`+s.spiel.stand()+`"}`)
	time.Sleep(1200 * time.Millisecond)
	if v, _ = kind.live("/api/schueler/live", jede); v.Frage.Aufgedeckt != erst+1 || rot(v) != erst+1 {
		t.Error("angehalten, dann ein Teil von Hand:", v.Frage.Aufgedeckt)
	}
	lehrer.soll(200, "/api/lehrkraft/aufdecken", `{"stand":"`+s.spiel.stand()+`","angehalten":false}`)
	if v, _ = kind.live("/api/schueler/live", func(a ansicht) bool { return a.Frage.Aufgedeckt == erst+3 }); rot(v) != erst+3 {
		t.Error("läuft nicht von selbst weiter")
	}
	lehrer.weiter()
	if v, _ = kind.live("/api/schueler/live", jede); v.Frage.Teile != 0 || rot(v) != aufdeckTeile {
		t.Error("Die Auflösung zeigt nicht das ganze Bild")
	}
	lehrer.weiter()
	lehrer.weiter()
	v, _ = kind.live("/api/schueler/live", jede)
	anfrage, _ := http.NewRequest("GET", kind.url+v.Frage.Ton, nil)
	anfrage.Header.Set("Range", "bytes=0-1") // so fragt Safari
	a, err := kind.c.Do(anfrage)
	if err != nil || a.StatusCode != 206 || a.Header.Get("Content-Type") != "audio/wav" {
		t.Error(a, err)
	}
	a.Body.Close()
	lehrer.soll(200, "/api/lehrkraft/beenden", `{}`)

	pfad := filepath.Join(s.quizOrdner, tonOrdner, ton)
	alt := time.Now().Add(-48 * time.Hour)
	os.Chtimes(pfad, alt, alt)
	lehrer.soll(200, "/api/lehrkraft/loeschen", `{"datei":"quiz-t.txt"}`)
	if _, err := os.Stat(pfad); err == nil {
		t.Error("Der Ton ist übrig geblieben")
	}
}

func TestNeueArtenWeitergebenUndUeben(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, kind := neu(), neu()
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	const datei = "beispiel-ordnen-hoeren-aufdecken.txt"
	st, paket := lehrer.holen("/api/lehrkraft/weitergeben?datei=" + datei)
	text, dateien, err := auspacken(paket)
	if st != 200 || err != nil || len(dateien["toene/beispiel-lied.mp3"]) == 0 || len(dateien["bilder/beispiel-aufdecken.png"]) == 0 {
		t.Fatal(st, err, string(text))
	}
	st, m := lehrer.postLesen("/api/lehrkraft/uebernehmen", string(paket))
	if st != 200 {
		t.Fatal(m)
	}
	q := s.quizEintrag(fmt.Sprint(m["datei"])).quiz
	if !hochgeladen.MatchString(q.Fragen[2].Ton) || dateienFehlen(s.quizOrdner, &q.Fragen[2]) != nil {
		t.Error(q.Fragen[2])
	}

	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"`+datei+`"}`)
	kind.soll(200, "/api/schueler/beitreten", `{"code":"`+s.spiel.Code+`","name":"K"}`)
	for s.spiel.phase != phaseEnde {
		lehrer.weiter()
	}
	kind.soll(200, "/api/schueler/ueben", `{"was":"alles"}`)
	for pos := range 4 {
		v, _ := kind.live("/api/schueler/live", func(a ansicht) bool { return a.Phase == phaseFrage && a.Frage.Nr == pos })
		switch pos {
		case 2:
			if st, _ := kind.holen(v.Frage.Ton); v.Frage.Ton == "" || st != 200 {
				t.Error("Beim Üben fehlt der Ton")
			}
		case 3:
			if v.Frage.Teile != 0 {
				t.Error("Beim Üben soll das ganze Bild zu sehen sein")
			}
			if st, _ := kind.holen(v.Frage.Bild); st != 200 {
				t.Error("Beim Üben fehlt das Bild")
			}
		}
		wahl := []string{"[0,1,2,3,4]", "[0,1,2,3]", "[0]", "[]"}[pos]
		kind.soll(200, "/api/schueler/antwort", fmt.Sprintf(`{"frage":%d,"wahl":%s,"text":"Leuchtturm"}`, pos, wahl))
		kind.soll(200, "/api/schueler/ueben", fmt.Sprintf(`{"was":"weiter","pos":%d}`, pos))
	}

	e, err := frageEingabe{Typ: typZuordnen, Text: "A", Links: []string{"a", "b"}, Antworten: []string{"1", "2"}, Ton: "x.mp3", Aufdecken: "5"}.vonSchuelern()
	if err != nil || len(e.Links) != 2 || e.Ton != "" || e.Aufdecken != "" {
		t.Errorf("%+v %v", e, err)
	}
}
