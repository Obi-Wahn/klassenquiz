package quiz

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	ZahlMuster    = regexp.MustCompile(`^[+-]?\d+([.,]\d+)?$`)
	TausendMuster = regexp.MustCompile(`^[+-]?\d{1,3}(\.\d{3})+(,\d+)?$`)
)

// ZahlLesen versteht deutsche Schreibweisen: 1.234,5 und 1 234,5, aber auch 3.14.
// 3.141 ist wie im Deutschen üblich dreitausendeinhunderteinundvierzig.
func ZahlLesen(text string) (float64, error) {
	text = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return -1
		case r == '−' || r == '–':
			return '-'
		}
		return r
	}, text)
	if TausendMuster.MatchString(text) {
		text = strings.ReplaceAll(text, ".", "")
	}
	if len(text) > 20 || !ZahlMuster.MatchString(text) {
		return 0, errors.New("Bitte eine Zahl eingeben, zum Beispiel 42 oder 3,5.")
	}
	return strconv.ParseFloat(strings.Replace(text, ",", ".", 1), 64)
}

// ZahlText schreibt eine Zahl mit Komma und ab 10.000 mit Tausenderpunkten (Jahreszahlen bleiben ohne).
func ZahlText(z float64) string {
	ganz, rest, _ := strings.Cut(strconv.FormatFloat(math.Abs(z), 'f', -1, 64), ".")
	// 1234,567 ohne Punkte ist eindeutig, 1234 auch
	if len(ganz) > 4 {
		for i := len(ganz) - 3; i > 0; i -= 3 {
			ganz = ganz[:i] + "." + ganz[i:]
		}
	}
	if rest != "" {
		ganz += "," + rest
	}
	if z < 0 {
		ganz = "-" + ganz
	}
	return ganz
}
