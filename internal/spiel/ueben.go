package spiel

import (
	"errors"
	"math"
	"slices"

	"klassenquiz/internal/quiz"
)

// Üben im eigenen Tempo: Nach dem Quiz geht jedes Kind die Fragen allein noch einmal durch.
// Dafür bekommt es ein eigenes kleines Spiel mit sich als einzigem Teilnehmer. So lässt sich
// jede Frageart ohne weiteres Zutun üben. Die Rangliste des Quiz bleibt, wie sie ist.

const PhaseUebungsende = "uebungsende"

type uebung struct {
	spiel *Spiel
	ich   *Teilnehmer
	reihe []int // Nummern der Fragen in diesem Durchgang
	pos   int   // aktuelle Stelle in reihe; am Ende len(reihe)
}

type ansichtUeben struct {
	Pos     int `json:"pos"` // ab 0
	Von     int `json:"von"`
	Richtig int `json:"richtig"`
}

// UebenStarten beginnt einen Durchgang mit allen Fragen oder nur mit den zuletzt falschen.
func (s *Spiel) UebenStarten(t *Teilnehmer, nurFalsche bool) error {
	if s.Phase != PhaseEnde {
		return errors.New("Üben kannst du, wenn das Quiz zu Ende ist.")
	}
	if t.Uebung != nil && t.Uebung.pos < len(t.Uebung.reihe) {
		return nil // doppelt getippt
	}
	reihe := s.falsche(t)
	if !nurFalsche {
		reihe = nil
		for nr := range s.Quiz.Fragen {
			reihe = append(reihe, nr)
		}
	}
	if len(reihe) == 0 {
		return errors.New("Du hattest alles richtig.")
	}
	runde := Neu(s.uebungsquiz())
	ich, err := runde.aufnehmen(t.Name, MaxZentraleName+4)
	if err != nil {
		return err
	}
	t.Uebung = &uebung{spiel: runde, ich: ich, reihe: reihe}
	t.Uebung.zeigen()
	return nil
}

// falsche sind die Fragen, die im letzten Durchgang nicht richtig waren, zuerst die aus dem Quiz.
func (s *Spiel) falsche(t *Teilnehmer) []int {
	var liste []int
	if u := t.Uebung; u != nil {
		for _, nr := range u.reihe {
			if !u.spiel.hatRichtig(u.ich, nr) {
				liste = append(liste, nr)
			}
		}
		return liste
	}
	for nr := range s.Quiz.Fragen {
		if s.punkte(t, nr) == 0 || s.Quiz.Fragen[nr].ZumOrdnen() && !s.hatRichtig(t, nr) {
			liste = append(liste, nr)
		}
	}
	return liste
}

// uebungsquiz ist das Quiz ohne den Vergleich mit anderen: Allein wäre jede Schätzung die nächste.
// Richtig ist beim Üben deshalb, was in der Klasse für Punkte gereicht hätte.
func (s *Spiel) uebungsquiz() *quiz.Quiz {
	q := *s.Quiz
	q.OhneTempo = true
	q.Fragen = slices.Clone(q.Fragen)
	for nr := range q.Fragen {
		f := &q.Fragen[nr]
		f.Aufdecken = 0            // allein gleich das ganze Bild
		f.TonGeraete = f.Ton != "" // vorne läuft nichts mehr mit
		if f.Typ != quiz.TypSchaetzen || f.Toleranz != nil {
			continue
		}
		grenze := math.Abs(f.Zahl) / 10 // hat niemand geschätzt, gelten 10 Prozent
		if stufen := s.abstaende(nr); len(stufen) > 0 {
			slices.Sort(stufen)
			stufen = slices.CompactFunc(stufen, gleichWeit)
			grenze = stufen[min(len(stufen), len(punkteSchaetzen))-1]
		}
		f.Toleranz = &grenze
	}
	return &q
}

func (u *uebung) zeigen() {
	u.spiel.Nr, u.spiel.Phase = u.reihe[u.pos], PhaseFrage
}

// Weiter geht zur nächsten Frage. Mit pos überspringt ein doppeltes Tippen keine.
func (u *uebung) Weiter(pos int) {
	if pos != u.pos || u.spiel.Phase != PhaseAufloesung {
		return
	}
	u.pos++
	if u.pos < len(u.reihe) {
		u.zeigen()
	} else {
		u.spiel.Phase = PhaseUebungsende
	}
}

func (u *uebung) ansicht() Ansicht {
	a := u.spiel.SchuelerAnsicht(u.ich)
	a.Plus = 0 // Üben bringt keine Punkte
	a.Ueben = &ansichtUeben{Pos: u.pos, Von: len(u.reihe)}
	for _, nr := range u.reihe {
		if u.spiel.hatRichtig(u.ich, nr) {
			a.Ueben.Richtig++
		}
	}
	return a
}

// Seite ist, was das Gerät eines Kindes zeigt: das gemeinsame Quiz oder seine Übung.
func (s *Spiel) Seite(t *Teilnehmer) Ansicht {
	if t.Uebung != nil {
		return t.Uebung.ansicht()
	}
	a := s.SchuelerAnsicht(t)
	if s.Phase == PhaseEnde {
		a.Falsche = len(s.falsche(t))
	}
	return a
}

// AntwortVon nimmt eine Antwort im Quiz oder beim Üben an. Beim Üben folgt sofort die Auflösung.
func (s *Spiel) AntwortVon(t *Teilnehmer, nr int, wahl []int, text string) error {
	u := t.Uebung
	if u == nil {
		return s.Antworten(t, nr, wahl, text)
	}
	if err := u.spiel.Antworten(u.ich, nr, wahl, text); err != nil {
		return err
	}
	u.spiel.Phase = PhaseAufloesung
	return nil
}

// uebende zählt, wer gerade mitten in einem Durchgang steckt.
func (s *Spiel) uebende() int {
	n := 0
	for _, t := range s.Teilnehmer {
		if t.Uebung != nil && t.Verbunden > 0 && t.Uebung.pos < len(t.Uebung.reihe) {
			n++
		}
	}
	return n
}

// ZuMarke findet das Spiel, das gerade die Frage mit diesem Bild zeigt, auch beim Üben.
func (s *Spiel) ZuMarke(name string) *Spiel {
	if s.frageAnsicht(false) != nil && s.Bildname() == name {
		return s
	}
	for _, t := range s.Teilnehmer {
		if t.Uebung != nil {
			if gefunden := t.Uebung.spiel.ZuMarke(name); gefunden != nil {
				return gefunden
			}
		}
	}
	return nil
}
