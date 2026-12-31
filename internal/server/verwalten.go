package server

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

	"klassenquiz/internal/quiz"
)

// Quizze kopieren und mit Kollegen austauschen.
//
// Eine Austauschdatei ist ein ZIP mit quiz.txt, den Bildern im Ordner bilder und den Tönen im Ordner toene. Sie heißt
// .klassenquiz, weil Safari auf dem Mac heruntergeladene .zip-Dateien gleich auspackt.
const (
	austauschEndung = ".klassenquiz"
	austauschQuiz   = "quiz.txt"
	maxAustausch    = 64 << 20
)

func (s *Server) quizEintrag(datei string) *quiz.Eintrag {
	liste, _ := quiz.Liste(s.quizOrdner)
	for i := range liste {
		if liste[i].Datei == datei {
			return &liste[i]
		}
	}
	return nil
}

// neuAblegen speichert ein Quiz unter einem freien Namen und antwortet mit Datei und Titel.
func (s *Server) neuAblegen(w http.ResponseWriter, q *quiz.Quiz) {
	datei := s.freierName(q.Titel)
	if err := dateiSchreiben(filepath.Join(s.quizOrdner, datei), quiz.Schreiben(q)); err != nil {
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
	liste, _ := quiz.Liste(s.quizOrdner)
	for _, anderes := range liste {
		titel[anderes.Titel] = true
	}
	neu := e.Titel + " (Kopie)"
	for i := 2; titel[neu]; i++ {
		neu = fmt.Sprintf("%s (Kopie %d)", e.Titel, i)
	}
	e.Quiz.Titel = neu
	s.neuAblegen(w, e.Quiz)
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
	err := ablegen(austauschQuiz, quiz.Schreiben(e.Quiz))
	drin := map[string]bool{}
	for _, f := range e.Quiz.Fragen {
		for _, d := range s.dateienVon(&f) {
			pfad := d.ordner + "/" + *d.name
			if *d.name == "" || drin[pfad] || err != nil {
				continue
			}
			drin[pfad] = true
			var roh []byte
			if roh, _, err = d.lesen(*d.name); err == nil {
				err = ablegen(pfad, roh)
			}
		}
	}
	if err == nil {
		err = paket.Close()
	}
	if err != nil {
		ablehnen(w, http.StatusInternalServerError, "Die Datei zum Exportieren ließ sich nicht erstellen: "+err.Error())
		return
	}
	name := strings.TrimSuffix(e.Datei, filepath.Ext(e.Datei)) + austauschEndung
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("Cache-Control", "no-store")
	w.Write(puffer.Bytes())
}

var errKeineAustauschdatei = errors.New("Das ist keine Quiz-Datei. Möglich sind Dateien mit der Endung " + austauschEndung + " oder .txt. Aus Word am besten den Text kopieren und unter „Als Text schreiben“ einfügen.")

// auspacken liest eine Austauschdatei oder eine einzelne Textdatei. dateien enthält Bilder und Töne
// mit Ordner im Namen und ist nil bei einer Textdatei.
func auspacken(roh []byte) (text []byte, dateien map[string][]byte, err error) {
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
	dateien = map[string][]byte{}
	rest := int64(maxAustausch) // auch ausgepackt: Ein kleines ZIP kann riesig werden
	for _, d := range paket.File {
		ordner, name, inOrdner := strings.Cut(d.Name, "/")
		grenze := map[string]int64{quiz.BilderOrdner: maxBildGroesse, quiz.TonOrdner: maxTonGroesse}[ordner]
		if d.Name == austauschQuiz {
			grenze = maxQuizGroesse
		} else if grenze == 0 || !inOrdner || !quiz.DateinameGueltig(name) {
			continue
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
		if inOrdner {
			dateien[d.Name] = inhalt
		} else {
			text = inhalt
		}
	}
	if text == nil {
		return nil, nil, errKeineAustauschdatei
	}
	return text, dateien, nil
}

func (s *Server) quizUebernehmen(w http.ResponseWriter, r *http.Request) {
	roh, err := io.ReadAll(r.Body)
	if err != nil {
		ablehnen(w, http.StatusBadRequest, "Die Datei kam nicht vollständig an.")
		return
	}
	text, dateien, err := auspacken(roh)
	if err != nil {
		ablehnen(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if len(text) > maxQuizGroesse {
		ablehnen(w, http.StatusUnprocessableEntity, "Die Datei ist zu groß.")
		return
	}
	q, err := quiz.Lesen(text)
	if err != nil {
		ablehnen(w, http.StatusUnprocessableEntity, "In dieser Datei steckt ein Fehler: "+err.Error())
		return
	}
	if q.Titel = quiz.Einzeilig(q.Titel); q.Titel == "" {
		q.Titel = "Quiz ohne Titel"
	}
	// Erst alles prüfen, dann speichern. Bilder und Töne bekommen den Namen nach ihrem Inhalt,
	// damit sie keine andere Datei mit gleichem Namen ersetzen.
	neu := map[string][]byte{}
	for i := range q.Fragen {
		for _, d := range s.dateienVon(&q.Fragen[i]) {
			if *d.name == "" {
				continue
			}
			inhalt, da := dateien[d.ordner+"/"+*d.name]
			if !da {
				if _, _, err := d.lesen(*d.name); dateien == nil && err == nil {
					continue // Textdatei, deren Bild oder Ton schon hier liegt
				}
				ablehnen(w, http.StatusUnprocessableEntity, fmt.Sprintf("Zu Frage %d fehlt %s „%s“. Am besten die Datei mit „Exportieren“ erstellen lassen, dann ist alles dabei.", i+1, d.was, *d.name))
				return
			}
			endung := d.endung(inhalt)
			if endung == "" {
				ablehnen(w, http.StatusUnprocessableEntity, fmt.Sprintf("Zu Frage %d: %s ist keine passende Datei (möglich sind %s).", i+1, d.was, d.moeglich))
				return
			}
			*d.name = d.vorn + pruefsumme(inhalt)[:20] + endung
			neu[filepath.Join(s.quizOrdner, d.ordner, *d.name)] = inhalt
		}
	}
	for pfad, inhalt := range neu {
		if err == nil {
			err = os.MkdirAll(filepath.Dir(pfad), 0o755)
		}
		if err == nil {
			err = dateiSchreiben(pfad, inhalt)
		}
	}
	if err != nil {
		ablehnen(w, http.StatusInternalServerError, "Die Bilder und Töne ließen sich nicht speichern: "+err.Error())
		return
	}
	s.neuAblegen(w, q)
}

// beilage ist ein Bild oder Ton zu einer Frage. name zeigt auf das Feld der Frage.
type beilage struct {
	name                        *string
	ordner, vorn, was, moeglich string
	lesen                       func(string) ([]byte, string, error)
	endung                      func([]byte) string
}

func (s *Server) dateienVon(f *quiz.Frage) []beilage {
	return []beilage{
		{&f.Bild, quiz.BilderOrdner, "bild-", "das Bild", "JPG, PNG, WebP und GIF", s.bildLesen,
			func(roh []byte) string { return bildtypen[http.DetectContentType(roh)] }},
		{&f.Ton, quiz.TonOrdner, "ton-", "der Ton", "MP3, M4A, AAC und WAV", s.tonLesen,
			func(roh []byte) string { _, endung := tonTyp(roh); return endung }},
	}
}

// quizListe nennt dem Editor die Quizze, aus denen sich Fragen übernehmen lassen.
func (s *Server) quizListe(w http.ResponseWriter, r *http.Request) {
	liste, _ := quiz.Liste(s.quizOrdner)
	antworten(w, http.StatusOK, map[string]any{"quizze": slices.DeleteFunc(liste, func(e quiz.Eintrag) bool { return !e.Lesbar })})
}

// faecher nennt dem Editor die Fächer und Klassen, die es schon gibt, als Vorschläge beim Tippen.
func (s *Server) faecher(w http.ResponseWriter, r *http.Request) {
	faecher, klassen := []string{}, []string{}
	merken := func(ziel *[]string, wert string) {
		if wert != "" && !slices.ContainsFunc(*ziel, func(v string) bool { return strings.EqualFold(v, wert) }) {
			*ziel = append(*ziel, wert)
		}
	}
	liste, _ := quiz.Liste(s.quizOrdner)
	for _, e := range liste {
		merken(&faecher, e.Fach)
		merken(&klassen, e.Klasse)
	}
	antworten(w, http.StatusOK, map[string]any{"faecher": faecher, "klassen": klassen})
}
