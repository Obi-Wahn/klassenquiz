package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

//go:embed beispiele/*.txt
var beispiele embed.FS

const (
	typAuswahl    = "auswahl"
	typWahrFalsch = "wahr-falsch"
	maxAntworten  = 6
)

type Frage struct {
	Typ       string
	Text      string
	Antworten []string
	Richtig   []int // aufsteigend, ab 0
}

type Quiz struct {
	Titel  string
	Fragen []Frage
}

// quizLesen liest das Textformat:
//
//	Titel: Hauptstädte
//
//	Frage: Wie heißt die Hauptstadt von Frankreich?
//	+ Paris
//	- Lyon
//
//	Frage: Rom liegt in Italien.
//	Wahr
//
// „+“ steht vor richtigen, „-“ vor falschen Antworten. Zeilen mit „#“ sind Notizen.
func quizLesen(roh []byte) (*Quiz, error) {
	roh = bytes.TrimPrefix(roh, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(roh) {
		return nil, errors.New("die Datei bitte mit der Kodierung UTF-8 speichern")
	}
	q := &Quiz{}
	var frage *Frage
	anfang := 0
	abschliessen := func() error {
		if frage == nil {
			return nil
		}
		if frage.Typ == "" {
			return fmt.Errorf("Zeile %d: Zu dieser Frage fehlen die Antworten", anfang)
		}
		if frage.Typ == typAuswahl {
			if len(frage.Antworten) < 2 {
				return fmt.Errorf("Zeile %d: Diese Frage braucht mindestens zwei Antworten", anfang)
			}
			if len(frage.Richtig) == 0 {
				return fmt.Errorf("Zeile %d: Bei dieser Frage ist keine Antwort mit + als richtig markiert", anfang)
			}
		}
		q.Fragen = append(q.Fragen, *frage)
		frage = nil
		return nil
	}
	for i, zeile := range strings.Split(string(roh), "\n") {
		nr := i + 1
		zeile = strings.TrimSpace(zeile)
		if zeile == "" || strings.HasPrefix(zeile, "#") {
			continue
		}
		klein := strings.ToLower(zeile)
		switch {
		case strings.HasPrefix(klein, "titel:"):
			q.Titel = strings.TrimSpace(zeile[len("titel:"):])
		case strings.HasPrefix(klein, "frage:"):
			if err := abschliessen(); err != nil {
				return nil, err
			}
			frage, anfang = &Frage{Text: strings.TrimSpace(zeile[len("frage:"):])}, nr
			if frage.Text == "" {
				return nil, fmt.Errorf("Zeile %d: Hier fehlt der Text der Frage", nr)
			}
		case frage == nil:
			return nil, fmt.Errorf("Zeile %d: Hier wird „Titel:“ oder „Frage:“ erwartet", nr)
		case zeile[0] == '+' || zeile[0] == '-':
			if frage.Typ == typWahrFalsch {
				return nil, fmt.Errorf("Zeile %d: Bei Wahr/Falsch gibt es keine weiteren Antworten", nr)
			}
			text := strings.TrimSpace(zeile[1:])
			if text == "" {
				return nil, fmt.Errorf("Zeile %d: Hier fehlt der Text der Antwort", nr)
			}
			if len(frage.Antworten) == maxAntworten {
				return nil, fmt.Errorf("Zeile %d: Mehr als %d Antworten gehen nicht", nr, maxAntworten)
			}
			frage.Typ = typAuswahl
			if zeile[0] == '+' {
				frage.Richtig = append(frage.Richtig, len(frage.Antworten))
			}
			frage.Antworten = append(frage.Antworten, text)
		case klein == "wahr" || klein == "falsch":
			if frage.Typ != "" {
				return nil, fmt.Errorf("Zeile %d: Diese Frage hat schon Antworten", nr)
			}
			frage.Typ = typWahrFalsch
			frage.Antworten = []string{"Wahr", "Falsch"}
			frage.Richtig = []int{0}
			if klein == "falsch" {
				frage.Richtig = []int{1}
			}
		default:
			return nil, fmt.Errorf("Zeile %d: Antworten beginnen mit + (richtig) oder - (falsch)", nr)
		}
	}
	if err := abschliessen(); err != nil {
		return nil, err
	}
	if len(q.Fragen) == 0 {
		return nil, errors.New("in der Datei steht noch keine Frage")
	}
	return q, nil
}

type quizEintrag struct {
	Datei  string `json:"datei"`
	Titel  string `json:"titel"`
	Fragen int    `json:"fragen"`
	Fehler string `json:"fehler,omitempty"`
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
			e.Titel, e.Fragen = e.quiz.Titel, len(e.quiz.Fragen)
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
	if err := os.MkdirAll(ordner, 0o755); err != nil {
		return err
	}
	dateien, _ := beispiele.ReadDir("beispiele")
	for _, d := range dateien {
		roh, _ := beispiele.ReadFile("beispiele/" + d.Name())
		if err := os.WriteFile(filepath.Join(ordner, d.Name()), roh, 0o644); err != nil {
			return err
		}
	}
	return nil
}
