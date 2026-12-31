package quiz

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Eintrag struct {
	Datei  string `json:"datei"`
	Titel  string `json:"titel"`
	Fach   string `json:"fach"`
	Klasse string `json:"klasse"`
	Fragen int    `json:"fragen"`
	Fehler string `json:"fehler,omitempty"`
	// Lesbar heißt: Der Editor kann die Datei öffnen, auch wenn z. B. ein Bild fehlt.
	Lesbar bool  `json:"lesbar"`
	Quiz   *Quiz `json:"-"`
}

// Liste liest alle .txt-Dateien im Ordner. Fehlerhafte stehen mit Fehlertext in der Liste.
func Liste(ordner string) ([]Eintrag, error) {
	dateien, err := os.ReadDir(ordner)
	if err != nil {
		return nil, err
	}
	liste := []Eintrag{}
	for _, d := range dateien {
		name := d.Name()
		if d.IsDir() || strings.HasPrefix(name, ".") || !strings.EqualFold(filepath.Ext(name), ".txt") {
			continue
		}
		e := Eintrag{Datei: name, Titel: strings.TrimSuffix(name, filepath.Ext(name))}
		roh, err := os.ReadFile(filepath.Join(ordner, name))
		if err == nil {
			e.Quiz, err = Lesen(roh)
		}
		if err != nil {
			e.Fehler = err.Error()
		} else {
			if e.Quiz.Titel == "" {
				e.Quiz.Titel = e.Titel
			}
			e.Titel, e.Fragen, e.Lesbar = e.Quiz.Titel, len(e.Quiz.Fragen), true
			e.Fach, e.Klasse = e.Quiz.Fach, e.Quiz.Klasse
			for i := range e.Quiz.Fragen {
				if err := DateienFehlen(ordner, &e.Quiz.Fragen[i]); err != nil {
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

const TonOrdner = "toene" // im Quiz-Ordner

// DateienFehlen nennt das erste Bild oder den ersten Ton, den es nicht gibt.
func DateienFehlen(quizOrdner string, f *Frage) error {
	for _, d := range []struct{ name, ordner, was string }{{f.Bild, BilderOrdner, "Das Bild"}, {f.Ton, TonOrdner, "Der Ton"}} {
		if d.name == "" {
			continue
		}
		if info, err := os.Stat(filepath.Join(quizOrdner, d.ordner, d.name)); err != nil || info.IsDir() {
			return fmt.Errorf("%s „%s“ fehlt im Ordner %s", d.was, d.name, d.ordner)
		}
	}
	return nil
}
