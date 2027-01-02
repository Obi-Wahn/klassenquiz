// Package quiz beschreibt ein Quiz und seine Fragen, prüft sie und liest und schreibt das Textformat.
package quiz

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const (
	TypAuswahl    = "auswahl"
	TypWahrFalsch = "wahr-falsch"
	TypSchaetzen  = "schaetzen"
	TypText       = "text"
	maxAntworten  = 6
	BilderOrdner  = "bilder" // im Quiz-Ordner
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

	Links        []string // Zuordnen: linke Seite, Antworten ist die rechte. Zeitstrahl: Zeitangaben
	ZeitenZeigen bool     // Zeitstrahl: Zeitangaben schon während der Frage

	Ton        string // Dateiname im Ordner toene, sonst leer
	TonGeraete bool   // auch auf den Schülergeräten abspielbar
	Aufdecken  int    // Bild stückweise zeigen: Sekunden je Teil, aufdeckVonHand oder 0

	Loesungen  []string // eingetippte Antwort: alles, was als richtig gilt
	Erklaerung string   // erscheint mit der Lösung, freiwillig
	Zeit       int      // Zeitlimit in Sekunden, 0: wie beim Quiz, ohneZeitlimit: keins
	Zuordnung           // nur im Fragenpool
	Notizen    []string // Zeilen mit #, damit der Editor sie nicht verliert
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
	f.Typ, f.Antworten, f.Richtig = TypWahrFalsch, []string{"Wahr", "Falsch"}, []int{1}
	if wahr {
		f.Richtig = []int{0}
	}
}

// pruefen gilt für Textdateien und für den Editor.
func (f *Frage) pruefen() error {
	if f.Typ != TypSchaetzen && (f.Toleranz != nil || f.Einheit != "") {
		return errors.New("„Toleranz:“ und „Einheit:“ gehören zu einer Schätzfrage mit „Schätzen:“")
	}
	if f.Bild != "" && !DateinameGueltig(f.Bild) {
		return fmt.Errorf("Bei „Bild:“ steht nur der Name einer Datei aus dem Ordner %s", BilderOrdner)
	}
	if f.Ton != "" && !DateinameGueltig(f.Ton) {
		return fmt.Errorf("Bei „Ton:“ steht nur der Name einer Datei aus dem Ordner %s", TonOrdner)
	}
	if f.TonGeraete && f.Ton == "" {
		return errors.New("„Ton auf Geräten:“ geht nur zusammen mit „Ton:“")
	}
	switch f.Typ {
	case "":
		return errors.New("Zu dieser Frage fehlen die Antworten")
	case TypAuswahl:
		if len(f.Antworten) < 2 {
			return errors.New("Diese Frage braucht mindestens zwei Antworten")
		}
		if len(f.Richtig) == 0 {
			return errors.New("Bei dieser Frage ist keine Antwort mit + als richtig markiert")
		}
	case TypSchaetzen:
		if f.Toleranz != nil && *f.Toleranz < 0 {
			return errors.New("Die Toleranz darf nicht negativ sein")
		}
	case TypReihenfolge, TypZuordnen, TypZeitstrahl:
		if err := f.ordnenPruefen(); err != nil {
			return err
		}
	}
	return f.aufdeckenPruefen()
}

func DateinameGueltig(name string) bool {
	return !strings.HasPrefix(name, ".") && !strings.ContainsAny(name, `/\:`) && filepath.IsLocal(name)
}
