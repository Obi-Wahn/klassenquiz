package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

//go:embed beispiele
var beispiele embed.FS

const (
	typAuswahl    = "auswahl"
	typWahrFalsch = "wahr-falsch"
	typSchaetzen  = "schaetzen"
	typText       = "text"
	maxAntworten  = 6
	bilderOrdner  = "bilder" // im Quiz-Ordner
)

type Frage struct {
	Typ       string
	Text      string
	Bild      string // Dateiname im Ordner bilder, sonst leer
	Antworten []string
	Richtig   []int // aufsteigend, ab 0

	// Schätzfrage. Ohne Toleranz bekommt den Punkt, wer am nächsten dran ist.
	Zahl     float64
	Toleranz *float64
	Einheit  string

	Links []string // Zuordnen: linke Seite, Antworten ist die rechte

	Ton        string // Dateiname im Ordner toene, sonst leer
	TonGeraete bool   // auch auf den Schülergeräten abspielbar
	Aufdecken  int    // Bild stückweise zeigen: Sekunden je Teil, aufdeckVonHand oder 0

	Loesungen []string // eingetippte Antwort: alles, was als richtig gilt
	Zeit      int      // Zeitlimit in Sekunden, 0: wie beim Quiz, ohneZeitlimit: keins
	Zuordnung          // nur im Fragenpool
	Notizen   []string // Zeilen mit #, damit der Editor sie nicht verliert
}

// Zuordnung hilft, eine Frage im Fragenpool wiederzufinden. Beim Quiz stehen Fach und Klasse im Kopf.
type Zuordnung struct {
	Fach   string `json:"fach"`
	Klasse string `json:"klasse"` // mehrere mit Komma
	Thema  string `json:"thema"`
}

type Quiz struct {
	Titel   string
	Fach    string // freiwillig
	Klasse  string // freiwillig, mehrere mit Komma
	Notizen []string
	Zeit    int // Zeitlimit für alle Fragen in Sekunden, 0: keins
	// Schnelle richtige Antworten bringen keine zusätzlichen Punkte
	OhneTempo bool
	Fragen    []Frage
}

func wahrFalsch(f *Frage, wahr bool) {
	f.Typ, f.Antworten, f.Richtig = typWahrFalsch, []string{"Wahr", "Falsch"}, []int{1}
	if wahr {
		f.Richtig = []int{0}
	}
}

// pruefen gilt für Textdateien und für den Editor.
func (f *Frage) pruefen() error {
	if f.Typ != typSchaetzen && (f.Toleranz != nil || f.Einheit != "") {
		return errors.New("„Toleranz:“ und „Einheit:“ gehören zu einer Schätzfrage mit „Schätzen:“")
	}
	if f.Bild != "" && !dateinameGueltig(f.Bild) {
		return fmt.Errorf("Bei „Bild:“ steht nur der Name einer Datei aus dem Ordner %s", bilderOrdner)
	}
	if f.Ton != "" && !dateinameGueltig(f.Ton) {
		return fmt.Errorf("Bei „Ton:“ steht nur der Name einer Datei aus dem Ordner %s", tonOrdner)
	}
	if f.TonGeraete && f.Ton == "" {
		return errors.New("„Ton auf Geräten:“ geht nur zusammen mit „Ton:“")
	}
	switch f.Typ {
	case "":
		return errors.New("Zu dieser Frage fehlen die Antworten")
	case typAuswahl:
		if len(f.Antworten) < 2 {
			return errors.New("Diese Frage braucht mindestens zwei Antworten")
		}
		if len(f.Richtig) == 0 {
			return errors.New("Bei dieser Frage ist keine Antwort mit + als richtig markiert")
		}
	case typSchaetzen:
		if f.Toleranz != nil && *f.Toleranz < 0 {
			return errors.New("Die Toleranz darf nicht negativ sein")
		}
	case typReihenfolge, typZuordnen:
		if err := f.ordnenPruefen(); err != nil {
			return err
		}
	}
	return f.aufdeckenPruefen()
}

func dateinameGueltig(name string) bool {
	return !strings.HasPrefix(name, ".") && !strings.ContainsAny(name, `/\:`) && filepath.IsLocal(name)
}

// quizLesen liest das Textformat:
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
// Bei jeder Frage geht „Ton: lied.mp3“, dazu „Ton auf Geräten: ja“. „Aufdecken: 5“ zeigt
// ein Bild stückweise, alle 5 Sekunden ein Teil („Aufdecken: von Hand“: nur auf Knopfdruck).
//
// „Zeit:“ geht auch bei einer einzelnen Frage, dort auch „Zeit: ohne“.
// „+“ steht vor richtigen, „-“ vor falschen Antworten. Zeilen mit „#“ sind Notizen.
//
// Kürzer geht es auch, siehe text.go: „Frage:“ darf nach einer Leerzeile fehlen, „Paar:“ immer,
// und „Schätzen: 330 m ± 20“ nennt Einheit und Toleranz gleich mit.
func quizLesen(roh []byte) (*Quiz, error) { return fragenLesen(roh, false) }

// fragenLesen erlaubt im Fragenpool zusätzlich „Fach:“, „Klasse:“ und „Thema:“ unter jeder Frage.
func fragenLesen(roh []byte, imPool bool) (*Quiz, error) {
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
		} else if _, _, paar := paarTeilen(zeile); paar && frage != nil && !bekannteZeile(schluessel) && (frage.Typ == "" || frage.Typ == typZuordnen) {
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
				q.Fach = einzeilig(wert)
			} else {
				q.Klasse = klasseSaeubern(wert)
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
			if frage.Typ != "" && frage.Typ != typAuswahl {
				return nil, schonAntworten
			}
			if wert == "" {
				return nil, fehler("Hier fehlt der Text der Antwort")
			}
			if len(frage.Antworten) == maxAntworten {
				return nil, fehler("Mehr als %d Antworten gehen nicht", maxAntworten)
			}
			frage.Typ = typAuswahl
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
			frage.Typ, frage.Zahl = typSchaetzen, zahl
			if toleranz != nil {
				frage.Toleranz = toleranz
			}
			if einheit != "" {
				frage.Einheit = einheit
			}
		case "toleranz:":
			zahl, err := zahlLesen(wert)
			if err != nil {
				return nil, fehler("%w", err)
			}
			frage.Toleranz = &zahl
		case "einheit:":
			frage.Einheit = wert
		case "lösung:", "loesung:":
			if frage.Typ != "" && frage.Typ != typText {
				return nil, schonAntworten
			}
			if wert == "" {
				return nil, fehler("Hier fehlt die Lösung")
			}
			frage.Typ = typText
			frage.Loesungen = append(frage.Loesungen, wert)
		case "fach:":
			frage.Fach = einzeilig(wert)
		case "klasse:":
			frage.Klasse = klasseSaeubern(wert)
		case "thema:":
			if !imPool {
				return nil, fehler("„Thema:“ gibt es nur im Fragenpool")
			}
			frage.Thema = einzeilig(wert)
		case "bild:":
			if wert == "" {
				return nil, fehler("Hier fehlt der Name der Bilddatei")
			}
			frage.Bild = wert
		case "nummer":
			if frage.Typ != "" && frage.Typ != typReihenfolge {
				return nil, schonAntworten
			}
			if wert == "" {
				return nil, fehler("Hier fehlt der Text hinter der Nummer")
			}
			if n, _ := strconv.Atoi(nummer); n != len(frage.Antworten)+1 {
				return nil, fehler("Hier wird die Nummer %d erwartet", len(frage.Antworten)+1)
			}
			frage.Typ = typReihenfolge
			frage.Antworten = append(frage.Antworten, wert)
		case "paar:":
			if frage.Typ != "" && frage.Typ != typZuordnen {
				return nil, schonAntworten
			}
			links, rechts, ok := paarTeilen(wert)
			if !ok {
				return nil, fehler("Ein Paar sieht so aus: „Paar: Frankreich = Paris“")
			}
			frage.Typ = typZuordnen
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
		return q, errKeineFrage
	}
	return q, nil
}

// quizSchreiben ist die Umkehrung von quizLesen. Alle Texte müssen einzeilig sein.
func quizSchreiben(q *Quiz) []byte {
	var b strings.Builder
	zeile := func(teile ...string) { b.WriteString(strings.Join(teile, " ") + "\n") }
	for _, n := range q.Notizen {
		zeile(n)
	}
	zeile("Titel:", q.Titel)
	if q.Fach != "" {
		zeile("Fach:", q.Fach)
	}
	if q.Klasse != "" {
		zeile("Klasse:", q.Klasse)
	}
	if q.Zeit > 0 {
		zeile("Zeit:", zeitText(q.Zeit))
	}
	if q.OhneTempo {
		zeile("Tempo: aus")
	}
	for _, f := range q.Fragen {
		zeile()
		for _, n := range f.Notizen {
			zeile(n)
		}
		zeile("Frage:", f.Text)
		for _, z := range [][2]string{{"Fach:", f.Fach}, {"Klasse:", f.Klasse}, {"Thema:", f.Thema}} {
			if z[1] != "" {
				zeile(z[0], z[1])
			}
		}
		if f.Bild != "" {
			zeile("Bild:", f.Bild)
		}
		if f.Aufdecken != 0 {
			zeile("Aufdecken:", aufdeckenText(f.Aufdecken))
		}
		if f.Ton != "" {
			zeile("Ton:", f.Ton)
		}
		if f.TonGeraete {
			zeile("Ton auf Geräten:", "ja")
		}
		if f.Zeit != 0 {
			zeile("Zeit:", zeitText(f.Zeit))
		}
		switch f.Typ {
		case typAuswahl:
			for i, a := range f.Antworten {
				if slices.Contains(f.Richtig, i) {
					zeile("+", a)
				} else {
					zeile("-", a)
				}
			}
		case typWahrFalsch:
			zeile(f.Antworten[f.Richtig[0]])
		case typSchaetzen:
			zeile("Schätzen:", zahlText(f.Zahl))
			if f.Toleranz != nil {
				zeile("Toleranz:", zahlText(*f.Toleranz))
			}
			if f.Einheit != "" {
				zeile("Einheit:", f.Einheit)
			}
		case typText:
			for _, l := range f.Loesungen {
				zeile("Lösung:", l)
			}
		case typReihenfolge:
			for i, a := range f.Antworten {
				zeile(strconv.Itoa(i+1)+".", a)
			}
		case typZuordnen:
			for i, a := range f.Antworten {
				zeile("Paar:", paarText(f.Links[i], a))
			}
		}
	}
	return []byte(b.String())
}

type quizEintrag struct {
	Datei  string `json:"datei"`
	Titel  string `json:"titel"`
	Fach   string `json:"fach"`
	Klasse string `json:"klasse"`
	Fragen int    `json:"fragen"`
	Fehler string `json:"fehler,omitempty"`
	// Lesbar heißt: Der Editor kann die Datei öffnen, auch wenn z. B. ein Bild fehlt.
	Lesbar bool `json:"lesbar"`
	quiz   *Quiz
}

// quizListe liest alle .txt-Dateien im Ordner. Fehlerhafte stehen mit Fehlertext in der Liste.
func quizListe(ordner string) ([]quizEintrag, error) {
	dateien, err := os.ReadDir(ordner)
	if err != nil {
		return nil, err
	}
	liste := []quizEintrag{}
	for _, d := range dateien {
		name := d.Name()
		if d.IsDir() || strings.HasPrefix(name, ".") || !strings.EqualFold(filepath.Ext(name), ".txt") {
			continue
		}
		e := quizEintrag{Datei: name, Titel: strings.TrimSuffix(name, filepath.Ext(name))}
		roh, err := os.ReadFile(filepath.Join(ordner, name))
		if err == nil {
			e.quiz, err = quizLesen(roh)
		}
		if err != nil {
			e.Fehler = err.Error()
		} else {
			if e.quiz.Titel == "" {
				e.quiz.Titel = e.Titel
			}
			e.Titel, e.Fragen, e.Lesbar = e.quiz.Titel, len(e.quiz.Fragen), true
			e.Fach, e.Klasse = e.quiz.Fach, e.quiz.Klasse
			for i := range e.quiz.Fragen {
				if err := dateienFehlen(ordner, &e.quiz.Fragen[i]); err != nil {
					e.Fehler = fmt.Sprintf("Frage %d: %v", i+1, err)
					break
				}
			}
		}
		liste = append(liste, e)
	}
	sort.SliceStable(liste, func(i, j int) bool {
		return strings.ToLower(liste[i].Titel) < strings.ToLower(liste[j].Titel)
	})
	return liste, nil
}

// beispieleAnlegen legt den Quiz-Ordner beim ersten Start mit Beispielen an.
// Gibt es ihn schon, bleibt er unverändert, auch wenn er leer ist.
func beispieleAnlegen(ordner string) error {
	if _, err := os.Stat(ordner); err == nil || !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return fs.WalkDir(beispiele, "beispiele", func(pfad string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		ziel := filepath.Join(ordner, filepath.FromSlash(strings.TrimPrefix(pfad, "beispiele")))
		if d.IsDir() {
			return os.MkdirAll(ziel, 0o755)
		}
		roh, err := beispiele.ReadFile(pfad)
		if err != nil {
			return err
		}
		return os.WriteFile(ziel, roh, 0o644)
	})
}
