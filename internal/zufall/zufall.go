// Package zufall erzeugt Codes, PINs und Schlüssel.
package zufall

import (
	"crypto/rand"
	"math/big"
	"strings"
)

func Ziffern(anzahl int) string {
	var b strings.Builder
	for range anzahl {
		z, _ := rand.Int(rand.Reader, big.NewInt(10)) // bricht das Programm ab, statt zu scheitern
		b.WriteString(z.String())
	}
	return b.String()
}

func Text() string { return rand.Text() }
