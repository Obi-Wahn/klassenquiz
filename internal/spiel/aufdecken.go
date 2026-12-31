package spiel

import (
	"math/rand/v2"
)

// „Bild aufdecken“: Das Bild einer Frage wird Teil für Teil sichtbar. Die verdeckten Teile
// schwärzt der Server, sonst ließe sich das ganze Bild auf dem Gerät einfach öffnen.
const (
	AufdeckRaster = 4 // 4 mal 4 Teile
	AufdeckTeile  = AufdeckRaster * AufdeckRaster
)

// aufdeckenBeginnen gehört zum Anfang jeder Frage: Ein Teil ist gleich zu sehen.
func (s *Spiel) aufdeckenBeginnen() {
	s.Aufgedeckt, s.Angehalten, s.teilfolge = 1, false, rand.Perm(AufdeckTeile)
}

func (s *Spiel) Aufdecken() {
	if s.Phase == PhaseFrage && s.Frage().Aufdecken != 0 {
		s.Aufgedeckt = min(s.Aufgedeckt+1, AufdeckTeile)
	}
}

// Sichtbar sind die offenen Teile des aktuellen Bilds, nil heißt: das ganze Bild.
func (s *Spiel) Sichtbar() []int {
	if s.Frage().Aufdecken == 0 || s.Phase != PhaseFrage || s.Aufgedeckt >= AufdeckTeile {
		return nil
	}
	return s.teilfolge[:s.Aufgedeckt]
}
