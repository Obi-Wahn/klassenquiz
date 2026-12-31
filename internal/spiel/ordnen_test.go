package spiel

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"klassenquiz/internal/quiz"
)

func TestOrdnenWerten(t *testing.T) {
	for _, f := range []quiz.Frage{
		{Typ: quiz.TypReihenfolge, Text: "A", Antworten: []string{"a", "b", "c", "d"}},
		{Typ: quiz.TypZuordnen, Text: "A", Links: []string{"1", "2", "3", "4"}, Antworten: []string{"a", "b", "c", "b"}},
	} {
		s := Neu(&quiz.Quiz{OhneTempo: true, Fragen: []quiz.Frage{f}})
		kind, _ := s.Beitreten("Kind")
		s.Weiter()
		gezeigt := s.frageAnsicht(false).Antworten
		if slices.Equal(gezeigt, f.Antworten) {
			t.Error("Die Klasse sieht gleich die Lösung")
		}
		roh, _ := json.Marshal(s.SchuelerAnsicht(kind))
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
			s.Phase = PhaseFrage
			if err := s.Antworten(kind, 0, wahl, ""); err != nil {
				t.Fatal(err)
			}
			s.Phase = PhaseAufloesung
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
		s.Phase = PhaseFrage
		erste := slices.Index(gezeigt, "a")
		if err := s.Antworten(kind, 0, []int{erste, -1, -1, -1}, ""); err != nil || s.punkte(kind, 0) != 3 || s.hatRichtig(kind, 0) {
			t.Error("angefangen:", err, s.punkte(kind, 0))
		}
		s.Phase = PhaseAufloesung
		if w := s.Auswertung()[0]; w.Richtig != 0 || !strings.Contains(w.Loesung, "c") {
			t.Errorf("%+v", w)
		}
		s.Phase = PhaseFrage
		for _, wahl := range [][]int{nil, {0, 1, 2}, {0, 1, 2, 2}, {0, 1, 2, 4}, {-2, 0, 1, 2}, {-1, -1, -1, -1}, {0, 1, 2, 3, 3}} {
			if s.Antworten(kind, 0, wahl, "") == nil {
				t.Error("nicht erlaubt:", wahl)
			}
		}
	}
}
