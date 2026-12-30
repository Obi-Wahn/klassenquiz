package main

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

func auswertungsSpiel(t *testing.T) *Spiel {
	toleranz := 5.0
	s := neuesSpiel(&Quiz{Titel: "Test: 1/2", Fragen: []Frage{
		{Typ: typAuswahl, Text: "Leicht", Antworten: []string{"A", "B", "C"}, Richtig: []int{0}},
		{Typ: typAuswahl, Text: "Schwer", Antworten: []string{"A", "B", "C"}, Richtig: []int{0, 1}},
		{Typ: typText, Text: "Tippen", Loesungen: []string{"Rhein"}},
		{Typ: typSchaetzen, Text: "Nächster", Zahl: 100},
		{Typ: typSchaetzen, Text: "Toleranz", Zahl: 100, Toleranz: &toleranz},
		{Typ: typWahrFalsch, Text: "Leer", Antworten: []string{"Wahr", "Falsch"}, Richtig: []int{0}},
	}})
	antworten := [][]abgabe{
		{{wahl: []int{0}}, {wahl: []int{0}}, {text: "=Elbe"}, {zahl: 90}, {zahl: 100}},
		{{wahl: []int{0}}, {wahl: []int{0}}, {text: "=elbe"}, {zahl: 120}, {zahl: 104}},
		{{wahl: []int{0}}, {wahl: []int{2}}, {text: "der Rhein"}, {zahl: 300}, {zahl: 1}},
		{{wahl: []int{1}}, {wahl: []int{0, 1}}, {text: "Geheimnis"}, {zahl: 130}},
	}
	for i, alle := range antworten {
		p, err := s.beitreten(fmt.Sprint("Kind ", i))
		if err != nil {
			t.Fatal(err)
		}
		for nr, a := range alle {
			p.antworten[nr] = a
		}
	}
	s.phase, s.nr = phaseEnde, len(s.quiz.Fragen)-1
	return s
}

func TestAuswertung(t *testing.T) {
	s := auswertungsSpiel(t)
	w := s.auswertung()
	if w[0].Richtig != 3 || w[0].Fehler != "" {
		t.Errorf("Ein einzelner Fehler gehört nicht hinein: %+v", w[0])
	}
	if w[1].Richtig != 1 || w[1].Fehler != "A" || w[1].FehlerAnzahl != 2 || w[1].Loesung != "A + B" {
		t.Errorf("%+v", w[1])
	}
	if w[2].Richtig != 1 || w[2].Fehler != "=Elbe" || w[2].FehlerAnzahl != 2 {
		t.Errorf("%+v", w[2])
	}
	if !w[3].NurSchaetzung || w[3].Mitte != "125" || w[3].Richtig != 0 {
		t.Errorf("%+v", w[3])
	}
	if w[4].Richtig != 2 || w[4].Ohne != 1 {
		t.Errorf("%+v", w[4])
	}
	folge := []string{}
	for _, w := range schwerZuerst(w) {
		folge = append(folge, w.Text)
	}
	if strings.Join(folge, " ") != "Schwer Tippen Toleranz Leicht Nächster Leer" {
		t.Error(folge)
	}
	if s.beamerAnsicht().Auswertung != nil || s.schuelerAnsicht(s.teilnehmer[0]).Auswertung != nil {
		t.Error("Die Auswertung ist nur für die Lehrkraft")
	}
}

func TestAuswertungAlsDatei(t *testing.T) {
	s, neu := aufbau(t)
	lehrer, kind := neu(), neu()
	const pfad = "/api/lehrkraft/auswertung.csv"
	holen := func(g *geraet, soll int) (string, string) {
		t.Helper()
		a, err := g.c.Get(g.url + pfad)
		if err != nil {
			t.Fatal(err)
		}
		defer a.Body.Close()
		if a.StatusCode != soll {
			t.Errorf("%d statt %d", a.StatusCode, soll)
		}
		roh, _ := io.ReadAll(a.Body)
		return string(roh), a.Header.Get("Content-Disposition")
	}
	lehrer.soll(200, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)
	holen(lehrer, 409)
	s.mu.Lock()
	s.spiel = auswertungsSpiel(t)
	s.mu.Unlock()
	holen(kind, 401)
	text, name := holen(lehrer, 200)
	if !strings.HasPrefix(text, "\ufeffNr.;Frage;") || !strings.Contains(text, "\r\n2;Schwer;A + B;4;0;1;25;A;2;\r\n") ||
		!strings.Contains(text, ";'=Elbe;2;") || strings.Contains(text, "Kind") || strings.Contains(text, "Geheimnis") {
		t.Error(text)
	}
	if !strings.Contains(name, "Test%201%202") && !strings.Contains(name, "Test 12") {
		t.Error(name)
	}
}

func TestZelle(t *testing.T) {
	for ein, aus := range map[string]string{"-5,5": "-5,5", "-1.234": "-1.234", "-a": "'-a", "=1+1": "'=1+1", "": "", "Rhein": "Rhein"} {
		if zelle(ein) != aus {
			t.Errorf("%s: %s", ein, zelle(ein))
		}
	}
}
