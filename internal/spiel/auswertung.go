package spiel

import (
	"bytes"
	"cmp"
	"encoding/csv"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"klassenquiz/internal/quiz"
)

// Die Auswertung zeigt der Lehrkraft am Ende, welche Fragen schwer waren. Sie enthält keine Namen
// und wird nie auf dem Rechner abgelegt: Die Datei entsteht erst beim Herunterladen.

// frageAuswertung ist das Ergebnis der Klasse bei einer Frage.
type frageAuswertung struct {
	Nr          int    `json:"nr"` // ab 0
	Text        string `json:"text"`
	Loesung     string `json:"loesung"`
	Geantwortet int    `json:"geantwortet"`
	Ohne        int    `json:"ohne"` // Kinder ohne Antwort
	Richtig     int    `json:"richtig"`
	// Schätzfrage ohne Toleranz: Der nächste Tipp gewinnt, „richtig“ sagt dann nichts über die Klasse.
	NurSchaetzung bool   `json:"nurSchaetzung,omitempty"`
	Mitte         string `json:"mitte,omitempty"` // mittlere Schätzung (Median)
	Fehler        string `json:"fehler,omitempty"`
	FehlerAnzahl  int    `json:"fehlerAnzahl,omitempty"`
}

// Eine falsche Antwort steht erst in der Auswertung, wenn mehrere sie gaben. Was nur ein
// Kind eingetippt hat, könnte es verraten.
const fehlerAb = 2

// antwortText ist eine Antwort in Worten. Neue Fragearten bekommen hier ihren eigenen Fall.
func antwortText(f *quiz.Frage, a abgabe) string {
	switch f.Typ {
	case quiz.TypSchaetzen:
		return quiz.ZahlText(a.zahl)
	case quiz.TypText:
		return a.text
	}
	return auswahlText(f, a.wahl)
}

// loesungText ist die richtige Antwort in Worten, passend zu antwortText.
func loesungText(f *quiz.Frage) string {
	switch f.Typ {
	case quiz.TypSchaetzen:
		return quiz.ZahlText(f.Zahl)
	case quiz.TypText:
		return f.Loesungen[0]
	}
	return auswahlText(f, f.Richtig)
}

func auswahlText(f *quiz.Frage, wahl []int) string {
	var texte []string
	for _, w := range wahl {
		if w >= 0 && w < len(f.Antworten) {
			texte = append(texte, f.Antworten[w])
		}
	}
	return strings.Join(texte, " + ")
}

// fehlende sind die nicht gewählten richtigen Antworten, wenn sonst alles stimmt. Leer: Es ist etwas Falsches dabei.
func fehlende(f *quiz.Frage, wahl []int) string {
	if f.Typ != quiz.TypAuswahl || len(wahl) == 0 || slices.ContainsFunc(wahl, func(w int) bool { return !slices.Contains(f.Richtig, w) }) {
		return ""
	}
	return auswahlText(f, slices.DeleteFunc(slices.Clone(f.Richtig), func(r int) bool { return slices.Contains(wahl, r) }))
}

// Auswertung fasst alle schon aufgelösten Fragen in der Reihenfolge des Quiz zusammen.
func (s *Spiel) Auswertung() []frageAuswertung {
	liste := make([]frageAuswertung, 0, s.gewertet())
	for nr := range s.gewertet() {
		f := &s.Quiz.Fragen[nr]
		w := frageAuswertung{Nr: nr, Text: f.Text, Loesung: loesungText(f),
			NurSchaetzung: f.Typ == quiz.TypSchaetzen && f.Toleranz == nil}
		if f.ZumOrdnen() {
			w.Loesung = s.ordnungText(nr, nil)
		}
		var tipps []float64
		falsch := map[string]int{}
		wortlaut := map[string]string{} // wie es zuerst jemand schrieb
		for _, t := range s.Teilnehmer {
			a, da := t.antworten[nr]
			if !da {
				w.Ohne++
				continue
			}
			w.Geantwortet++
			if f.Typ == quiz.TypSchaetzen {
				tipps = append(tipps, a.zahl)
			}
			if s.hatRichtig(t, nr) {
				w.Richtig++
				continue
			}
			text := antwortText(f, a)
			if f.ZumOrdnen() {
				text = s.ordnungText(nr, &a)
			} else if fehlt := fehlende(f, a.wahl); fehlt != "" {
				text = "unvollständig, nur " + text + " (" + fehlt + " fehlt)"
			}
			schluessel := text
			if f.Typ == quiz.TypText {
				schluessel = vereinfacht(text)
			}
			if falsch[schluessel] == 0 {
				wortlaut[schluessel] = text
			}
			falsch[schluessel]++
		}
		if len(tipps) > 0 {
			w.Mitte = quiz.ZahlText(runden(median(tipps)))
		}
		// Bei Schätzfragen sagt die Mitte mehr, bei Wahr/Falsch gibt es nur einen Fehler
		if f.Typ != quiz.TypSchaetzen && f.Typ != quiz.TypWahrFalsch {
			for k, n := range falsch {
				if n >= fehlerAb && (n > w.FehlerAnzahl || n == w.FehlerAnzahl && wortlaut[k] < w.Fehler) {
					w.Fehler, w.FehlerAnzahl = wortlaut[k], n
				}
			}
		}
		if w.NurSchaetzung {
			w.Richtig = 0
		}
		liste = append(liste, w)
	}
	return liste
}

func median(werte []float64) float64 {
	werte = slices.Clone(werte)
	slices.Sort(werte)
	m := len(werte) / 2
	if len(werte)%2 == 0 {
		return (werte[m-1] + werte[m]) / 2
	}
	return werte[m]
}

func (w frageAuswertung) quote() float64 { return float64(w.Richtig) / float64(max(1, w.Geantwortet)) }

// schwerZuerst ordnet nach dem Anteil richtiger Antworten. Fragen ohne diesen Anteil stehen am Ende.
func schwerZuerst(liste []frageAuswertung) []frageAuswertung {
	ohneQuote := func(w frageAuswertung) int {
		if w.NurSchaetzung || w.Geantwortet == 0 {
			return 1
		}
		return 0
	}
	liste = slices.Clone(liste)
	slices.SortStableFunc(liste, func(a, b frageAuswertung) int {
		return cmp.Or(cmp.Compare(ohneQuote(a), ohneQuote(b)), cmp.Compare(a.quote(), b.quote()))
	})
	return liste
}

// AlsTabelle baut eine CSV-Datei, die ein deutsches Excel mit Doppelklick richtig öffnet.
func AlsTabelle(liste []frageAuswertung) []byte {
	var b bytes.Buffer
	b.WriteString("\ufeff") // sonst zeigt Excel Umlaute falsch
	c := csv.NewWriter(&b)
	c.Comma, c.UseCRLF = ';', true
	c.Write([]string{"Nr.", "Frage", "Richtige Antwort", "Geantwortet", "Ohne Antwort", "Richtig", "Richtig in %",
		"Häufigster Fehler", "Anzahl", "Mittlere Schätzung"})
	for _, w := range liste {
		richtig, prozent, anzahl := "", "", ""
		if !w.NurSchaetzung && w.Geantwortet > 0 {
			richtig, prozent = strconv.Itoa(w.Richtig), fmt.Sprintf("%.0f", 100*w.quote())
		}
		if w.FehlerAnzahl > 0 {
			anzahl = strconv.Itoa(w.FehlerAnzahl)
		}
		c.Write([]string{strconv.Itoa(w.Nr + 1), zelle(w.Text), zelle(w.Loesung), strconv.Itoa(w.Geantwortet),
			strconv.Itoa(w.Ohne), richtig, prozent, zelle(w.Fehler), anzahl, zelle(w.Mitte)})
	}
	c.Flush()
	return b.Bytes()
}

// zelle verhindert, dass die Tabellenkalkulation einen eingetippten Text als Formel ausführt.
func zelle(text string) string {
	if text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) && !quiz.ZahlMuster.MatchString(text) && !quiz.TausendMuster.MatchString(text) {
		return "'" + text
	}
	return text
}
