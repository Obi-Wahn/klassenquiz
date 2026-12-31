package spiel

import (
	"errors"
	"slices"
	"strings"

	"klassenquiz/internal/quiz"
)

// Hat ein Gerät seine Kennung verloren (anderer Browser, Privatmodus, Leih-iPad), gibt es den Namen
// schon. Name und Code kennt aber die ganze Klasse. Darum bestätigt die Lehrkraft, wer zurückkommt.

type rueckkehr struct {
	nr         int
	teilnehmer int // ID
	token      string
}

type ansichtRueckkehr struct {
	Nr        int    `json:"nr"`
	Name      string `json:"name"`
	Verbunden bool   `json:"verbunden"` // spielt noch auf einem anderen Gerät mit
}

var ErrNameVergeben = errors.New("Diesen Namen hat schon jemand. Nimm bitte einen anderen.")

func (s *Spiel) nachID(id int) *Teilnehmer {
	for _, t := range s.Teilnehmer {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// RueckkehrAnfragen merkt vor, dass jemand mit diesem Namen weiterspielen will.
func (s *Spiel) RueckkehrAnfragen(name, token string) error {
	name = quiz.NameSaeubern(name)
	i := slices.IndexFunc(s.Teilnehmer, func(t *Teilnehmer) bool { return strings.EqualFold(t.Name, name) })
	if i < 0 {
		return errors.New("Mit diesem Namen spielt niemand mit. Tippe auf „Mitmachen“.")
	}
	t := s.Teilnehmer[i]
	if t.Kind != "" {
		return errors.New("Dieser Name kommt aus der Schulapp-Zentrale. Öffne das Klassenquiz dort noch einmal.")
	}
	if slices.ContainsFunc(s.rueckkehrer, func(r rueckkehr) bool { return r.teilnehmer == t.ID }) {
		return errors.New("Für diesen Namen fragt gerade schon jemand. Melde dich bei deiner Lehrkraft.")
	}
	s.RueckkehrZurueckziehen(token)
	s.letzteRueckkehr++
	s.rueckkehrer = append(s.rueckkehrer, rueckkehr{s.letzteRueckkehr, t.ID, token})
	return nil
}

func (s *Spiel) RueckkehrZurueckziehen(token string) {
	s.rueckkehrer = slices.DeleteFunc(s.rueckkehrer, func(r rueckkehr) bool { return r.token == token })
}

// RueckkehrName ist der Name, mit dem dieses Gerät weiterspielen möchte, sonst leer.
func (s *Spiel) RueckkehrName(token string) string {
	for _, r := range s.rueckkehrer {
		if t := s.nachID(r.teilnehmer); t != nil && r.token == token {
			return t.Name
		}
	}
	return ""
}

// RueckkehrEntscheiden gibt dem neuen Gerät Name, Antworten und Punkte. Das alte ist damit abgemeldet.
func (s *Spiel) RueckkehrEntscheiden(nr int, ja bool) {
	i := slices.IndexFunc(s.rueckkehrer, func(r rueckkehr) bool { return r.nr == nr })
	if i < 0 {
		return
	}
	r := s.rueckkehrer[i]
	s.rueckkehrer = slices.Delete(s.rueckkehrer, i, i+1)
	// Ist das Gerät inzwischen mit einem anderen Namen dabei, bleibt es dabei
	if t := s.nachID(r.teilnehmer); ja && t != nil && s.NachToken(r.token) == nil {
		t.Token = r.token
	}
}

func (s *Spiel) rueckkehrAnsicht() []ansichtRueckkehr {
	var liste []ansichtRueckkehr
	for _, r := range s.rueckkehrer {
		if t := s.nachID(r.teilnehmer); t != nil {
			liste = append(liste, ansichtRueckkehr{r.nr, t.Name, t.Verbunden > 0})
		}
	}
	return liste
}
