package server

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"klassenquiz/internal/quiz"
	"klassenquiz/internal/spiel"
)

func pruefsumme(roh []byte) string {
	summe := sha256.Sum256(roh)
	return hex.EncodeToString(summe[:])
}

// dateiSchreiben ersetzt eine Datei erst, wenn die neue vollständig ist.
func dateiSchreiben(pfad string, roh []byte) error {
	neben := filepath.Join(filepath.Dir(pfad), "."+filepath.Base(pfad)+".neu")
	if err := os.WriteFile(neben, roh, 0o644); err != nil {
		return err
	}
	if err := os.Rename(neben, pfad); err != nil {
		os.Remove(neben)
		return err
	}
	return nil
}

var keinName = regexp.MustCompile(`[^a-z0-9]+`)

func (s *Server) freierName(titel string) string {
	name := strings.Trim(keinName.ReplaceAllString(spiel.Umlaute.Replace(strings.ToLower(titel)), "-"), "-")
	name = strings.TrimRight("quiz-"+name[:min(len(name), 40)], "-") // „quiz-“ vorn: „con.txt“ geht unter Windows nicht
	for i := 1; ; i++ {
		datei := name + ".txt"
		if i > 1 {
			datei = fmt.Sprintf("%s-%d.txt", name, i)
		}
		if _, err := os.Lstat(filepath.Join(s.quizOrdner, datei)); os.IsNotExist(err) {
			return datei
		}
	}
}

var hochgeladen = regexp.MustCompile(`^(bild|ton)-[0-9a-f]{20}\.[a-z0-9]+$`)

// dateienAufraeumen löscht hochgeladene Bilder und Töne, die weder ein Quiz noch der Fragenpool nennt. Von Hand abgelegte bleiben,
// ebenso Dateien des letzten Tages: Sie können zu einem noch nicht gespeicherten Quiz gehören.
func (s *Server) dateienAufraeumen() {
	var alt []string // Pfade
	for _, unter := range []string{quiz.BilderOrdner, quiz.TonOrdner} {
		ordner := filepath.Join(s.quizOrdner, unter)
		inhalt, _ := os.ReadDir(ordner)
		for _, d := range inhalt {
			info, err := d.Info()
			if err == nil && hochgeladen.MatchString(d.Name()) && time.Since(info.ModTime()) > 24*time.Hour {
				alt = append(alt, filepath.Join(ordner, d.Name()))
			}
		}
	}
	if len(alt) == 0 {
		return
	}
	// Rohtext statt Quiz: Auch eine Datei mit Fehlern kann eine davon noch brauchen
	var genannt strings.Builder
	dateien, err := os.ReadDir(s.quizOrdner)
	if err != nil {
		return
	}
	for _, d := range dateien {
		if d.IsDir() {
			continue
		}
		roh, err := os.ReadFile(filepath.Join(s.quizOrdner, d.Name()))
		if err != nil {
			return
		}
		genannt.Write(roh)
	}
	pool, err := os.ReadFile(s.daneben(poolDatei))
	if err != nil && !os.IsNotExist(err) {
		return
	}
	genannt.Write(pool)
	if s.spiel != nil {
		genannt.Write(quiz.Schreiben(s.spiel.Quiz))
	}
	for _, pfad := range alt {
		if !strings.Contains(genannt.String(), filepath.Base(pfad)) {
			os.Remove(pfad)
		}
	}
}

// ablegen speichert eine hochgeladene Datei unter ihrer Prüfsumme. Zweimal dasselbe belegt nur einmal Platz.
func (s *Server) ablegen(unterordner, vorn, endung string, roh []byte) (string, error) {
	ordner := filepath.Join(s.quizOrdner, unterordner)
	name := vorn + pruefsumme(roh)[:20] + endung
	if err := os.MkdirAll(ordner, 0o755); err != nil {
		return "", err
	}
	return name, dateiSchreiben(filepath.Join(ordner, name), roh)
}
