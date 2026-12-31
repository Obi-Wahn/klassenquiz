package spiel

import (
	"fmt"
)

const MaxZentraleName = 30 // wie in der Kinderliste der Zentrale

type Klasse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Konto ist die Lehrkraft, die aus der Schulapp-Zentrale kommt.
type Konto struct {
	Name  string `json:"name"`
	Admin bool   `json:"admin,omitempty"`
}

// KindBeitreten nimmt ein Kind mit dem Namen aus der Kinderliste auf.
func (s *Spiel) KindBeitreten(id, kindName, token string) (*Teilnehmer, error) {
	name := kindName
	for nr := 2; s.nameVergeben(name); nr++ {
		name = fmt.Sprint(kindName, " ", nr)
	}
	// Etwas Platz für die Nummer hinter einem doppelten Namen
	t, err := s.aufnehmen(name, MaxZentraleName+4)
	if err == nil {
		t.Token, t.Kind = token, id
	}
	return t, err
}
