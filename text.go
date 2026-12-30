package main

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// Das Textformat von Hand schreiben: Kurzformen für quizLesen und die Textansicht im Editor.

var errKeineFrage = errors.New("in der Datei steht noch keine Frage")

// strichAngleichen macht aus Gedankenstrichen und Aufzählungspunkten ein „-“. Word setzt sie beim Tippen selbst.
func strichAngleichen(zeile string) string {
	for _, strich := range []string{"–", "—", "−", "•"} {
		if rest, ok := strings.CutPrefix(zeile, strich); ok {
			return "-" + rest
		}
	}
	return zeile
}

// bekannteZeile sagt, ob die Zeile mit einem Zeichen oder Wort des Formats beginnt.
func bekannteZeile(schluessel string) bool {
	switch schluessel {
	case "+", "-", "nummer", "wahr", "falsch", "titel:", "fach:", "klasse:", "thema:", "frage:", "tempo:", "zeit:",
		"schätzen:", "schaetzen:", "toleranz:", "einheit:", "lösung:", "loesung:", "bild:", "paar:",
		"ton:", "ton auf geräten:", "ton auf geraeten:", "aufdecken:":
		return true
	}
	return false
}

// frageOhneSchluessel erkennt eine neue Frage, vor der „Frage:“ fehlt: die erste Zeile nach einer Leerzeile.
// Auch nummerierte Fragen gehen, solange die Nummer kein Schritt einer Reihenfolge ist.
func frageOhneSchluessel(frage *Frage, zeile, schluessel, wert, nummer string, neuerBlock bool) (string, bool) {
	if frage != nil && !neuerBlock {
		return "", false
	}
	if schluessel == "nummer" {
		if frage != nil && frage.Typ == "" {
			return "", false
		}
		if frage != nil && frage.Typ == typReihenfolge {
			if n, _ := strconv.Atoi(nummer); n == len(frage.Antworten)+1 {
				return "", false
			}
		}
		return wert, wert != ""
	}
	if bekannteZeile(schluessel) {
		return "", false
	}
	if _, _, paar := paarTeilen(zeile); paar && frage != nil && (frage.Typ == "" || frage.Typ == typZuordnen) {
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
			m = []string{"", teil, ""} // zahlLesen nennt den Fehler
		}
		z, err := zahlLesen(m[1])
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

// alsText und ausText rechnen zwischen Feldern und Text um. Gespeichert wird dabei nichts.
func (s *Server) alsText(w http.ResponseWriter, r *http.Request) {
	var ein quizEingabe
	if !lesen(w, r, &ein) {
		return
	}
	q, nr, err := s.quizAus(&ein, false)
	if err != nil {
		inhalt := map[string]any{"fehler": err.Error()}
		if nr >= 0 {
			inhalt["frage"] = nr
		}
		antworten(w, http.StatusUnprocessableEntity, inhalt)
		return
	}
	antworten(w, http.StatusOK, map[string]string{"text": string(quizSchreiben(q))})
}

func (s *Server) ausText(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Text string }
	if !lesen(w, r, &ein) {
		return
	}
	q, err := quizLesen([]byte(ein.Text))
	if err != nil && !errors.Is(err, errKeineFrage) { // ohne Fragen lässt sich noch weiterarbeiten
		ablehnen(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	hinweise := []string{}
	for i := range q.Fragen {
		if err := dateienFehlen(s.quizOrdner, &q.Fragen[i]); err != nil {
			hinweise = append(hinweise, fmt.Sprintf("Frage %d: %v.", i+1, err))
		}
	}
	antworten(w, http.StatusOK, map[string]any{"quiz": quizEingabeAus(q), "hinweise": hinweise})
}
