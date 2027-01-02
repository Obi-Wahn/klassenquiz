package quiz

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Zeitstrahl: Frage.Antworten sind die Ereignisse, das älteste zuerst, Frage.Links die Zeitangaben dazu
// (leer, wenn eine fehlt, und nil, wenn es gar keine gibt). Mit ZeitenZeigen stehen die Zeitangaben schon
// während der Frage am Strahl, und die Klasse ordnet die Ereignisse zu. Sonst kommen sie erst mit der Lösung.
const TypZeitstrahl = "zeitstrahl"

const maxZeitangabe = 40 // Zeichen

// zeitstrahlLesen versteht, was hinter „Zeitstrahl:“ steht. wert ist leer oder sagt, was die Klasse sieht.
func zeitstrahlLesen(wert string) (zeitenZeigen bool, err error) {
	switch strings.ToLower(wert) {
	case "mit jahreszahlen", "mit daten", "mit zeitangaben":
		return true, nil
	case "", "nur ereignisse", "ohne jahreszahlen", "ohne daten", "ohne zeitangaben":
		return false, nil
	}
	return false, errors.New("Hinter „Zeitstrahl:“ steht „mit Jahreszahlen“ oder „nur Ereignisse“")
}

func zeitstrahlText(f *Frage) string {
	if f.ZeitenZeigen {
		return "mit Jahreszahlen"
	}
	return "nur Ereignisse"
}

// ereignisTeilen trennt „1492 = Kolumbus erreicht Amerika“. Ohne Zeitangabe ist alles das Ereignis,
// mit = davor auch dann, wenn darin noch ein = vorkommt.
func ereignisTeilen(text string) (zeit, ereignis string) {
	if rest, ok := strings.CutPrefix(text, "="); ok {
		return "", strings.TrimSpace(rest)
	}
	if zeit, ereignis, ok := paarTeilen(text); ok {
		return zeit, ereignis
	}
	return "", text
}

func ereignisZeile(zeit, ereignis string) string {
	if zeit != "" {
		return PaarText(zeit, ereignis)
	}
	if z, e := ereignisTeilen(ereignis); z != "" || e != ereignis {
		return "= " + ereignis
	}
	return ereignis
}

// Ereignis ist ein Eintrag des Zeitstrahls in Worten, mit Zeitangabe, wenn es eine gibt.
func (f *Frage) Ereignis(i int) string {
	if i < len(f.Links) && f.Links[i] != "" {
		return f.Links[i] + ": " + f.Antworten[i]
	}
	return f.Antworten[i]
}

var nurJahr = regexp.MustCompile(`^(\d{1,4})(?:\s*(v|n)\.\s*Chr\.?)?$`)

func jahr(zeit string) (int, bool) {
	m := nurJahr.FindStringSubmatch(zeit)
	if m == nil {
		return 0, false
	}
	n, _ := strconv.Atoi(m[1])
	if m[2] == "v" {
		n = -n
	}
	return n, true
}

func (f *Frage) zeitstrahlPruefen() error {
	leer := true
	for _, z := range f.Links {
		leer = leer && z == ""
	}
	if leer {
		if f.ZeitenZeigen {
			return errors.New("Für einen Zeitstrahl mit Jahreszahlen fehlen die Zeitangaben")
		}
		f.Links = nil
	}
	letztes, letzteZeit := 0, ""
	for i, zeit := range f.Links {
		if zeit == "" {
			if f.ZeitenZeigen {
				return fmt.Errorf("Bei „%s“ fehlt die Zeitangabe", f.Antworten[i])
			}
			continue
		}
		if len([]rune(zeit)) > maxZeitangabe {
			return fmt.Errorf("Die Zeitangabe „%s“ ist zu lang", zeit)
		}
		if z, e := ereignisTeilen(ereignisZeile(zeit, f.Antworten[i])); z != zeit || e != f.Antworten[i] {
			return fmt.Errorf("Bei „%s“ steht ein = an einer Stelle, an der es nicht geht", zeit)
		}
		// Reine Jahreszahlen lassen sich vergleichen, „um 800“ oder „14. Juli 1789“ nicht
		if j, ok := jahr(zeit); ok {
			if letzteZeit != "" && j < letztes {
				return fmt.Errorf("Das Älteste steht zuerst, aber %s steht hinter %s", zeit, letzteZeit)
			}
			letztes, letzteZeit = j, zeit
		}
	}
	return nil
}
