package spiel

import (
	"slices"
	"time"

	"klassenquiz/internal/quiz"
)

const (
	// Das ist der höchste Bonus. Die Zeit ist in ebenso viele gleiche Abschnitte geteilt,
	// in jedem gibt es einen Punkt weniger.
	PunkteTempo = 5
	// So lange gibt es Tempo-Punkte bei Fragen ohne Zeitlimit
	tempoOhneLimit = 30 * time.Second
)

// ---------- Im Spiel ----------

func (s *Spiel) FrageZeigen() {
	s.Phase, s.beginn, s.Ende = PhaseFrage, time.Now(), time.Time{}
	s.aufdeckenBeginnen()
	if limit := s.Quiz.Zeitlimit(s.Nr); limit > 0 {
		s.Ende = s.beginn.Add(limit)
	}
}

// abgeben merkt sich die Antwort auf die aktuelle Frage und wie lange sie gedauert hat.
// Dieselbe Antwort noch einmal zu schicken, kostet keine Zeit.
func (s *Spiel) abgeben(t *Teilnehmer, neu abgabe) {
	neu.dauer = time.Since(s.beginn)
	if alt, da := t.antworten[s.Nr]; da && slices.Equal(alt.wahl, neu.wahl) && alt.text == neu.text && alt.zahl == neu.zahl {
		neu.dauer = alt.dauer
	}
	t.antworten[s.Nr] = neu
}

func (s *Spiel) tempoMax() int {
	if s.Quiz.OhneTempo {
		return 0
	}
	return PunkteTempo
}

// tempoBonus gibt es nur für richtige Antworten. Bei „am nächsten dran“ zählt die Genauigkeit, nicht das Tempo.
func (s *Spiel) tempoBonus(t *Teilnehmer, nr int) int {
	f := &s.Quiz.Fragen[nr]
	if s.Quiz.OhneTempo || f.Typ == quiz.TypSchaetzen && f.Toleranz == nil || !s.hatRichtig(t, nr) {
		return 0
	}
	zeit := s.Quiz.Zeitlimit(nr)
	if zeit == 0 {
		zeit = tempoOhneLimit
	}
	return tempoPunkte(t.antworten[nr].dauer, zeit)
}

func tempoPunkte(dauer, zeit time.Duration) int {
	if dauer >= zeit {
		return 0
	}
	return PunkteTempo - int(dauer*PunkteTempo/zeit)
}
