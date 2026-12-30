package main

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	zahlMuster    = regexp.MustCompile(`^[+-]?\d+([.,]\d+)?$`)
	tausendMuster = regexp.MustCompile(`^[+-]?\d{1,3}(\.\d{3})+(,\d+)?$`)
)

// zahlLesen versteht deutsche Schreibweisen: 1.234,5 und 1 234,5, aber auch 3.14.
// 3.141 ist wie im Deutschen üblich dreitausendeinhunderteinundvierzig.
func zahlLesen(text string) (float64, error) {
	text = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return -1
		case r == '−' || r == '–':
			return '-'
		}
		return r
	}, text)
	if tausendMuster.MatchString(text) {
		text = strings.ReplaceAll(text, ".", "")
	}
	if len(text) > 20 || !zahlMuster.MatchString(text) {
		return 0, errors.New("Bitte eine Zahl eingeben, zum Beispiel 42 oder 3,5.")
	}
	return strconv.ParseFloat(strings.Replace(text, ",", ".", 1), 64)
}

// zahlText schreibt eine Zahl mit Komma und ab 10.000 mit Tausenderpunkten (Jahreszahlen bleiben ohne).
func zahlText(z float64) string {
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

// hoechstens vergleicht mit etwas Luft: 0,1 + 0,2 ist im Rechner nicht genau 0,3.
func hoechstens(a, b float64) bool {
	return a <= b+1e-9*max(math.Abs(a), math.Abs(b))
}

// runden entfernt Rechenreste wie 0,30000000000000004.
func runden(z float64) float64 {
	r, _ := strconv.ParseFloat(strconv.FormatFloat(z, 'g', 14, 64), 64)
	return r
}
