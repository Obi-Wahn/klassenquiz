package quiz

import (
	"strings"
	"testing"
)

func TestZahlen(t *testing.T) {
	for text, soll := range map[string]string{
		"42": "42", " 3,50 ": "3,5", "3.14": "3,14", "1.234": "1234", "1.234.567,5": "1.234.567,5",
		"12 000": "12.000", "-7": "-7", "−0,5": "-0,5", "+3": "3", "1989": "1989",
	} {
		z, err := ZahlLesen(text)
		if err != nil || ZahlText(z) != soll {
			t.Errorf("%q: %q %v", text, ZahlText(z), err)
		}
		if nochmal, _ := ZahlLesen(ZahlText(z)); nochmal != z {
			t.Errorf("%q geht nicht hin und zurück", text)
		}
	}
	for _, text := range []string{"", "abc", "1e9", "NaN", "0x10", "1,2,3", "5 km", strings.Repeat("9", 30)} {
		if _, err := ZahlLesen(text); err == nil {
			t.Errorf("%q ist keine Zahl", text)
		}
	}
}
