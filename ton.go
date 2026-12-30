package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	tonOrdner     = "toene" // im Quiz-Ordner
	maxTonGroesse = 20 << 20
)

// tonTyp erkennt, was auch Safari auf dem iPad abspielt. Go selbst erkennt z. B. MP3 ohne ID3 nicht.
func tonTyp(roh []byte) (typ, endung string) {
	switch {
	case len(roh) < 12:
	case string(roh[:4]) == "RIFF" && string(roh[8:12]) == "WAVE":
		return "audio/wav", ".wav"
	case string(roh[:3]) == "ID3":
		return "audio/mpeg", ".mp3"
	case string(roh[4:8]) == "ftyp":
		return "audio/mp4", ".m4a"
	case roh[0] == 0xff && roh[1]&0xf6 == 0xf0:
		return "audio/aac", ".aac"
	case roh[0] == 0xff && roh[1]&0xe6 == 0xe2:
		return "audio/mpeg", ".mp3"
	}
	return "", ""
}

func (s *Server) tonLesen(name string) (roh []byte, typ string, err error) {
	if !dateinameGueltig(name) {
		return nil, "", errors.New("ungültiger Name")
	}
	if roh, err = os.ReadFile(filepath.Join(s.quizOrdner, tonOrdner, name)); err != nil {
		return nil, "", err
	}
	if typ, _ = tonTyp(roh); typ == "" {
		return nil, "", errors.New("kein Ton")
	}
	return roh, typ, nil
}

func (s *Server) tonSenden(w http.ResponseWriter, r *http.Request, name string) {
	roh, typ, err := s.tonLesen(name)
	if err != nil {
		http.Error(w, "Ton nicht gefunden", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(roh)) // Safari verlangt Teilabrufe
}

// tonDerFrage gibt nur den Ton der laufenden Frage heraus, beim Üben den der eigenen.
func (s *Server) tonDerFrage(w http.ResponseWriter, r *http.Request) {
	name := ""
	s.mu.Lock()
	if s.spiel != nil {
		if spiel := s.spiel.zuMarke(r.PathValue("name")); spiel != nil {
			name = spiel.frage().Ton
		}
	}
	s.mu.Unlock()
	s.tonSenden(w, r, name)
}

func (s *Server) tonVorschau(w http.ResponseWriter, r *http.Request) {
	s.tonSenden(w, r, r.URL.Query().Get("name"))
}

func (s *Server) tonHochladen(w http.ResponseWriter, r *http.Request) {
	roh, err := io.ReadAll(r.Body)
	if err != nil {
		ablehnen(w, http.StatusBadRequest, "Der Ton kam nicht vollständig an.")
		return
	}
	_, endung := tonTyp(roh)
	if endung == "" {
		ablehnen(w, http.StatusUnprocessableEntity, "Diese Datei ist kein passender Ton (möglich sind MP3, M4A, AAC und WAV).")
		return
	}
	name, err := s.ablegen(tonOrdner, "ton-", endung, roh)
	if err != nil {
		ablehnen(w, http.StatusInternalServerError, "Der Ton ließ sich nicht speichern: "+err.Error())
		return
	}
	antworten(w, http.StatusOK, map[string]string{"ton": name})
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

// dateienFehlen nennt das erste Bild oder den ersten Ton, den es nicht gibt.
func dateienFehlen(quizOrdner string, f *Frage) error {
	for _, d := range []struct{ name, ordner, was string }{{f.Bild, bilderOrdner, "Das Bild"}, {f.Ton, tonOrdner, "Der Ton"}} {
		if d.name == "" {
			continue
		}
		if info, err := os.Stat(filepath.Join(quizOrdner, d.ordner, d.name)); err != nil || info.IsDir() {
			return fmt.Errorf("%s „%s“ fehlt im Ordner %s", d.was, d.name, d.ordner)
		}
	}
	return nil
}
