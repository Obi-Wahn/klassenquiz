package quiz

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Lesen liest das Textformat:
//
//	Titel: Hauptstädte
//	Fach: Erdkunde
//	Klasse: 5, 6
//	Zeit: 30
//	Tempo: aus
//
//	Frage: Wie heißt die Hauptstadt von Frankreich?
//	+ Paris
//	- Lyon
//	Erklärung: Dort sitzt auch die Regierung.
//
//	Frage: Rom liegt in Italien.
//	Wahr
//
//	Frage: Wie hoch ist der Eiffelturm?
//	Schätzen: 330
//	Toleranz: 20
//	Einheit: m
//
//	Frage: Welches Bauwerk ist das?
//	Bild: turm.jpg
//	Lösung: Eiffelturm
//
//	Frage: Ordne nach der Zeit.
//	1. Mittelalter
//	2. Neuzeit
//
//	Frage: Was gehört zusammen?
//	Paar: Frankreich = Paris
//	Paar: Italien = Rom
//
//	Frage: Ordne die Ereignisse auf dem Zeitstrahl.
//	Zeitstrahl: mit Jahreszahlen
//	1. 1492 = Kolumbus erreicht Amerika
//	2. 1517 = Luther veröffentlicht seine Thesen
//
// Mit „Zeitstrahl: nur Ereignisse“ sind die Zeitangaben freiwillig und erst mit der Lösung zu sehen.
// Bei jeder Frage geht „Ton: lied.mp3“, dazu „Ton auf Geräten: ja“. „Aufdecken: 5“ zeigt
// ein Bild stückweise, alle 5 Sekunden ein Teil („Aufdecken: von Hand“: nur auf Knopfdruck).
//
// „Erklärung:“ ist bei jeder Frage freiwillig und erscheint erst mit der Lösung.
// „Zeit:“ geht auch bei einer einzelnen Frage, dort auch „Zeit: ohne“.
// „+“ steht vor richtigen, „-“ vor falschen Antworten. Zeilen mit „#“ sind Notizen.
//
// Kürzer geht es auch, siehe kurzformen.go: „Frage:“ darf nach einer Leerzeile fehlen, „Paar:“ immer,
// und „Schätzen: 330 m ± 20“ nennt Einheit und Toleranz gleich mit.
func Lesen(roh []byte) (*Quiz, error) { return FragenLesen(roh, false) }

// FragenLesen erlaubt im Fragenpool zusätzlich „Fach:“, „Klasse:“ und „Thema:“ unter jeder Frage.
func FragenLesen(roh []byte, imPool bool) (*Quiz, error) {
	roh = bytes.TrimPrefix(roh, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(roh) {
		return nil, errors.New("die Datei bitte mit der Kodierung UTF-8 speichern")
	}
	q := &Quiz{}
	var frage *Frage
	var notizen []string
	anfang := 0
	nachLeerzeile := true // steht vor dieser Zeile eine Leerzeile? Notizen dazwischen zählen nicht
	abschliessen := func() error {
		if frage == nil {
			return nil
		}
		if err := frage.pruefen(); err != nil {
			return fmt.Errorf("Zeile %d: %w", anfang, err)
		}
		q.Fragen = append(q.Fragen, *frage)
		frage = nil
		return nil
	}
	for i, zeile := range strings.Split(string(roh), "\n") {
		nr := i + 1
		fehler := func(text string, werte ...any) error {
			return fmt.Errorf("Zeile %d: "+text, append([]any{nr}, werte...)...)
		}
		zeile = strings.TrimSpace(zeile)
		if zeile == "" {
			nachLeerzeile = true
			continue
		}
		if codeZaun.MatchString(zeile) {
			continue
		}
		if zeile[0] == '#' {
			notizen = append(notizen, zeile)
			continue
		}
		neuerBlock := nachLeerzeile
		nachLeerzeile = false
		zeile = strichAngleichen(zeile)
		schluessel, wert, nummer := strings.ToLower(zeile), "", ""
		if zeile[0] == '+' || zeile[0] == '-' {
			schluessel, wert = zeile[:1], strings.TrimSpace(zeile[1:])
		} else if m := nummernZeile.FindStringSubmatch(zeile); m != nil {
			schluessel, wert, nummer = "nummer", m[2], m[1]
		} else if vorn, hinten, ok := strings.Cut(zeile, ":"); ok {
			schluessel, wert = strings.ToLower(strings.TrimSpace(vorn))+":", strings.TrimSpace(hinten)
		}
		if text, ok := frageOhneSchluessel(frage, zeile, schluessel, wert, nummer, neuerBlock); ok {
			schluessel, wert = "frage:", text
		} else if _, _, paar := paarTeilen(zeile); paar && frage != nil && !bekannteZeile(schluessel) && (frage.Typ == "" || frage.Typ == TypZuordnen) {
			schluessel, wert = "paar:", zeile
		}
		switch schluessel {
		case "titel:":
			q.Titel = wert
			q.Notizen, notizen = append(q.Notizen, notizen...), nil
			continue
		case "fach:", "klasse:":
			if frage != nil && imPool {
				break // siehe unten
			}
			if frage != nil {
				return nil, fehler("„Fach:“ und „Klasse:“ stehen oben vor der ersten Frage")
			}
			if schluessel == "fach:" {
				q.Fach = Einzeilig(wert)
			} else {
				q.Klasse = KlasseSaeubern(wert)
			}
			q.Notizen, notizen = append(q.Notizen, notizen...), nil
			continue
		case "frage:":
			if err := abschliessen(); err != nil {
				return nil, err
			}
			if wert == "" {
				return nil, fehler("Hier fehlt der Text der Frage")
			}
			frage, anfang = &Frage{Text: wert, Notizen: notizen}, nr
			notizen = nil
			continue
		case "tempo:":
			if frage != nil {
				return nil, fehler("„Tempo:“ gilt für das ganze Quiz und steht vor der ersten Frage")
			}
			an := strings.EqualFold(wert, "an")
			if !an && !strings.EqualFold(wert, "aus") {
				return nil, fehler("Bei „Tempo:“ steht „an“ oder „aus“")
			}
			q.OhneTempo = !an
			q.Notizen, notizen = append(q.Notizen, notizen...), nil
			continue
		case "zeit:":
			zeit, err := zeitLesen(wert)
			if err != nil {
				return nil, fehler("%w", err)
			}
			if frage == nil {
				q.Zeit = max(zeit, 0)
				q.Notizen, notizen = append(q.Notizen, notizen...), nil
			} else {
				frage.Zeit = zeit
				frage.Notizen, notizen = append(frage.Notizen, notizen...), nil
			}
			continue
		}
		if frage == nil {
			return nil, fehler("Hier wird „Titel:“ oder „Frage:“ erwartet")
		}
		frage.Notizen, notizen = append(frage.Notizen, notizen...), nil
		// Jede Frage hat genau eine Art von Antworten
		schonAntworten := fehler("Diese Frage hat schon Antworten")
		switch schluessel {
		case "+", "-":
			if frage.Typ != "" && frage.Typ != TypAuswahl {
				return nil, schonAntworten
			}
			if wert == "" {
				return nil, fehler("Hier fehlt der Text der Antwort")
			}
			if len(frage.Antworten) == maxAntworten {
				return nil, fehler("Mehr als %d Antworten gehen nicht", maxAntworten)
			}
			frage.Typ = TypAuswahl
			if schluessel == "+" {
				frage.Richtig = append(frage.Richtig, len(frage.Antworten))
			}
			frage.Antworten = append(frage.Antworten, wert)
		case "wahr", "falsch":
			if frage.Typ != "" {
				return nil, schonAntworten
			}
			wahrFalsch(frage, schluessel == "wahr")
		case "schätzen:", "schaetzen:":
			if frage.Typ != "" {
				return nil, schonAntworten
			}
			zahl, toleranz, einheit, err := schaetzungLesen(wert)
			if err != nil {
				return nil, fehler("%w", err)
			}
			frage.Typ, frage.Zahl = TypSchaetzen, zahl
			if toleranz != nil {
				frage.Toleranz = toleranz
			}
			if einheit != "" {
				frage.Einheit = einheit
			}
		case "toleranz:":
			zahl, err := ZahlLesen(wert)
			if err != nil {
				return nil, fehler("%w", err)
			}
			frage.Toleranz = &zahl
		case "einheit:":
			frage.Einheit = wert
		case "lösung:", "loesung:":
			if frage.Typ != "" && frage.Typ != TypText {
				return nil, schonAntworten
			}
			if wert == "" {
				return nil, fehler("Hier fehlt die Lösung")
			}
			frage.Typ = TypText
			frage.Loesungen = append(frage.Loesungen, wert)
		case "fach:":
			frage.Fach = Einzeilig(wert)
		case "klasse:":
			frage.Klasse = KlasseSaeubern(wert)
		case "thema:":
			if !imPool {
				return nil, fehler("„Thema:“ gibt es nur im Fragenpool")
			}
			frage.Thema = Einzeilig(wert)
		case "erklärung:", "erklaerung:":
			if wert == "" {
				return nil, fehler("Hier fehlt der Text der Erklärung")
			}
			frage.Erklaerung = strings.TrimSpace(frage.Erklaerung + " " + Einzeilig(wert))
		case "bild:":
			if wert == "" {
				return nil, fehler("Hier fehlt der Name der Bilddatei")
			}
			frage.Bild = wert
		case "nummer":
			if frage.Typ != "" && frage.Typ != TypReihenfolge && frage.Typ != TypZeitstrahl {
				return nil, schonAntworten
			}
			if wert == "" {
				return nil, fehler("Hier fehlt der Text hinter der Nummer")
			}
			if n, _ := strconv.Atoi(nummer); n != len(frage.Antworten)+1 {
				return nil, fehler("Hier wird die Nummer %d erwartet", len(frage.Antworten)+1)
			}
			if frage.Typ == TypZeitstrahl {
				zeit, ereignis := ereignisTeilen(wert)
				if ereignis == "" {
					return nil, fehler("Hier fehlt das Ereignis")
				}
				frage.Links, frage.Antworten = append(frage.Links, zeit), append(frage.Antworten, ereignis)
				continue
			}
			frage.Typ = TypReihenfolge
			frage.Antworten = append(frage.Antworten, wert)
		case "zeitstrahl:":
			if frage.Typ == TypReihenfolge {
				return nil, fehler("„Zeitstrahl:“ steht vor den nummerierten Ereignissen")
			}
			if frage.Typ != "" {
				return nil, schonAntworten
			}
			zeigen, err := zeitstrahlLesen(wert)
			if err != nil {
				return nil, fehler("%w", err)
			}
			frage.Typ, frage.ZeitenZeigen = TypZeitstrahl, zeigen
		case "paar:":
			if frage.Typ != "" && frage.Typ != TypZuordnen {
				return nil, schonAntworten
			}
			links, rechts, ok := paarTeilen(wert)
			if !ok {
				return nil, fehler("Ein Paar sieht so aus: „Paar: Frankreich = Paris“")
			}
			frage.Typ = TypZuordnen
			frage.Links, frage.Antworten = append(frage.Links, links), append(frage.Antworten, rechts)
		case "ton:":
			if wert == "" {
				return nil, fehler("Hier fehlt der Name der Tondatei")
			}
			frage.Ton = wert
		case "ton auf geräten:", "ton auf geraeten:":
			switch strings.ToLower(wert) {
			case "ja", "nein":
				frage.TonGeraete = strings.EqualFold(wert, "ja")
			default:
				return nil, fehler("Hier geht nur „ja“ oder „nein“")
			}
		case "aufdecken:":
			n, err := aufdeckenLesen(wert)
			if err != nil {
				return nil, fehler("%w", err)
			}
			frage.Aufdecken = n
		default:
			return nil, fehler("Antworten beginnen mit + (richtig) oder - (falsch), vor einer neuen Frage steht eine Leerzeile")
		}
	}
	if frage != nil {
		frage.Notizen = append(frage.Notizen, notizen...)
	}
	if err := abschliessen(); err != nil {
		return nil, err
	}
	if len(q.Fragen) == 0 {
		q.Notizen = append(q.Notizen, notizen...)
		return q, ErrKeineFrage
	}
	return q, nil
}
