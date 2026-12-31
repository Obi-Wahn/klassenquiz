package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"klassenquiz/internal/quiz"
	"klassenquiz/internal/spiel"
)

func TestErklaerung(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, kind := neu(), neu()
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	lehrer.soll(200, "/api/lehrkraft/speichern", `{"titel":"T","fragen":[{"typ":"wahr-falsch","text":"A","richtig":[0],"erklaerung":"Weil es\nso ist."}]}`)
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"quiz-t.txt"}`)
	kind.soll(200, "/api/schueler/beitreten", `{"code":"`+s.spiel.Code+`","name":"K"}`)
	lehrer.weiter()
	seiten := map[string]*geraet{"/api/schueler/live": kind, "/api/beamer/live": kind, "/api/lehrkraft/live": lehrer}
	for pfad, g := range seiten {
		if _, roh := g.live(pfad, jede); strings.Contains(roh, "Weil") {
			t.Errorf("%s verrät die Erklärung vor der Lösung", pfad)
		}
	}
	lehrer.weiter()
	for pfad, g := range seiten {
		if v, _ := g.live(pfad, jede); v.Frage == nil || v.Frage.Erklaerung != "Weil es so ist." {
			t.Errorf("%s ohne Erklärung: %+v", pfad, v.Frage)
		}
	}
	// Auch beim Üben erst nach der Antwort
	for range 3 {
		lehrer.weiter()
	}
	kind.soll(200, "/api/schueler/ueben", `{"was":"alles"}`)
	if v, _ := kind.live("/api/schueler/live", jede); v.Phase != spiel.PhaseFrage || v.Frage.Erklaerung != "" {
		t.Errorf("%+v", v)
	}
	kind.soll(200, "/api/schueler/antwort", `{"frage":0,"wahl":[0]}`)
	if v, _ := kind.live("/api/schueler/live", jede); v.Frage.Erklaerung != "Weil es so ist." {
		t.Errorf("%+v", v.Frage)
	}
}

func TestQuizListe(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, kind := neu(), neu()
	if st, _ := kind.holen("/api/lehrkraft/quizze"); st != 401 {
		t.Error("Die Klasse darf die Quizze nicht sehen")
	}
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	os.WriteFile(filepath.Join(s.quizOrdner, "kaputt.txt"), []byte("Frage: ?"), 0o644)
	st, roh := lehrer.holen("/api/lehrkraft/quizze")
	if st != 200 || strings.Contains(string(roh), "kaputt") || strings.Count(string(roh), `"datei"`) != 3 {
		t.Error(st, string(roh))
	}
}

func TestStartGrenzfaelle(t *testing.T) {
	s, neu := aufbau(t)
	lehrer := neu()
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	lehrer.soll(200, "/api/lehrkraft/start", `{"datei":"beispiel-allgemeinwissen.txt"}`)
	code := s.spiel.Code
	lehrer.soll(409, "/api/lehrkraft/start", `{"datei":"beispiel-schaetzen-und-bilder.txt"}`)
	if s.spiel.Code != code {
		t.Error("Ein zweiter Start darf das laufende Quiz nicht ersetzen")
	}
	lehrer.soll(200, "/api/lehrkraft/beenden", `{}`)
	os.Remove(filepath.Join(s.quizOrdner, quiz.BilderOrdner, "beispiel-flagge.png"))
	lehrer.soll(404, "/api/lehrkraft/start", `{"datei":"beispiel-schaetzen-und-bilder.txt"}`)
}
