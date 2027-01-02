// Package spiel ist eine laufende Runde: Teilnehmer, Antworten, Punkte und was jedes Gerät davon sieht.
// Es weiß nichts von Browsern und Dateien.
package spiel

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"klassenquiz/internal/quiz"
	"klassenquiz/internal/zufall"
)

// Phasen eines Spiels
const (
	PhaseWarten        = "warten"        // Klasse tritt bei
	PhaseFrage         = "frage"         // Antworten sind offen
	PhaseAufloesung    = "aufloesung"    // Lösung und Verteilung sind zu sehen
	PhaseZwischenstand = "zwischenstand" // Rangliste nach einer Frage
	PhaseSiegerehrung  = "siegerehrung"  // Podest, ein Platz nach dem anderen
	PhaseEnde          = "ende"          // Podest und ganze Tabelle
)

const (
	maxTeilnehmer = 200
	MaxName       = 20
)

type Teilnehmer struct {
	ID        int
	Name      string
	Token     string
	Kind      string    // Kennung aus der Kinderliste der Schulapp-Zentrale, sonst leer
	OhneCode  bool      // kam über die Klasse herein, siehe klasse.go
	Verbunden int       // offene Live-Verbindungen
	Getrennt  time.Time // seitdem ist keine mehr offen
	antworten map[int]abgabe
	Uebung    *uebung // nach dem Quiz, sonst nil
}

// abgabe ist die Antwort auf eine Frage, je nach Fragetyp Auswahl, Text oder Zahl.
type abgabe struct {
	wahl []int
	text string
	zahl float64
	// von der Frage bis zur letzten Änderung der Antwort
	dauer time.Duration
}

// Spiel ist eine laufende Runde. Sie liegt nur im Arbeitsspeicher:
// Namen und Antworten sind nach dem Beenden weg. Die Sperre hält der Server.
type Spiel struct {
	Code       string
	Quiz       *quiz.Quiz
	Phase      string
	Nr         int // aktuelle Frage, ab 0
	Teilnehmer []*Teilnehmer
	letzteID   int
	mischung   [][]int // je Frage zum Ordnen: gezeigte Stelle -> Antwort
	// Bild aufdecken, für die aktuelle Frage:
	Aufgedeckt int
	Angehalten bool
	teilfolge  []int           // zufällige Reihenfolge der Teile
	Bildmarke  string          // geheim, bis die Frage zu sehen ist
	enthuellt  int             // Siegerehrung: bester schon gezeigter Platz
	beginn     time.Time       // der aktuellen Frage
	Ende       time.Time       // des Zeitlimits, sonst leer
	Klasse     Klasse          // kommt über die Schulapp-Zentrale ohne Code herein, sonst leer
	Entfernt   map[string]bool // Kinder aus der Zentrale, die nur noch mit Code hereinkommen
	Automatik  Automatik
	// Geräte, die mit einem vergebenen Namen weiterspielen wollen, siehe rueckkehr.go
	rueckkehrer     []rueckkehr
	letzteRueckkehr int
}

func Neu(q *quiz.Quiz) *Spiel {
	return &Spiel{Code: zufall.Ziffern(4), Quiz: q, mischung: mischungen(q), Phase: PhaseWarten, Bildmarke: zufall.Text(), enthuellt: letzterPodest + 1, Entfernt: map[string]bool{}}
}

func (s *Spiel) Frage() *quiz.Frage { return &s.Quiz.Fragen[s.Nr] }

func (s *Spiel) NachToken(token string) *Teilnehmer {
	if token == "" {
		return nil
	}
	for _, t := range s.Teilnehmer {
		if t.Token == token {
			return t
		}
	}
	return nil
}

func (s *Spiel) Vorbei() bool { return s.Phase == PhaseSiegerehrung || s.Phase == PhaseEnde }

func (s *Spiel) nameVergeben(name string) bool {
	return slices.ContainsFunc(s.Teilnehmer, func(t *Teilnehmer) bool { return strings.EqualFold(t.Name, name) })
}

func (s *Spiel) Beitreten(name string) (*Teilnehmer, error) { return s.aufnehmen(name, MaxName) }

func (s *Spiel) aufnehmen(name string, hoechstens int) (*Teilnehmer, error) {
	name = quiz.NameSaeubern(name)
	if strings.Trim(name, "\u200d ") == "" {
		return nil, errors.New("Bitte gib einen Spitznamen ein.")
	}
	if utf8.RuneCountInString(name) > hoechstens {
		return nil, fmt.Errorf("Der Name darf höchstens %d Zeichen lang sein.", hoechstens)
	}
	if s.Vorbei() {
		return nil, errors.New("Dieses Quiz ist schon zu Ende.")
	}
	if len(s.Teilnehmer) >= maxTeilnehmer {
		return nil, errors.New("Das Quiz ist voll.")
	}
	if s.nameVergeben(name) {
		return nil, ErrNameVergeben
	}
	s.letzteID++
	t := &Teilnehmer{ID: s.letzteID, Name: name, Token: zufall.Text(), Getrennt: time.Now(), antworten: map[int]abgabe{}}
	s.Teilnehmer = append(s.Teilnehmer, t)
	return t, nil
}

func (s *Spiel) Entfernen(id int) {
	s.Teilnehmer = slices.DeleteFunc(s.Teilnehmer, func(t *Teilnehmer) bool { return t.ID == id })
	s.rueckkehrer = slices.DeleteFunc(s.rueckkehrer, func(r rueckkehr) bool { return r.teilnehmer == id })
}

// Antworten nimmt eine Antwort an. Bis zur Auflösung darf sie sich noch ändern.
func (s *Spiel) Antworten(t *Teilnehmer, nr int, wahl []int, text string) error {
	if s.Phase != PhaseFrage || nr != s.Nr {
		return errors.New("Diese Frage ist schon beendet.")
	}
	f := s.Frage()
	text = quiz.NameSaeubern(text)
	switch f.Typ {
	case quiz.TypSchaetzen:
		zahl, err := quiz.ZahlLesen(text)
		if err != nil {
			return err
		}
		s.abgeben(t, abgabe{zahl: zahl})
		return nil
	case quiz.TypText:
		if text == "" {
			return errors.New("Bitte gib eine Antwort ein.")
		}
		if utf8.RuneCountInString(text) > quiz.MaxEingabe {
			return errors.New("Die Antwort ist zu lang.")
		}
		s.abgeben(t, abgabe{text: text})
		return nil
	case quiz.TypReihenfolge, quiz.TypZuordnen, quiz.TypZeitstrahl:
		if !ordnungGueltig(wahl, len(f.Antworten)) {
			return errors.New("Deine Antwort ist noch nicht vollständig.")
		}
		s.abgeben(t, abgabe{wahl: slices.Clone(wahl)})
		return nil
	}
	wahl = slices.Clone(wahl)
	slices.Sort(wahl)
	wahl = slices.Compact(wahl)
	if len(wahl) == 0 || wahl[0] < 0 || wahl[len(wahl)-1] >= len(f.Antworten) ||
		(len(f.Richtig) == 1 && len(wahl) != 1) {
		return errors.New("Diese Auswahl geht hier nicht.")
	}
	s.abgeben(t, abgabe{wahl: wahl})
	return nil
}

// Weiter schaltet einen Schritt vor: Frage zeigen, auflösen, Zwischenstand, nächste Frage.
// Nach der letzten Frage folgt statt des Zwischenstands die Siegerehrung.
func (s *Spiel) Weiter() {
	switch s.Phase {
	case PhaseWarten:
		s.FrageZeigen()
	case PhaseFrage:
		s.Phase = PhaseAufloesung
	case PhaseAufloesung:
		if s.Nr+1 < len(s.Quiz.Fragen) {
			s.Phase = PhaseZwischenstand
		} else {
			s.ehren()
		}
	case PhaseZwischenstand:
		s.Nr++
		s.FrageZeigen()
	case PhaseSiegerehrung:
		s.ehren()
	}
}

// Gelten nimmt eine eingetippte Antwort nachträglich als richtig an, für alle, die dasselbe schrieben.
func (s *Spiel) Gelten(id int) {
	if s.Phase != PhaseAufloesung || s.Frage().Typ != quiz.TypText {
		return
	}
	for _, t := range s.Teilnehmer {
		if a, da := t.antworten[s.Nr]; t.ID == id && da && !s.hatRichtig(t, s.Nr) {
			s.Frage().Loesungen = append(s.Frage().Loesungen, a.text)
		}
	}
}
