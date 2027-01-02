package quiz

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// Das Textformat von Hand schreiben: Kurzformen, die Lesen zusätzlich versteht.

var ErrKeineFrage = errors.New("in der Datei steht noch keine Frage")

// strichAngleichen macht aus Gedankenstrichen und Aufzählungspunkten ein „-“. Word setzt sie beim Tippen selbst.
func strichAngleichen(zeile string) string {
	for _, strich := range []string{"–", "—", "−", "•"} {
		if rest, ok := strings.CutPrefix(zeile, strich); ok {
			return "-" + rest
		}
	}
	return zeile
}

// codeZaun ist die Zeile, mit der ChatGPT und andere einen Textblock umrahmen. Beim Kopieren kommt sie manchmal mit.
var codeZaun = regexp.MustCompile("^```\\w*$")

// bekannteZeile sagt, ob die Zeile mit einem Zeichen oder Wort des Formats beginnt.
func bekannteZeile(schluessel string) bool {
	switch schluessel {
	case "+", "-", "nummer", "wahr", "falsch", "titel:", "fach:", "klasse:", "thema:", "frage:", "tempo:", "zeit:",
		"schätzen:", "schaetzen:", "toleranz:", "einheit:", "lösung:", "loesung:", "bild:", "paar:", "zeitstrahl:",
		"ton:", "ton auf geräten:", "ton auf geraeten:", "aufdecken:", "erklärung:", "erklaerung:":
		return true
	}
	return false
}

// frageOhneSchluessel erkennt eine neue Frage, vor der „Frage:“ fehlt: die erste Zeile nach einer Leerzeile.
// Auch nummerierte Fragen gehen, solange die Nummer kein Schritt einer Reihenfolge oder eines Zeitstrahls ist.
func frageOhneSchluessel(frage *Frage, zeile, schluessel, wert, nummer string, neuerBlock bool) (string, bool) {
	if frage != nil && !neuerBlock {
		return "", false
	}
	if schluessel == "nummer" {
		if frage != nil && frage.Typ == "" {
			return "", false
		}
		if frage != nil && (frage.Typ == TypReihenfolge || frage.Typ == TypZeitstrahl) {
			if n, _ := strconv.Atoi(nummer); n == len(frage.Antworten)+1 {
				return "", false
			}
		}
		return wert, wert != ""
	}
	if bekannteZeile(schluessel) {
		return "", false
	}
	if _, _, paar := paarTeilen(zeile); paar && frage != nil && (frage.Typ == "" || frage.Typ == TypZuordnen) {
		return "", false // Paare dürfen durch Leerzeilen getrennt sein
	}
	return zeile, true
}

var (
	toleranzZeichen = regexp.MustCompile(`\s*(?:±|\+/-|\+-)\s*`)
	zahlMitEinheit  = regexp.MustCompile(`^([+\-−–]?\d[\d.,\s]*?)\s*([\p{L}%‰°€$£].*)?$`)
)

// schaetzungLesen versteht „330“, „330 m“, „330 ± 20“, „330 m ± 20“ und „330 ± 20 m“.
func schaetzungLesen(text string) (zahl float64, toleranz *float64, einheit string, err error) {
	teile := toleranzZeichen.Split(text, 2)
	for i, teil := range teile {
		m := zahlMitEinheit.FindStringSubmatch(strings.TrimSpace(teil))
		if m == nil {
			m = []string{"", teil, ""} // ZahlLesen nennt den Fehler
		}
		z, err := ZahlLesen(m[1])
		if err != nil {
			return 0, nil, "", err
		}
		if i == 0 {
			zahl = z
		} else {
			toleranz = &z
		}
		if m[2] != "" {
			einheit = m[2]
		}
	}
	return zahl, toleranz, einheit, nil
}
