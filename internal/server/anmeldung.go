package server

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"time"

	"klassenquiz/internal/zufall"
)

const (
	keksLehrkraft   = "klassenquiz_lehrkraft"
	keksSchueler    = "klassenquiz_schueler"
	maxFehlversuche = 5
	sperrzeit       = 30 * time.Second
)

type versuche struct {
	anzahl int
	bis    time.Time
}

func keks(r *http.Request, name string) string {
	if c, err := r.Cookie(name); err == nil {
		return c.Value
	}
	return ""
}

func keksSetzen(w http.ResponseWriter, name, wert string) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: wert, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

// ---------- Lehrkraft ----------

// angemeldet braucht die gehaltene Sperre. Nach einer neuen PIN gelten alte Anmeldungen mit PIN nicht mehr.
func (s *Server) angemeldet(r *http.Request) bool {
	l, ok := s.sitzungen[keks(r, keksLehrkraft)]
	if !l.bis.IsZero() {
		return time.Now().Before(l.bis)
	}
	return ok && l.pinKennung != "" && l.pinKennung == s.pin.Kennung()
}

// nurLehrkraft prüft die Anmeldung und hält während der Aktion die Sperre.
func (s *Server) nurLehrkraft(aktion http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		darf := s.angemeldet(r)
		s.mu.Unlock()
		if !darf {
			ablehnen(w, http.StatusUnauthorized, "Bitte neu anmelden.")
			return
		}
		// Ohne Sperre lesen: Ein langsam hochgeladenes Bild soll kein laufendes Quiz anhalten
		inhalt, err := io.ReadAll(r.Body)
		if err != nil {
			text := "Die Anfrage kam nicht vollständig an."
			if zuGross := (*http.MaxBytesError)(nil); errors.As(err, &zuGross) {
				text = "Das ist zu groß zum Speichern."
			}
			ablehnen(w, http.StatusBadRequest, text)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(inhalt))
		s.mu.Lock()
		defer s.mu.Unlock()
		aktion(w, r)
	}
}

func (s *Server) anmelden(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Pin, Schluessel string }
	if !lesen(w, r, &ein) {
		return
	}
	if ein.Schluessel != "" {
		s.mu.Lock()
		defer s.mu.Unlock()
		// Der Schlüssel kommt beim Start mit dem Browserfenster und gilt einmal
		if s.Startschluessel == "" || ein.Schluessel != s.Startschluessel {
			ablehnen(w, http.StatusUnauthorized, "Bitte mit der PIN anmelden.")
			return
		}
		s.Startschluessel = ""
		s.sitzungAnlegen(w)
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if err := s.versuchZaehlen(ip); err != nil {
		ablehnen(w, http.StatusTooManyRequests, err.Error())
		return
	}
	if !s.pin.Pruefen(ein.Pin) { // ohne Sperre: Das Rechnen dauert absichtlich etwas
		ablehnen(w, http.StatusUnauthorized, "Diese PIN stimmt nicht.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.fehlversuch, ip)
	s.sitzungAnlegen(w)
}

// versuchZaehlen zählt vor der Prüfung, damit auch gleichzeitige Versuche nicht durchrutschen.
func (s *Server) versuchZaehlen(ip string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	jetzt := time.Now()
	v := s.fehlversuch[ip]
	if v == nil {
		v = &versuche{}
		s.fehlversuch[ip] = v
	}
	if v.anzahl >= maxFehlversuche {
		if jetzt.Before(v.bis) {
			return errors.New("Zu viele Versuche. Bitte eine halbe Minute warten.")
		}
		v.anzahl = 0
	}
	v.anzahl++
	v.bis = jetzt.Add(sperrzeit)
	return nil
}

func (s *Server) sitzungAnlegen(w http.ResponseWriter) {
	token := zufall.Text()
	s.sitzungen[token] = lehrSitzung{pinKennung: s.pin.Kennung()}
	keksSetzen(w, keksLehrkraft, token)
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) abmelden(w http.ResponseWriter, r *http.Request) {
	delete(s.sitzungen, keks(r, keksLehrkraft))
	s.melden()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}
