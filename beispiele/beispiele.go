// Package beispiele enthält die Quizze, die beim ersten Start im Quiz-Ordner landen.
package beispiele

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed *.txt bilder toene
var dateien embed.FS

// Anlegen legt den Quiz-Ordner beim ersten Start mit Beispielen an.
// Gibt es ihn schon, bleibt er unverändert, auch wenn er leer ist.
func Anlegen(ordner string) error {
	if _, err := os.Stat(ordner); err == nil || !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return fs.WalkDir(dateien, ".", func(pfad string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		ziel := filepath.Join(ordner, filepath.FromSlash(pfad))
		if d.IsDir() {
			return os.MkdirAll(ziel, 0o755)
		}
		roh, err := dateien.ReadFile(pfad)
		if err != nil {
			return err
		}
		return os.WriteFile(ziel, roh, 0o644)
	})
}
