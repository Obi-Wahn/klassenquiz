package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Quizze kopieren und mit Kollegen austauschen.
//
// Eine Austauschdatei ist ein ZIP mit quiz.txt und den Bildern im Ordner bilder. Sie heißt
// .klassenquiz, weil Safari auf dem Mac heruntergeladene .zip-Dateien gleich auspackt.
const (
	austauschEndung = ".klassenquiz"
	austauschQuiz   = "quiz.txt"
	maxAustausch    = 64 << 20
)

func (s *Server) quizEintrag(datei string) *quizEintrag {
	liste, _ := quizListe(s.quizOrdner)
	for i := range liste {
		if liste[i].Datei == datei {
			return &liste[i]
		}
	}
	return nil
}

// neuAblegen speichert ein Quiz unter einem freien Namen und antwortet mit Datei und Titel.
func (s *Server) neuAblegen(w http.ResponseWriter, q *Quiz) {
	datei := s.freierName(q.Titel)
	if err := dateiSchreiben(filepath.Join(s.quizOrdner, datei), quizSchreiben(q)); err != nil {
		ablehnen(w, http.StatusInternalServerError, "Das Speichern hat nicht geklappt: "+err.Error())
		return
	}
	s.melden()
	antworten(w, http.StatusOK, map[string]string{"datei": datei, "titel": q.Titel})
}

func (s *Server) quizKopieren(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Datei string }
	if !lesen(w, r, &ein) {
		return
	}
	e := s.quizEintrag(ein.Datei)
	if e == nil || !e.Lesbar {
		ablehnen(w, http.StatusNotFound, "Dieses Quiz gibt es nicht (mehr) oder es enthält einen Fehler.")
		return
	}
	titel := map[string]bool{}
	liste, _ := quizListe(s.quizOrdner)
	for _, anderes := range liste {
		titel[anderes.Titel] = true
	}
	neu := e.Titel + " (Kopie)"
	for i := 2; titel[neu]; i++ {
		neu = fmt.Sprintf("%s (Kopie %d)", e.Titel, i)
	}
	e.quiz.Titel = neu
	s.neuAblegen(w, e.quiz)
}

func (s *Server) quizWeitergeben(w http.ResponseWriter, r *http.Request) {
	e := s.quizEintrag(r.URL.Query().Get("datei"))
	if e == nil || e.Fehler != "" {
		ablehnen(w, http.StatusNotFound, "Dieses Quiz gibt es nicht (mehr) oder es enthält einen Fehler.")
		return
	}
	var puffer bytes.Buffer
	paket := zip.NewWriter(&puffer)
	ablegen := func(name string, roh []byte) error {
		ziel, err := paket.Create(name)
		if err == nil {
			_, err = ziel.Write(roh)
		}
		return err
	}
	err := ablegen(austauschQuiz, quizSchreiben(e.quiz))
	drin := map[string]bool{}
	for _, f := range e.quiz.Fragen {
		if f.Bild == "" || drin[f.Bild] || err != nil {
			continue
		}
		drin[f.Bild] = true
		var roh []byte
		if roh, _, err = s.bildLesen(f.Bild); err == nil {
			err = ablegen(bilderOrdner+"/"+f.Bild, roh)
		}
	}
	if err == nil {
		err = paket.Close()
	}
	if err != nil {
		ablehnen(w, http.StatusInternalServerError, "Die Datei zum Weitergeben ließ sich nicht erstellen: "+err.Error())
		return
	}
	name := strings.TrimSuffix(e.Datei, filepath.Ext(e.Datei)) + austauschEndung
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("Cache-Control", "no-store")
	w.Write(puffer.Bytes())
}

var errKeineAustauschdatei = errors.New("Das ist keine Quiz-Datei. Möglich sind Dateien mit der Endung " + austauschEndung + " oder .txt.")

// auspacken liest eine Austauschdatei oder eine einzelne Textdatei. bilder ist nil bei einer Textdatei.
func auspacken(roh []byte) (text []byte, bilder map[string][]byte, err error) {
	if !bytes.HasPrefix(roh, []byte("PK\x03\x04")) {
		if bytes.IndexByte(roh, 0) >= 0 {
			return nil, nil, errKeineAustauschdatei
		}
		return roh, nil, nil
	}
	paket, err := zip.NewReader(bytes.NewReader(roh), int64(len(roh)))
	if err != nil {
		return nil, nil, errKeineAustauschdatei
	}
	bilder = map[string][]byte{}
	rest := int64(maxAustausch) // auch ausgepackt: Ein kleines ZIP kann riesig werden
	for _, d := range paket.File {
		name, istBild := strings.CutPrefix(d.Name, bilderOrdner+"/")
		if d.Name != austauschQuiz && (!istBild || !bildnameGueltig(name)) {
			continue
		}
		grenze := int64(maxQuizGroesse)
		if istBild {
			grenze = maxBildGroesse
		}
		quelle, err := d.Open()
		if err != nil {
			return nil, nil, errKeineAustauschdatei
		}
		inhalt, err := io.ReadAll(io.LimitReader(quelle, min(grenze, rest)+1))
		quelle.Close()
		if err != nil {
			return nil, nil, errors.New("Die Datei ist beschädigt. Bitte noch einmal schicken lassen.")
		}
		if int64(len(inhalt)) > min(grenze, rest) {
			return nil, nil, errors.New("Die Datei ist zu groß.")
		}
		rest -= int64(len(inhalt))
		if istBild {
			bilder[name] = inhalt
		} else {
			text = inhalt
		}
	}
	if text == nil {
		return nil, nil, errKeineAustauschdatei
	}
	return text, bilder, nil
}

func (s *Server) quizUebernehmen(w http.ResponseWriter, r *http.Request) {
	roh, err := io.ReadAll(r.Body)
	if err != nil {
		ablehnen(w, http.StatusBadRequest, "Die Datei kam nicht vollständig an.")
		return
	}
	text, bilder, err := auspacken(roh)
	if err != nil {
		ablehnen(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if len(text) > maxQuizGroesse {
		ablehnen(w, http.StatusUnprocessableEntity, "Die Datei ist zu groß.")
		return
	}
	q, err := quizLesen(text)
	if err != nil {
		ablehnen(w, http.StatusUnprocessableEntity, "In dieser Datei steckt ein Fehler: "+err.Error())
		return
	}
	if q.Titel = einzeilig(q.Titel); q.Titel == "" {
		q.Titel = "Quiz ohne Titel"
	}
	// Erst alles prüfen, dann speichern. Bilder bekommen den Namen nach ihrem Inhalt,
	// damit sie kein anderes Bild mit gleichem Namen ersetzen.
	neu := map[string][]byte{}
	for i := range q.Fragen {
		f := &q.Fragen[i]
		if f.Bild == "" {
			continue
		}
		inhalt, da := bilder[f.Bild]
		if !da {
			if _, _, err := s.bildLesen(f.Bild); bilder == nil && err == nil {
				continue // Textdatei, deren Bild schon hier liegt
			}
			ablehnen(w, http.StatusUnprocessableEntity, fmt.Sprintf("Zu Frage %d fehlt das Bild „%s“. Am besten die Datei über „Weitergeben“ erstellen lassen, dann sind die Bilder dabei.", i+1, f.Bild))
			return
		}
		endung := bildtypen[http.DetectContentType(inhalt)]
		if endung == "" {
			ablehnen(w, http.StatusUnprocessableEntity, fmt.Sprintf("Das Bild zu Frage %d ist kein Bild (möglich sind JPG, PNG, WebP und GIF).", i+1))
			return
		}
		f.Bild = "bild-" + pruefsumme(inhalt)[:20] + endung
		neu[f.Bild] = inhalt
	}
	ordner := filepath.Join(s.quizOrdner, bilderOrdner)
	if len(neu) > 0 {
		err = os.MkdirAll(ordner, 0o755)
	}
	for name, inhalt := range neu {
		if err == nil {
			err = dateiSchreiben(filepath.Join(ordner, name), inhalt)
		}
	}
	if err != nil {
		ablehnen(w, http.StatusInternalServerError, "Die Bilder ließen sich nicht speichern: "+err.Error())
		return
	}
	s.neuAblegen(w, q)
}

// faecher nennt dem Editor die Fächer und Klassen, die es schon gibt, als Vorschläge beim Tippen.
func (s *Server) faecher(w http.ResponseWriter, r *http.Request) {
	faecher, klassen := []string{}, []string{}
	merken := func(ziel *[]string, wert string) {
		if wert != "" && !slices.ContainsFunc(*ziel, func(v string) bool { return strings.EqualFold(v, wert) }) {
			*ziel = append(*ziel, wert)
		}
	}
	liste, _ := quizListe(s.quizOrdner)
	for _, e := range liste {
		merken(&faecher, e.Fach)
		merken(&klassen, e.Klasse)
	}
	antworten(w, http.StatusOK, map[string]any{"faecher": faecher, "klassen": klassen})
}
