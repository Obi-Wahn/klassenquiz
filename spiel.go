package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Phasen eines Spiels
const (
	phaseWarten        = "warten"        // Klasse tritt bei
	phaseFrage         = "frage"         // Antworten sind offen
	phaseAufloesung    = "aufloesung"    // Lösung und Verteilung sind zu sehen
	phaseZwischenstand = "zwischenstand" // Rangliste nach einer Frage
	phaseSiegerehrung  = "siegerehrung"  // Podest, ein Platz nach dem anderen
	phaseEnde          = "ende"          // Podest und ganze Tabelle
)

const (
	maxTeilnehmer = 200
	maxName       = 20
)

type Teilnehmer struct {
	ID        int
	Name      string
	token     string
	verbunden int // offene Live-Verbindungen
	antworten map[int][]int
}

// Spiel ist eine laufende Runde. Sie liegt nur im Arbeitsspeicher:
// Namen und Antworten sind nach dem Beenden weg. Die Sperre hält der Server.
type Spiel struct {
	Code       string
	quiz       *Quiz
	phase      string
	nr         int // aktuelle Frage, ab 0
	teilnehmer []*Teilnehmer
	letzteID   int
	enthuellt  int // Siegerehrung: bester schon gezeigter Platz
}

func neuesSpiel(q *Quiz) *Spiel {
	return &Spiel{Code: zufallsZiffern(4), quiz: q, phase: phaseWarten, enthuellt: letzterPodest + 1}
}

func (s *Spiel) frage() *Frage { return &s.quiz.Fragen[s.nr] }

func (s *Spiel) nachToken(token string) *Teilnehmer {
	if token == "" {
		return nil
	}
	for _, t := range s.teilnehmer {
		if t.token == token {
			return t
		}
	}
	return nil
}

func nameSaeubern(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if !unicode.IsPrint(r) && r != '\u200d' { // \u200d verbindet Emojis
			return -1
		}
		return r
	}, name)
	return strings.Join(strings.Fields(name), " ")
}

func (s *Spiel) beitreten(name string) (*Teilnehmer, error) {
	name = nameSaeubern(name)
	if strings.Trim(name, "\u200d ") == "" {
		return nil, errors.New("Bitte gib einen Spitznamen ein.")
	}
	if utf8.RuneCountInString(name) > maxName {
		return nil, errors.New("Der Name darf höchstens 20 Zeichen lang sein.")
	}
	if s.phase == phaseSiegerehrung || s.phase == phaseEnde {
		return nil, errors.New("Dieses Quiz ist schon zu Ende.")
	}
	if len(s.teilnehmer) >= maxTeilnehmer {
		return nil, errors.New("Das Quiz ist voll.")
	}
	for _, t := range s.teilnehmer {
		if strings.EqualFold(t.Name, name) {
			return nil, errors.New("Diesen Namen hat schon jemand. Nimm bitte einen anderen.")
		}
	}
	s.letzteID++
	t := &Teilnehmer{ID: s.letzteID, Name: name, token: zufallsText(), antworten: map[int][]int{}}
	s.teilnehmer = append(s.teilnehmer, t)
	return t, nil
}

func (s *Spiel) entfernen(id int) {
	s.teilnehmer = slices.DeleteFunc(s.teilnehmer, func(t *Teilnehmer) bool { return t.ID == id })
}

// antworten nimmt eine Antwort an. Bis zur Auflösung darf sie sich noch ändern.
func (s *Spiel) antworten(t *Teilnehmer, nr int, wahl []int) error {
	if s.phase != phaseFrage || nr != s.nr {
		return errors.New("Diese Frage ist schon beendet.")
	}
	f := s.frage()
	wahl = slices.Clone(wahl)
	slices.Sort(wahl)
	wahl = slices.Compact(wahl)
	if len(wahl) == 0 || wahl[0] < 0 || wahl[len(wahl)-1] >= len(f.Antworten) ||
		(len(f.Richtig) == 1 && len(wahl) != 1) {
		return errors.New("Diese Auswahl geht hier nicht.")
	}
	t.antworten[nr] = wahl
	return nil
}

// weiter schaltet einen Schritt vor: Frage zeigen, auflösen, Zwischenstand, nächste Frage.
// Nach der letzten Frage folgt statt des Zwischenstands die Siegerehrung.
func (s *Spiel) weiter() {
	switch s.phase {
	case phaseWarten:
		s.phase = phaseFrage
	case phaseFrage:
		s.phase = phaseAufloesung
	case phaseAufloesung:
		if s.nr+1 < len(s.quiz.Fragen) {
			s.phase = phaseZwischenstand
		} else {
			s.ehren()
		}
	case phaseZwischenstand:
		s.nr++
		s.phase = phaseFrage
	case phaseSiegerehrung:
		s.ehren()
	}
}

func (s *Spiel) hatRichtig(t *Teilnehmer, nr int) bool {
	return slices.Equal(t.antworten[nr], s.quiz.Fragen[nr].Richtig)
}

// ---------- Was die einzelnen Seiten sehen ----------

type ansichtFrage struct {
	Nr        int      `json:"nr"` // ab 0
	Von       int      `json:"von"`
	Typ       string   `json:"typ"`
	Text      string   `json:"text"`
	Antworten []string `json:"antworten"`
	Mehrere   bool     `json:"mehrere"`
	// erst bei der Auflösung:
	Richtig      []int `json:"richtig,omitempty"`
	Verteilung   []int `json:"verteilung,omitempty"`
	AllesRichtig int   `json:"allesRichtig"`
}

type ansichtTeilnehmer struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Verbunden   bool   `json:"verbunden"`
	Geantwortet bool   `json:"geantwortet"`
}

type ansicht struct {
	Phase       string              `json:"phase"`
	Titel       string              `json:"titel,omitempty"`
	Code        string              `json:"code,omitempty"`
	Adresse     string              `json:"adresse,omitempty"`
	Frage       *ansichtFrage       `json:"frage,omitempty"`
	Teilnehmer  []ansichtTeilnehmer `json:"teilnehmer,omitempty"`
	Anzahl      int                 `json:"anzahl"`
	Geantwortet int                 `json:"geantwortet"`
	Fragen      int                 `json:"fragen,omitempty"`
	Rangliste   []rang              `json:"rangliste,omitempty"`
	Podest      []rang              `json:"podest,omitempty"`
	// nur Lehrkraft
	NaechsterPlatz int           `json:"naechsterPlatz,omitempty"`
	Stand          string        `json:"stand,omitempty"`
	Quizze         []quizEintrag `json:"quizze,omitempty"`
	Ordner         string        `json:"ordner,omitempty"`
	Fehler         string        `json:"fehler,omitempty"`
	// nur Schüler
	Name       string `json:"name,omitempty"`
	Wahl       []int  `json:"wahl,omitempty"`
	WarRichtig *bool  `json:"warRichtig,omitempty"`
	Ich        *rang  `json:"ich,omitempty"`
	Plus       int    `json:"plus,omitempty"` // Punkte für die aktuelle Frage
}

// frageAnsicht gibt die Lösung erst bei der Auflösung heraus.
func (s *Spiel) frageAnsicht(verteilung bool) *ansichtFrage {
	if s.phase != phaseFrage && s.phase != phaseAufloesung {
		return nil
	}
	f := s.frage()
	a := &ansichtFrage{Nr: s.nr, Von: len(s.quiz.Fragen), Typ: f.Typ, Text: f.Text,
		Antworten: f.Antworten, Mehrere: len(f.Richtig) > 1}
	if s.phase == phaseAufloesung {
		a.Richtig = f.Richtig
		if verteilung {
			a.Verteilung = make([]int, len(f.Antworten))
			for _, t := range s.teilnehmer {
				for _, w := range t.antworten[s.nr] {
					a.Verteilung[w]++
				}
				if s.hatRichtig(t, s.nr) {
					a.AllesRichtig++
				}
			}
		}
	}
	return a
}

// gemeinsam ist, was Beamer und Lehrkraft beide sehen.
func (s *Spiel) gemeinsam() ansicht {
	a := ansicht{Phase: s.phase, Titel: s.quiz.Titel, Code: s.Code, Frage: s.frageAnsicht(true),
		Anzahl: len(s.teilnehmer), Fragen: len(s.quiz.Fragen)}
	for _, t := range s.teilnehmer {
		_, geantwortet := t.antworten[s.nr]
		if geantwortet {
			a.Geantwortet++
		}
		a.Teilnehmer = append(a.Teilnehmer, ansichtTeilnehmer{ID: t.ID, Name: t.Name,
			Verbunden: t.verbunden > 0, Geantwortet: geantwortet})
	}
	switch s.phase {
	case phaseSiegerehrung:
		a.Podest = s.podest(s.enthuellt)
	case phaseEnde:
		a.Podest = s.podest(1)
	}
	return a
}

func (s *Spiel) beamerAnsicht() ansicht {
	a := s.gemeinsam()
	if s.phase != phaseWarten {
		a.Teilnehmer = nil // Wer schon geantwortet hat, geht nur die Lehrkraft etwas an
	}
	switch s.phase {
	case phaseZwischenstand:
		liste := s.rangliste()
		a.Rangliste = liste[:min(len(liste), topZwischenstand)]
	case phaseEnde:
		a.Rangliste = s.rangliste()
	}
	return a
}

func (s *Spiel) stand() string {
	return fmt.Sprintf("%s-%s-%d-%d", s.Code, s.phase, s.nr, s.enthuellt)
}

func (s *Spiel) lehrkraftAnsicht() ansicht {
	a := s.gemeinsam()
	a.Stand = s.stand()
	if s.phase == phaseAufloesung && s.nr+1 == len(s.quiz.Fragen) || s.phase == phaseSiegerehrung {
		a.NaechsterPlatz = s.naechsterPlatz()
	}
	if s.phase == phaseZwischenstand || s.phase == phaseEnde {
		a.Rangliste = s.rangliste()
	}
	return a
}

func (s *Spiel) schuelerAnsicht(t *Teilnehmer) ansicht {
	a := ansicht{Phase: s.phase, Titel: s.quiz.Titel, Name: t.Name, Frage: s.frageAnsicht(false),
		Fragen: len(s.quiz.Fragen)}
	switch s.phase {
	case phaseFrage:
		a.Wahl = t.antworten[s.nr]
	case phaseAufloesung:
		a.Wahl = t.antworten[s.nr]
		richtig := s.hatRichtig(t, s.nr)
		a.WarRichtig = &richtig
		a.Plus = s.punkte(t, s.nr)
	case phaseZwischenstand, phaseEnde: // während der Siegerehrung bleibt der Platz geheim
		for _, r := range s.rangliste() {
			if r.id == t.ID {
				a.Ich = &r
			}
		}
	}
	return a
}
