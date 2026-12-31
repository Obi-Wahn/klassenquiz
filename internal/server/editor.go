package server

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"klassenquiz/internal/quiz"
)

const (
	maxQuizGroesse = 1 << 20
	maxBildGroesse = 8 << 20
)

// quizPfad lässt nur Dateien zu, die auch in der Liste stehen.
func (s *Server) quizPfad(datei string) (string, bool) {
	liste, _ := quiz.Liste(s.quizOrdner)
	for _, e := range liste {
		if e.Datei == datei {
			return filepath.Join(s.quizOrdner, datei), true
		}
	}
	return "", false
}

const quizFehlt = "Dieses Quiz gibt es nicht mehr."

func (s *Server) quizLaden(w http.ResponseWriter, r *http.Request) {
	datei := r.URL.Query().Get("datei")
	pfad, da := s.quizPfad(datei)
	if !da {
		ablehnen(w, http.StatusNotFound, quizFehlt)
		return
	}
	roh, err := os.ReadFile(pfad)
	if err != nil {
		ablehnen(w, http.StatusInternalServerError, "Die Datei ist nicht lesbar: "+err.Error())
		return
	}
	q, err := quiz.Lesen(roh)
	if err != nil {
		ablehnen(w, http.StatusConflict, "In der Datei "+datei+" steckt ein Fehler. Bitte dort beheben: "+err.Error())
		return
	}
	e := quiz.EingabeAus(q)
	e.Datei, e.Stand = datei, pruefsumme(roh)
	if e.Titel == "" {
		e.Titel = strings.TrimSuffix(datei, filepath.Ext(datei))
	}
	antworten(w, http.StatusOK, e)
}

// quizAus prüft, was der Editor schickt. Liegt ein Fehler an einer Frage, ist nr ihre Stelle, sonst -1.
func (s *Server) quizAus(ein *quiz.Eingabe, mitDateien bool) (q *quiz.Quiz, nr int, err error) {
	q = &quiz.Quiz{Titel: quiz.Einzeilig(ein.Titel), Fach: quiz.Einzeilig(ein.Fach), Klasse: quiz.KlasseSaeubern(ein.Klasse), Notizen: quiz.NotizenSaeubern(ein.Notizen), Zeit: ein.Zeit, OhneTempo: ein.OhneTempo}
	if q.Zeit != 0 && !quiz.ZeitGueltig(q.Zeit) {
		return nil, -1, fmt.Errorf("%w.", quiz.ErrZeit)
	}
	for i := range ein.Fragen {
		f, err := ein.Fragen[i].Frage()
		if err == nil && mitDateien && f.Bild != "" {
			if _, _, fehler := s.bildLesen(f.Bild); fehler != nil {
				err = errors.New("Das Bild fehlt. Bitte neu auswählen")
			}
		}
		if err == nil && mitDateien && f.Ton != "" {
			if _, _, fehler := s.tonLesen(f.Ton); fehler != nil {
				err = errors.New("Der Ton fehlt. Bitte neu auswählen")
			}
		}
		if err != nil {
			return nil, i, err
		}
		f.Zuordnung = quiz.Zuordnung{} // gehört zum Fragenpool, das Quiz hat seine eigene
		q.Fragen = append(q.Fragen, *f)
	}
	return q, -1, nil
}

func (s *Server) quizSpeichern(w http.ResponseWriter, r *http.Request) {
	var ein quiz.Eingabe
	if !lesen(w, r, &ein) {
		return
	}
	q, nr, err := s.quizAus(&ein, true)
	if err != nil && nr >= 0 {
		antworten(w, http.StatusUnprocessableEntity, map[string]any{"fehler": err.Error(), "frage": nr})
		return
	}
	if err != nil {
		ablehnen(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if q.Titel == "" {
		ablehnen(w, http.StatusUnprocessableEntity, "Bitte gib dem Quiz einen Titel.")
		return
	}
	if len(q.Fragen) == 0 {
		ablehnen(w, http.StatusUnprocessableEntity, "Das Quiz braucht mindestens eine Frage.")
		return
	}

	pfad := ""
	if ein.Datei == "" {
		ein.Datei = s.freierName(q.Titel)
		pfad = filepath.Join(s.quizOrdner, ein.Datei)
	} else {
		var da bool
		if pfad, da = s.quizPfad(ein.Datei); !da {
			ablehnen(w, http.StatusNotFound, quizFehlt)
			return
		}
		alt, err := os.ReadFile(pfad)
		if err != nil || pruefsumme(alt) != ein.Stand {
			ablehnen(w, http.StatusConflict, "Dieses Quiz wurde inzwischen an anderer Stelle geändert. Öffne es neu, damit nichts verloren geht.")
			return
		}
	}
	roh := quiz.Schreiben(q)
	if err := dateiSchreiben(pfad, roh); err != nil {
		ablehnen(w, http.StatusInternalServerError, "Das Speichern hat nicht geklappt: "+err.Error())
		return
	}
	s.dateienAufraeumen()
	s.melden()
	antworten(w, http.StatusOK, map[string]string{"datei": ein.Datei, "stand": pruefsumme(roh)})
}

func (s *Server) quizLoeschen(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Datei string }
	if !lesen(w, r, &ein) {
		return
	}
	pfad, da := s.quizPfad(ein.Datei)
	if da {
		if err := os.Remove(pfad); err != nil {
			ablehnen(w, http.StatusInternalServerError, "Das Löschen hat nicht geklappt: "+err.Error())
			return
		}
		s.dateienAufraeumen()
	}
	s.melden()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}
