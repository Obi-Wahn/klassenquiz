package quiz

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	aufdeckVonHand = -1  // Frage.Aufdecken: Die Lehrkraft deckt jedes Teil selbst auf
	maxAufdeckTakt = 120 // Sekunden
)

// aufdeckenLesen versteht Sekunden je Teil oder „von Hand“.
func aufdeckenLesen(text string) (int, error) {
	if strings.EqualFold(Einzeilig(text), "von Hand") {
		return aufdeckVonHand, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || n < 1 || n > maxAufdeckTakt {
		return 0, fmt.Errorf("Beim Aufdecken geht eine ganze Zahl von 1 bis %d Sekunden oder „von Hand“", maxAufdeckTakt)
	}
	return n, nil
}

func aufdeckenText(n int) string {
	if n == aufdeckVonHand {
		return "von Hand"
	}
	return strconv.Itoa(n)
}

func (f *Frage) aufdeckenPruefen() error {
	switch {
	case f.Aufdecken == 0:
		return nil
	case f.Bild == "":
		return errors.New("Zum Aufdecken fehlt das Bild")
	case f.Typ != TypAuswahl && f.Typ != TypText:
		return errors.New("Aufdecken geht nur, wenn die Klasse eine Antwort auswählt oder eintippt")
	case strings.EqualFold(filepath.Ext(f.Bild), ".webp"):
		return errors.New("Zum Aufdecken bitte ein Bild als JPG oder PNG nehmen")
	}
	return nil
}
