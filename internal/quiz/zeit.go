package quiz

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Zeitlimit für eine Frage oder das ganze Quiz.

const (
	ohneZeitlimit = -1 // Frage.Zeit: kein Limit, auch wenn das Quiz eines hat
	minZeit       = 5
	maxZeit       = 600
)

var ErrZeit = fmt.Errorf("Das Zeitlimit muss zwischen %d und %d Sekunden liegen", minZeit, maxZeit)

func ZeitGueltig(sekunden int) bool { return sekunden >= minZeit && sekunden <= maxZeit }

// zeitLesen versteht „30“, „30 s“, „30 Sekunden“ und „ohne“.
func zeitLesen(text string) (int, error) {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "ohne" {
		return ohneZeitlimit, nil
	}
	for _, einheit := range []string{"sekunden", "sek.", "sek", "s"} {
		if zahl, ok := strings.CutSuffix(text, einheit); ok {
			text = strings.TrimSpace(zahl)
			break
		}
	}
	sekunden, err := strconv.Atoi(text)
	if err != nil {
		return 0, errors.New("Bei „Zeit:“ steht eine Zahl in Sekunden oder „ohne“")
	}
	if !ZeitGueltig(sekunden) {
		return 0, ErrZeit
	}
	return sekunden, nil
}

func zeitText(sekunden int) string {
	if sekunden == ohneZeitlimit {
		return "ohne"
	}
	return strconv.Itoa(sekunden)
}

// Zeitlimit einer Frage, 0 heißt ohne.
func (q *Quiz) Zeitlimit(nr int) time.Duration {
	sekunden := q.Fragen[nr].Zeit
	if sekunden == 0 {
		sekunden = q.Zeit
	}
	return time.Duration(max(sekunden, 0)) * time.Second
}
