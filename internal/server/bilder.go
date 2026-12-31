package server

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"klassenquiz/internal/quiz"
)

// ---------- Bilder ----------

var bildtypen = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif"}

func (s *Server) bildLesen(name string) (roh []byte, typ string, err error) {
	if !quiz.DateinameGueltig(name) {
		return nil, "", errors.New("ungültiger Bildname")
	}
	if roh, err = os.ReadFile(filepath.Join(s.quizOrdner, quiz.BilderOrdner, name)); err != nil {
		return nil, "", err
	}
	typ = http.DetectContentType(roh)
	if bildtypen[typ] == "" {
		return nil, "", errors.New("kein Bild")
	}
	return roh, typ, nil
}

func (s *Server) bildSenden(w http.ResponseWriter, name string) {
	roh, typ, err := s.bildLesen(name)
	if err != nil {
		http.Error(w, "Bild nicht gefunden", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Write(roh)
}

// bildDerFrage zeigt der Klasse nur das Bild der laufenden Frage, beim Üben das der eigenen.
func (s *Server) bildDerFrage(w http.ResponseWriter, r *http.Request) {
	name := ""
	var sichtbar []int
	s.mu.Lock()
	if runde := s.spielZuMarke(r.PathValue("name")); runde != nil {
		name, sichtbar = runde.Frage().Bild, runde.Sichtbar()
	}
	s.mu.Unlock()
	if sichtbar != nil {
		roh, _, err := s.bildLesen(name)
		if err == nil {
			roh, err = s.verdeckteBilder.holen(name, roh, sichtbar)
		}
		if err != nil { // nie ersatzweise das ganze Bild zeigen
			http.Error(w, "Bild nicht lesbar", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "private, max-age=3600") // die Zahl der Teile steht in der Adresse
		w.Write(roh)
		return
	}
	s.bildSenden(w, name)
}

func (s *Server) bildVorschau(w http.ResponseWriter, r *http.Request) {
	s.bildSenden(w, r.URL.Query().Get("name"))
}

func (s *Server) bildHochladen(w http.ResponseWriter, r *http.Request) {
	roh, err := io.ReadAll(r.Body)
	if err != nil {
		ablehnen(w, http.StatusBadRequest, "Das Bild kam nicht vollständig an.")
		return
	}
	endung := bildtypen[http.DetectContentType(roh)]
	if endung == "" {
		ablehnen(w, http.StatusUnprocessableEntity, "Diese Datei ist kein Bild (möglich sind JPG, PNG, WebP und GIF).")
		return
	}
	name, err := s.ablegen(quiz.BilderOrdner, "bild-", endung, roh)
	if err != nil {
		ablehnen(w, http.StatusInternalServerError, "Das Bild ließ sich nicht speichern: "+err.Error())
		return
	}
	antworten(w, http.StatusOK, map[string]string{"bild": name})
}
