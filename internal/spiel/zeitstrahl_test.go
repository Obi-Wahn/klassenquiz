package spiel

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"klassenquiz/internal/quiz"
)

func TestZeitstrahl(t *testing.T) {
	f := quiz.Frage{Typ: quiz.TypZeitstrahl, Text: "A", Links: []string{"1492", "1789", "1789", "1989"}, Antworten: []string{"a", "b", "c", "d"}}
	for _, zeigen := range []bool{true, false} {
		f.ZeitenZeigen = zeigen
		s := Neu(&quiz.Quiz{OhneTempo: true, Fragen: []quiz.Frage{f}})
		kind, _ := s.Beitreten("Kind")
		s.Weiter()
		// Ohne Jahreszahlen dürfen sie weder auf den Geräten noch auf dem Beamer vorab stehen
		for _, a := range []Ansicht{s.SchuelerAnsicht(kind), s.BeamerAnsicht()} {
			roh, _ := json.Marshal(a)
			if strings.Contains(string(roh), "1492") != zeigen || strings.Contains(string(roh), `folge":[`) {
				t.Error(zeigen, string(roh))
			}
		}
		if v := s.LehrkraftAnsicht().Vorab; !strings.HasPrefix(v, "1492: a → 1789: b") {
			t.Error(v)
		}
		gezeigt := s.frageAnsicht(false).Antworten
		for tipp, punkte := range map[string]int{"abcd": 10, "acbd": 10, "bacd": 5, "dbca": 5} { // b und c sind gleich alt
			var wahl []int
			for _, text := range strings.Split(tipp, "") {
				wahl = append(wahl, slices.Index(gezeigt, text))
			}
			s.Phase = PhaseFrage
			if err := s.Antworten(kind, 0, wahl, ""); err != nil {
				t.Fatal(err)
			}
			s.Phase = PhaseAufloesung
			if p := s.punkte(kind, 0); p != punkte || s.hatRichtig(kind, 0) != (punkte == 10) {
				t.Error(tipp, p)
			}
		}
		if a := s.SchuelerAnsicht(kind).Frage; !slices.Equal(a.Links, f.Links) || !slices.Equal(a.Folge, f.Antworten) {
			t.Errorf("%+v", a)
		}
		if w := s.Auswertung()[0]; !strings.Contains(w.Loesung, "1989: d") {
			t.Errorf("%+v", w)
		}
	}
}

// Steht ein Ereignis mehrfach da, kann ein Kind die gleichen Texte nicht unterscheiden. Welchen davon es nimmt, ist egal.
func TestZeitstrahlGleicheTexte(t *testing.T) {
	f := quiz.Frage{Typ: quiz.TypZeitstrahl, Text: "A", Links: []string{"1896", "2004", "2004"}, Antworten: []string{"Athen", "Athen", "EU"}, ZeitenZeigen: true}
	s := Neu(&quiz.Quiz{OhneTempo: true, Fragen: []quiz.Frage{f}})
	kind, _ := s.Beitreten("Kind")
	s.Weiter()
	s.mischung[0] = []int{0, 1, 2}
	for _, wahl := range [][]int{{0, 1, 2}, {1, 0, 2}, {0, 2, 1}, {1, 2, 0}} {
		if err := s.Antworten(kind, 0, wahl, ""); err != nil || !s.hatRichtig(kind, 0) {
			t.Error(wahl, err, s.punkte(kind, 0))
		}
	}
	if s.Antworten(kind, 0, []int{2, 0, 1}, ""); s.hatRichtig(kind, 0) {
		t.Error("EU gehört nicht zu 1896")
	}
}
