package main

import (
	"errors"
	"math"
	"net/http"
	"slices"
)

// Üben im eigenen Tempo: Nach dem Quiz geht jedes Kind die Fragen allein noch einmal durch.
// Dafür bekommt es ein eigenes kleines Spiel mit sich als einzigem Teilnehmer. So lässt sich
// jede Frageart ohne weiteres Zutun üben. Die Rangliste des Quiz bleibt, wie sie ist.

const phaseUebungsende = "uebungsende"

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

// uebenStarten beginnt einen Durchgang mit allen Fragen oder nur mit den zuletzt falschen.
func (s *Spiel) uebenStarten(t *Teilnehmer, nurFalsche bool) error {
	if s.phase != phaseEnde {
		return errors.New("Üben kannst du, wenn das Quiz zu Ende ist.")
	}
	if t.uebung != nil && t.uebung.pos < len(t.uebung.reihe) {
		return nil // doppelt getippt
	}
	reihe := s.falsche(t)
	if !nurFalsche {
		reihe = nil
		for nr := range s.quiz.Fragen {
			reihe = append(reihe, nr)
		}
	}
	if len(reihe) == 0 {
		return errors.New("Du hattest alles richtig.")
	}
	spiel := neuesSpiel(s.uebungsquiz())
	ich, err := spiel.aufnehmen(t.Name, maxZentraleName+4)
	if err != nil {
		return err
	}
	t.uebung = &uebung{spiel: spiel, ich: ich, reihe: reihe}
	t.uebung.zeigen()
	return nil
}

// falsche sind die Fragen, die im letzten Durchgang nicht richtig waren, zuerst die aus dem Quiz.
func (s *Spiel) falsche(t *Teilnehmer) []int {
	var liste []int
	if u := t.uebung; u != nil {
		for _, nr := range u.reihe {
			if !u.spiel.hatRichtig(u.ich, nr) {
				liste = append(liste, nr)
			}
		}
		return liste
	}
	for nr := range s.quiz.Fragen {
		if s.punkte(t, nr) == 0 || s.quiz.Fragen[nr].zumOrdnen() && !s.hatRichtig(t, nr) {
			liste = append(liste, nr)
		}
	}
	return liste
}

// uebungsquiz ist das Quiz ohne den Vergleich mit anderen: Allein wäre jede Schätzung die nächste.
// Richtig ist beim Üben deshalb, was in der Klasse für Punkte gereicht hätte.
func (s *Spiel) uebungsquiz() *Quiz {
	q := *s.quiz
	q.OhneTempo = true
	q.Fragen = slices.Clone(q.Fragen)
	for nr := range q.Fragen {
		f := &q.Fragen[nr]
		f.Aufdecken = 0            // allein gleich das ganze Bild
		f.TonGeraete = f.Ton != "" // vorne läuft nichts mehr mit
		if f.Typ != typSchaetzen || f.Toleranz != nil {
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
	u.spiel.nr, u.spiel.phase = u.reihe[u.pos], phaseFrage
}

// weiter geht zur nächsten Frage. Mit pos überspringt ein doppeltes Tippen keine.
func (u *uebung) weiter(pos int) {
	if pos != u.pos || u.spiel.phase != phaseAufloesung {
		return
	}
	u.pos++
	if u.pos < len(u.reihe) {
		u.zeigen()
	} else {
		u.spiel.phase = phaseUebungsende
	}
}

func (u *uebung) ansicht() ansicht {
	a := u.spiel.schuelerAnsicht(u.ich)
	a.Plus = 0 // Üben bringt keine Punkte
	a.Ueben = &ansichtUeben{Pos: u.pos, Von: len(u.reihe)}
	for _, nr := range u.reihe {
		if u.spiel.hatRichtig(u.ich, nr) {
			a.Ueben.Richtig++
		}
	}
	return a
}

// seite ist, was das Gerät eines Kindes zeigt: das gemeinsame Quiz oder seine Übung.
func (s *Spiel) seite(t *Teilnehmer) ansicht {
	if t.uebung != nil {
		return t.uebung.ansicht()
	}
	a := s.schuelerAnsicht(t)
	if s.phase == phaseEnde {
		a.Falsche = len(s.falsche(t))
	}
	return a
}

// antwortVon nimmt eine Antwort im Quiz oder beim Üben an. Beim Üben folgt sofort die Auflösung.
func (s *Spiel) antwortVon(t *Teilnehmer, nr int, wahl []int, text string) error {
	u := t.uebung
	if u == nil {
		return s.antworten(t, nr, wahl, text)
	}
	if err := u.spiel.antworten(u.ich, nr, wahl, text); err != nil {
		return err
	}
	u.spiel.phase = phaseAufloesung
	return nil
}

// uebende zählt, wer gerade mitten in einem Durchgang steckt.
func (s *Spiel) uebende() int {
	n := 0
	for _, t := range s.teilnehmer {
		if t.uebung != nil && t.verbunden > 0 && t.uebung.pos < len(t.uebung.reihe) {
			n++
		}
	}
	return n
}

// zuMarke findet das Spiel, das gerade die Frage mit diesem Bild zeigt, auch beim Üben.
func (s *Spiel) zuMarke(name string) *Spiel {
	if s.frageAnsicht(false) != nil && s.bildname() == name {
		return s
	}
	for _, t := range s.teilnehmer {
		if t.uebung != nil {
			if gefunden := t.uebung.spiel.zuMarke(name); gefunden != nil {
				return gefunden
			}
		}
	}
	return nil
}

func (s *Server) ueben(w http.ResponseWriter, r *http.Request) {
	var ein struct {
		Was string // alles, falsche, weiter oder schluss
		Pos int
	}
	if !lesen(w, r, &ein) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var t *Teilnehmer
	if s.spiel != nil {
		t = s.spiel.nachToken(keks(r, keksSchueler))
	}
	if t == nil {
		ablehnen(w, http.StatusForbidden, "Du bist nicht mehr im Quiz.")
		return
	}
	switch ein.Was {
	case "alles", "falsche":
		if err := s.spiel.uebenStarten(t, ein.Was == "falsche"); err != nil {
			ablehnen(w, http.StatusConflict, err.Error())
			return
		}
	case "weiter":
		if t.uebung != nil {
			t.uebung.weiter(ein.Pos)
		}
	case "schluss":
		t.uebung = nil
	default:
		ablehnen(w, http.StatusBadRequest, "Die Anfrage war nicht lesbar.")
		return
	}
	s.melden()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}
