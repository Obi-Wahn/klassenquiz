package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"klassenquiz/internal/quiz"
	"klassenquiz/internal/spiel"
)

// ---------- Live-Verbindungen (Server-Sent Events) ----------

// melden weckt alle Live-Verbindungen. Nur mit gehaltener Sperre aufrufen.
func (s *Server) melden() {
	s.automatikPlanen()
	s.wecken()
}

// wecken schickt allen die neue Ansicht, ohne die Wartezeiten des laufenden Quiz anzufassen.
func (s *Server) wecken() {
	for h := range s.hoerer {
		select {
		case h <- struct{}{}:
		default: // ist schon geweckt
		}
	}
}

const (
	pulsAbstand  = 10 * time.Second
	schreibfrist = 15 * time.Second
)

// live schickt die Ansicht sofort und danach immer, wenn sie sich geändert hat.
// bauen läuft mit gehaltener Sperre.
func (s *Server) live(w http.ResponseWriter, r *http.Request, bauen func() spiel.Ansicht) {
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	steuerung := http.NewResponseController(w)

	wecker := make(chan struct{}, 1)
	s.mu.Lock()
	s.hoerer[wecker] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.hoerer, wecker)
		s.mu.Unlock()
	}()

	puls := time.NewTicker(pulsAbstand)
	defer puls.Stop()
	letzte := ""
	for erstes := true; ; erstes = false {
		s.mu.Lock()
		roh, _ := json.Marshal(bauen())
		s.mu.Unlock()
		nachricht := "event: puls\ndata: 1\n\n" // daran merken die Geräte, dass die Verbindung lebt
		neu := string(roh) != letzte
		if neu {
			letzte = string(roh)
			nachricht = uhrzeit() + "data: " + letzte + "\n\n"
		}
		steuerung.SetWriteDeadline(time.Now().Add(schreibfrist))
		if neu || erstes {
			if _, err := w.Write([]byte(nachricht)); err != nil || steuerung.Flush() != nil {
				return
			}
		}
		select {
		case <-r.Context().Done():
			return
		case <-wecker:
		case <-puls.C:
			steuerung.SetWriteDeadline(time.Now().Add(schreibfrist))
			if _, err := w.Write([]byte(uhrzeit() + "event: puls\ndata: 1\n\n")); err != nil || steuerung.Flush() != nil {
				return
			}
		}
	}
}

func (s *Server) schuelerLive(w http.ResponseWriter, r *http.Request) {
	token := keks(r, keksSchueler)
	var ich *spiel.Teilnehmer // kann erst während der Verbindung dazukommen, siehe vorDemBeitritt
	bin := func(t *spiel.Teilnehmer) {
		if t == ich {
			return
		}
		if ich != nil {
			ich.Verbunden--
			ich.Getrennt = time.Now()
		}
		if t != nil {
			t.Verbunden++
		}
		ich = t
		s.melden()
	}
	defer func() {
		s.mu.Lock()
		bin(nil)
		s.mu.Unlock()
	}()
	s.live(w, r, func() spiel.Ansicht {
		if s.spiel != nil {
			if t := s.spiel.NachToken(token); t != nil {
				bin(t)
				a := s.spiel.Seite(t)
				a.Effekte = s.effekte.Bilder
				return a
			}
		}
		a, t := s.vorDemBeitritt(token)
		bin(t)
		return a
	})
}

func (s *Server) beamerLive(w http.ResponseWriter, r *http.Request) {
	s.live(w, r, func() spiel.Ansicht {
		if s.spiel == nil {
			if e := s.einreichung; e.Offen {
				return spiel.Ansicht{Phase: "einreichen", Titel: e.Zuordnung.String(), Code: e.Code, Anzahl: len(e.Fragen), Adresse: s.adresse(r, einreichSeite), Toene: s.effekte.Toene}
			}
			return spiel.Ansicht{Phase: "bereit", Toene: s.effekte.Toene, Effekte: s.effekte.Bilder}
		}
		a := s.spiel.BeamerAnsicht()
		a.Toene, a.Effekte = s.effekte.Toene, s.effekte.Bilder
		a.Adresse = s.adresse(r, "/schueler")
		return a
	})
}

func (s *Server) lehrkraftLive(w http.ResponseWriter, r *http.Request) {
	s.live(w, r, func() spiel.Ansicht {
		if !s.angemeldet(r) {
			return spiel.Ansicht{Phase: "anmelden"}
		}
		if s.spiel == nil {
			a := spiel.Ansicht{Phase: "bereit", Ordner: s.quizOrdner,
				Eingereicht: len(s.einreichung.Fragen), Einreichen: s.einreichung.Offen,
				Konto: s.sitzungen[keks(r, keksLehrkraft)].konto}
			liste, err := quiz.Liste(s.quizOrdner)
			if err != nil {
				a.Fehler = "Der Ordner mit den Quizzen ist nicht lesbar: " + err.Error()
			}
			a.Quizze = liste
			return a
		}
		a := s.spiel.LehrkraftAnsicht()
		a.Toene, a.Effekte = s.effekte.Toene, s.effekte.Bilder
		a.Adresse = s.adresse(r, "/schueler")
		a.Pausiert = s.spiel.Automatik.Pausiert
		a.AutoAufloesen, a.AutoWeiter = s.effekte.Aufloesen, s.effekte.Weiter
		l := s.sitzungen[keks(r, keksLehrkraft)]
		a.Klassen, a.KlasseID, a.Konto = l.klassen, s.spiel.Klasse.ID, l.konto
		return a
	})
}

// ---------- Im Server ----------

// uhrzeit schickt den Geräten die Zeit des Servers. Ihre eigenen Uhren gehen oft falsch.
func uhrzeit() string { return fmt.Sprintf("event: uhr\ndata: %d\n\n", time.Now().UnixMilli()) }
