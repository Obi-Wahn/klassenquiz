package server

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"klassenquiz/internal/quiz"
	"klassenquiz/internal/spiel"
)

func TestTonUndAufdecken(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, kind := neu(), neu()
	bunt := image.NewRGBA(image.Rect(0, 0, 80, 80))
	for i := range 80 * 80 {
		bunt.Set(i%80, i/80, color.RGBA{255, 0, 0, 255})
	}
	var b bytes.Buffer
	png.Encode(&b, bunt)
	os.WriteFile(filepath.Join(s.quizOrdner, quiz.BilderOrdner, "rot.png"), b.Bytes(), 0o644)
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
	if st, _ := kind.holen("/api/ton/" + s.spiel.Bildname()); st != 404 {
		t.Error("Der Ton ist zu früh zu hören")
	}
	lehrer.weiter()

	// rot zählt, wie viele der 16 Teile zu sehen sind
	rot := func(v spiel.Ansicht) (n int) {
		_, roh := kind.holen(v.Frage.Bild)
		bild, _, err := image.Decode(bytes.NewReader(roh))
		if err != nil {
			t.Fatal(err)
		}
		for i := range spiel.AufdeckTeile {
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
	lehrer.soll(200, "/api/lehrkraft/aufdecken", `{"stand":"`+s.spiel.Stand()+`","angehalten":true}`)
	v, _ = kind.live("/api/schueler/live", jede)
	erst := v.Frage.Aufgedeckt
	if erst > 2 || rot(v) != erst {
		t.Error(erst, rot(v))
	}
	lehrer.soll(200, "/api/lehrkraft/aufdecken", `{"stand":"`+s.spiel.Stand()+`"}`)
	time.Sleep(1200 * time.Millisecond)
	if v, _ = kind.live("/api/schueler/live", jede); v.Frage.Aufgedeckt != erst+1 || rot(v) != erst+1 {
		t.Error("angehalten, dann ein Teil von Hand:", v.Frage.Aufgedeckt)
	}
	lehrer.soll(200, "/api/lehrkraft/aufdecken", `{"stand":"`+s.spiel.Stand()+`","angehalten":false}`)
	if v, _ = kind.live("/api/schueler/live", func(a spiel.Ansicht) bool { return a.Frage.Aufgedeckt == erst+3 }); rot(v) != erst+3 {
		t.Error("läuft nicht von selbst weiter")
	}
	lehrer.weiter()
	if v, _ = kind.live("/api/schueler/live", jede); v.Frage.Teile != 0 || rot(v) != spiel.AufdeckTeile {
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

	pfad := filepath.Join(s.quizOrdner, quiz.TonOrdner, ton)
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
	q := s.quizEintrag(fmt.Sprint(m["datei"])).Quiz
	if !hochgeladen.MatchString(q.Fragen[2].Ton) || quiz.DateienFehlen(s.quizOrdner, &q.Fragen[2]) != nil {
		t.Error(q.Fragen[2])
	}

	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"`+datei+`"}`)
	kind.soll(200, "/api/schueler/beitreten", `{"code":"`+s.spiel.Code+`","name":"K"}`)
	for s.spiel.Phase != spiel.PhaseEnde {
		lehrer.weiter()
	}
	kind.soll(200, "/api/schueler/ueben", `{"was":"alles"}`)
	for pos := range 4 {
		v, _ := kind.live("/api/schueler/live", func(a spiel.Ansicht) bool { return a.Phase == spiel.PhaseFrage && a.Frage.Nr == pos })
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

	e, err := quiz.FrageEingabe{Typ: quiz.TypZuordnen, Text: "A", Links: []string{"a", "b"}, Antworten: []string{"1", "2"}, Ton: "x.mp3", Aufdecken: "5"}.VonSchuelern()
	if err != nil || len(e.Links) != 2 || e.Ton != "" || e.Aufdecken != "" {
		t.Errorf("%+v %v", e, err)
	}
}
