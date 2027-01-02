package quiz

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// FrageEingabe ist eine Frage, wie der Editor sie schickt und bekommt. Zahlen sind Text („3,5“).
type FrageEingabe struct {
	Typ        string   `json:"typ"`
	Text       string   `json:"text"`
	Bild       string   `json:"bild"`
	Antworten  []string `json:"antworten"`
	Richtig    []int    `json:"richtig"`
	Zahl       string   `json:"zahl"`
	Toleranz   string   `json:"toleranz"` // leer: Die nächste Schätzung zählt
	Einheit    string   `json:"einheit"`
	Loesungen  []string `json:"loesungen"`
	Erklaerung string   `json:"erklaerung"`
	Zeit       int      `json:"zeit"` // Sekunden, 0: wie beim Quiz, -1: ohne
	Notizen    []string `json:"notizen"`

	Links []string `json:"links"`
	// Zeitstrahl: Zeitangaben schon während der Frage
	ZeitenZeigen bool `json:"zeitenZeigen"`

	Ton        string `json:"ton"`
	TonGeraete bool   `json:"tonGeraete"`
	Aufdecken  string `json:"aufdecken"` // Sekunden je Teil, „von Hand“ oder leer
	Zuordnung         // nur im Fragenpool
}

type Eingabe struct {
	Datei   string         `json:"datei"` // leer: neues Quiz
	Stand   string         `json:"stand"` // Prüfsumme der Datei beim Öffnen
	Titel   string         `json:"titel"`
	Fach    string         `json:"fach"`
	Klasse  string         `json:"klasse"`
	Notizen []string       `json:"notizen"`
	Zeit    int            `json:"zeit"` // Sekunden, 0: ohne
	Fragen  []FrageEingabe `json:"fragen"`
	// Schnelle richtige Antworten bringen keine zusätzlichen Punkte
	OhneTempo bool `json:"ohneTempo"`
}

func Einzeilig(text string) string { return strings.Join(strings.Fields(text), " ") }

func NotizenSaeubern(notizen []string) []string {
	var sauber []string
	for _, n := range notizen {
		sauber = append(sauber, "#"+strings.TrimPrefix(strings.TrimRight(strings.NewReplacer("\n", " ", "\r", " ").Replace(n), " \t"), "#"))
	}
	return sauber
}

func (e *FrageEingabe) Frage() (*Frage, error) {
	f := &Frage{Typ: e.Typ, Text: Einzeilig(e.Text), Bild: e.Bild, Erklaerung: Einzeilig(e.Erklaerung), Zeit: e.Zeit, Zuordnung: e.Zuordnung.Sauber(), Notizen: NotizenSaeubern(e.Notizen)}
	if f.Text == "" {
		return nil, errors.New("Hier fehlt der Text der Frage")
	}
	f.Ton, f.TonGeraete = e.Ton, e.TonGeraete && e.Ton != ""
	if e.Aufdecken != "" {
		var err error
		if f.Aufdecken, err = aufdeckenLesen(e.Aufdecken); err != nil {
			return nil, err
		}
	}
	if e.Zeit != 0 && e.Zeit != ohneZeitlimit && !ZeitGueltig(e.Zeit) {
		return nil, ErrZeit
	}
	switch e.Typ {
	case TypAuswahl:
		richtig := map[int]bool{}
		for _, i := range e.Richtig {
			richtig[i] = true
		}
		for i, a := range e.Antworten {
			a = Einzeilig(a)
			if a == "" { // leere Felder fallen weg
				if richtig[i] {
					return nil, errors.New("Eine leere Antwort ist als richtig markiert")
				}
				continue
			}
			if richtig[i] {
				f.Richtig = append(f.Richtig, len(f.Antworten))
			}
			f.Antworten = append(f.Antworten, a)
		}
		if len(f.Antworten) > maxAntworten {
			return nil, fmt.Errorf("Mehr als %d Antworten gehen nicht", maxAntworten)
		}
		if len(f.Antworten) >= 2 && len(f.Richtig) == 0 {
			return nil, errors.New("Bitte die richtige Antwort ankreuzen")
		}
	case TypWahrFalsch:
		if len(e.Richtig) != 1 || e.Richtig[0] < 0 || e.Richtig[0] > 1 {
			return nil, errors.New("Bitte „Wahr“ oder „Falsch“ auswählen")
		}
		wahrFalsch(f, e.Richtig[0] == 0)
	case TypSchaetzen:
		var err error
		if f.Zahl, err = ZahlLesen(e.Zahl); err != nil {
			return nil, fmt.Errorf("Richtige Zahl: %w", err)
		}
		if strings.TrimSpace(e.Toleranz) != "" {
			toleranz, err := ZahlLesen(e.Toleranz)
			if err != nil {
				return nil, fmt.Errorf("Erlaubte Abweichung: %w", err)
			}
			f.Toleranz = &toleranz
		}
		f.Einheit = Einzeilig(e.Einheit)
	case TypText:
		for _, l := range e.Loesungen {
			if l = Einzeilig(l); l != "" {
				f.Loesungen = append(f.Loesungen, l)
			}
		}
		if len(f.Loesungen) == 0 {
			return nil, errors.New("Hier fehlt die richtige Antwort")
		}
	case TypReihenfolge, TypZuordnen, TypZeitstrahl:
		if err := e.ordnenAusEditor(f); err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("Diese Frageart gibt es nicht")
	}
	return f, f.pruefen()
}

func FrageEingabeAus(f Frage) FrageEingabe {
	e := FrageEingabe{Typ: f.Typ, Text: f.Text, Bild: f.Bild, Erklaerung: f.Erklaerung, Zeit: f.Zeit, Antworten: f.Antworten, Richtig: f.Richtig,
		Einheit: f.Einheit, Loesungen: f.Loesungen, Notizen: f.Notizen, Zuordnung: f.Zuordnung,
		Links: f.Links, ZeitenZeigen: f.ZeitenZeigen, Ton: f.Ton, TonGeraete: f.TonGeraete}
	if f.Aufdecken != 0 {
		e.Aufdecken = aufdeckenText(f.Aufdecken)
	}
	if f.Typ == TypSchaetzen {
		e.Zahl = ZahlText(f.Zahl)
		if f.Toleranz != nil {
			e.Toleranz = ZahlText(*f.Toleranz)
		}
	}
	return e
}

func EingabeAus(q *Quiz) Eingabe {
	e := Eingabe{Titel: q.Titel, Fach: q.Fach, Klasse: q.Klasse, Notizen: q.Notizen, Zeit: q.Zeit, OhneTempo: q.OhneTempo, Fragen: []FrageEingabe{}}
	for _, f := range q.Fragen {
		e.Fragen = append(e.Fragen, FrageEingabeAus(f))
	}
	return e
}

// ordnenAusEditor übernimmt die Felder des Editors, leere Zeilen fallen weg.
func (e *FrageEingabe) ordnenAusEditor(f *Frage) error {
	f.ZeitenZeigen = f.Typ == TypZeitstrahl && e.ZeitenZeigen
	for i, a := range e.Antworten {
		a = Einzeilig(a)
		links := ""
		if f.Typ != TypReihenfolge && i < len(e.Links) {
			links = Einzeilig(e.Links[i])
		}
		if a == "" && links == "" {
			continue
		}
		if f.Typ == TypZuordnen {
			if a == "" || links == "" {
				return errors.New("Bei einem Paar ist eine Seite leer")
			}
			f.Links = append(f.Links, links)
		}
		if f.Typ == TypZeitstrahl {
			if a == "" {
				return fmt.Errorf("Bei „%s“ fehlt das Ereignis", links)
			}
			f.Links = append(f.Links, links)
		}
		f.Antworten = append(f.Antworten, a)
	}
	return nil
}

// VonSchuelern lässt nur durch, was die Lehrkraft in Ruhe prüfen kann: kurze Texte, keine Bilder und Töne, keine Notizen.
func (e FrageEingabe) VonSchuelern() (FrageEingabe, error) {
	sauber := FrageEingabe{Typ: e.Typ, Text: NameSaeubern(e.Text), Richtig: e.Richtig, ZeitenZeigen: e.ZeitenZeigen,
		Zahl: e.Zahl, Toleranz: e.Toleranz, Einheit: NameSaeubern(e.Einheit), Erklaerung: NameSaeubern(e.Erklaerung)}
	for _, a := range e.Antworten {
		sauber.Antworten = append(sauber.Antworten, NameSaeubern(a))
	}
	for _, l := range e.Links {
		sauber.Links = append(sauber.Links, NameSaeubern(l))
	}
	for _, l := range e.Loesungen {
		sauber.Loesungen = append(sauber.Loesungen, NameSaeubern(l))
	}
	f, err := sauber.Frage()
	if err != nil {
		return sauber, err
	}
	zuLang := func(max int, texte ...string) bool {
		return slices.ContainsFunc(texte, func(t string) bool { return utf8.RuneCountInString(t) > max })
	}
	switch {
	case zuLang(500, f.Text):
		err = errors.New("Die Frage ist zu lang.")
	case zuLang(300, f.Erklaerung):
		err = errors.New("Die Erklärung ist zu lang.")
	case zuLang(200, f.Antworten...), zuLang(200, f.Links...):
		err = errors.New("Eine Antwort ist zu lang.")
	case zuLang(MaxEingabe, f.Loesungen...):
		err = fmt.Errorf("Eine Antwort zum Eintippen darf höchstens %d Zeichen haben.", MaxEingabe)
	case zuLang(20, f.Einheit):
		err = errors.New("Die Einheit ist zu lang.")
	case len(f.Loesungen) > 10:
		err = errors.New("Mehr als 10 Schreibweisen gehen nicht.")
	}
	return FrageEingabeAus(*f), err
}

const MaxEingabe = 80 // Zeichen einer eingetippten Antwort

func NameSaeubern(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if !unicode.IsPrint(r) && r != '\u200d' { // \u200d verbindet Emojis
			return -1
		}
		return r
	}, name)
	return strings.Join(strings.Fields(name), " ")
}
