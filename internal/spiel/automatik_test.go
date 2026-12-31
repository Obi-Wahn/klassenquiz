package spiel

import (
	"testing"
	"time"

	"klassenquiz/internal/quiz"
)

func TestAlleFertig(t *testing.T) {
	s := Neu(&quiz.Quiz{Fragen: []quiz.Frage{{Typ: quiz.TypAuswahl, Antworten: []string{"a", "b"}, Richtig: []int{0}}}})
	jetzt := time.Now()
	soll := func(was string, fertig, spaeter bool) {
		t.Helper()
		if f, p := s.AlleFertig(jetzt); f != fertig || !p.IsZero() != spaeter {
			t.Errorf("%s: %v %v", was, f, p)
		}
	}
	s.Weiter()
	soll("niemand da", false, false)
	a, _ := s.Beitreten("A")
	b, _ := s.Beitreten("B")
	a.Verbunden, b.Verbunden = 1, 1
	s.Antworten(a, 0, []int{0}, "")
	soll("B fehlt", false, false)
	b.Verbunden, b.Getrennt = 0, jetzt.Add(-time.Second)
	soll("B eben abgerissen", false, true)
	b.Getrennt = jetzt.Add(-time.Minute)
	soll("B lange weg", true, false)
	a.Verbunden = 0
	soll("WLAN weg", false, false)
	s.Antworten(b, 0, []int{1}, "")
	soll("alle geantwortet, Geräte aus", true, false)
}
