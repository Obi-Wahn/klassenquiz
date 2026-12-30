package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const pinRunden = 200_000

// pinSpeicher legt die Lehrkraft-PIN nur als Hash ab. Die Datei wird bei jeder Prüfung gelesen:
// Setzt die Schulapp-Zentrale eine neue PIN, gilt sie sofort.
type pinSpeicher struct{ pfad string }

type pinDatei struct {
	Salz   string `json:"salz"`
	Hash   string `json:"hash"`
	Runden int    `json:"runden"`
}

func (p *pinSpeicher) lesen() (*pinDatei, error) {
	roh, err := os.ReadFile(p.pfad)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var d pinDatei
	if json.Unmarshal(roh, &d) != nil || d.Hash == "" || d.Runden < 1 {
		return nil, fmt.Errorf("die Datei %s ist beschädigt. Mit -neue-pin eine neue PIN setzen", p.pfad)
	}
	return &d, nil
}

func (p *pinSpeicher) gesetzt() (bool, error) {
	d, err := p.lesen()
	return d != nil, err
}

// kennung ändert sich mit jeder neuen PIN. Daran hängen die Anmeldungen.
func (p *pinSpeicher) kennung() string {
	if d, _ := p.lesen(); d != nil {
		return d.Salz
	}
	return ""
}

func (p *pinSpeicher) pruefen(pin string) bool {
	d, _ := p.lesen()
	if d == nil {
		return false
	}
	soll, err := hex.DecodeString(d.Hash)
	if err != nil {
		return false
	}
	ist, err := pbkdf2.Key(sha256.New, pin, []byte(d.Salz), d.Runden, 32)
	return err == nil && subtle.ConstantTimeCompare(soll, ist) == 1
}

func (p *pinSpeicher) setzen(pin string) error {
	if n := utf8.RuneCountInString(pin); n < 4 || n > 64 {
		return errors.New("die PIN muss 4 bis 64 Zeichen lang sein")
	}
	if strings.TrimSpace(pin) != pin {
		return errors.New("die PIN darf nicht mit einem Leerzeichen beginnen oder enden")
	}
	salz := zufallsText()
	hash, err := pbkdf2.Key(sha256.New, pin, []byte(salz), pinRunden, 32)
	if err != nil {
		return err
	}
	roh, _ := json.Marshal(pinDatei{salz, hex.EncodeToString(hash), pinRunden})
	if err := os.MkdirAll(filepath.Dir(p.pfad), 0o755); err != nil {
		return err
	}
	neben := p.pfad + ".neu"
	if err := os.WriteFile(neben, roh, 0o600); err != nil {
		return err
	}
	return os.Rename(neben, p.pfad)
}

func (p *pinSpeicher) zufall() (string, error) {
	pin := zufallsZiffern(6)
	return pin, p.setzen(pin)
}

func zufallsZiffern(anzahl int) string {
	var b strings.Builder
	for range anzahl {
		z, _ := rand.Int(rand.Reader, big.NewInt(10)) // bricht das Programm ab, statt zu scheitern
		b.WriteString(z.String())
	}
	return b.String()
}

func zufallsText() string { return rand.Text() }
