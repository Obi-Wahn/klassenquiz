package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"klassenquiz/internal/quiz"
	"klassenquiz/internal/spiel"
	"klassenquiz/internal/zufall"
)

// Anmeldung über die Schulapp-Zentrale. Sie gibt dem Quiz beim Start ein Geheimnis mit und hängt beim
// Öffnen einen damit unterschriebenen Einmal-Schlüssel an die Adresse (#zentrale=…):
//
//	base64url(JSON) "." base64url(HMAC-SHA256(Geheimnis, base64url(JSON)))
//
// Er sagt, wer kommt und für welche Klassen, gilt eine Minute und nur einmal. PIN und Code vom Beamer
// bleiben daneben gültig. Alles hier liegt nur im Arbeitsspeicher.
const (
	zentraleUmgebung = "ZENTRALE_SCHLUESSEL"             // gilt für alle Apps der Zentrale
	zentraleFrueher  = "KLASSENQUIZ_ZENTRALE_SCHLUESSEL" // so heißt es bei einer älteren Zentrale
	minGeheimnis     = 32                                // kürzer: zählt nicht, das Quiz läuft ohne Zentrale
	zentraleApp      = "klassenquiz"
	zentraleVersion  = 1
	zentraleDauer    = 12 * time.Hour // so lange gilt auch die Anmeldung in der Zentrale
)

// ZentraleGeheimnis liest das Geheimnis der Zentrale aus der Umgebung, "" ohne Zentrale.
func ZentraleGeheimnis() string {
	for _, name := range []string{zentraleUmgebung, zentraleFrueher} {
		if g := strings.TrimSpace(os.Getenv(name)); len(g) >= minGeheimnis {
			return g
		}
	}
	return ""
}

type zentraleInhalt struct {
	V       int            `json:"v"`
	App     string         `json:"app"`
	Rolle   string         `json:"rolle"`
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Klassen []spiel.Klasse `json:"klassen"`
	Exp     int64          `json:"exp"`
	N       string         `json:"n"`
}

// lehrSitzung gilt mit PIN bis zur nächsten neuen PIN, aus der Zentrale eine feste Zeit.
type lehrSitzung struct {
	pinKennung string
	bis        time.Time
	klassen    []spiel.Klasse // nur aus der Zentrale
	konto      *spiel.Konto   // nur aus der Zentrale
}

// kindSitzung ist ein Gerät, das über die Zentrale kam. Ihr Token ist auch das des Teilnehmers.
// Ohne Kinderliste kennt die Zentrale nur die Klasse, dann sind id und name leer.
type kindSitzung struct {
	id, name string
	klasse   spiel.Klasse
	bis      time.Time
}

var errSchluessel = errors.New("Die Anmeldung aus der Schulapp-Zentrale gilt nicht mehr. Öffne das Klassenquiz dort noch einmal.")

// schluesselPruefen braucht die gehaltene Sperre und verbraucht den Schlüssel.
func (s *Server) schluesselPruefen(text string) (*zentraleInhalt, error) {
	teil, sig, ok := strings.Cut(text, ".")
	if s.Geheimnis == "" || !ok {
		return nil, errSchluessel
	}
	ist, err := base64.RawURLEncoding.DecodeString(sig)
	mac := hmac.New(sha256.New, []byte(s.Geheimnis))
	mac.Write([]byte(teil))
	if err != nil || !hmac.Equal(ist, mac.Sum(nil)) {
		return nil, errSchluessel
	}
	roh, err := base64.RawURLEncoding.DecodeString(teil)
	var z zentraleInhalt
	if err != nil || json.Unmarshal(roh, &z) != nil {
		return nil, errSchluessel
	}
	jetzt := time.Now().Unix()
	for n, exp := range s.verbraucht {
		if exp < jetzt {
			delete(s.verbraucht, n)
		}
	}
	if _, schon := s.verbraucht[z.N]; schon || z.N == "" || z.V != zentraleVersion || z.App != zentraleApp || z.Exp < jetzt {
		return nil, errSchluessel
	}
	s.verbraucht[z.N] = z.Exp
	return &z, nil
}

func (s *Server) zentraleAnmelden(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Key string }
	if !lesen(w, r, &ein) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	z, err := s.schluesselPruefen(ein.Key)
	if err != nil {
		ablehnen(w, http.StatusUnauthorized, err.Error())
		return
	}
	s.abgelaufeneLoeschen()
	bis := time.Now().Add(zentraleDauer)
	token := zufall.Text()
	switch {
	case z.Rolle == "lehrkraft" || z.Rolle == "admin":
		s.sitzungen[token] = lehrSitzung{bis: bis, klassen: z.Klassen, konto: &spiel.Konto{Name: strings.TrimSpace(z.Name), Admin: z.Rolle == "admin"}}
		keksSetzen(w, keksLehrkraft, token)
	case len(z.Klassen) == 1 && (z.Rolle == "klasse" || z.Rolle == "kind" && z.ID != "" && quiz.NameSaeubern(z.Name) != ""):
		k := &kindSitzung{klasse: z.Klassen[0], bis: bis}
		if z.Rolle == "kind" {
			k.id, k.name = z.ID, quiz.NameSaeubern(z.Name)
			s.kindUmziehen(k, token)
		}
		s.kinder[token] = k
		keksSetzen(w, keksSchueler, token)
	default:
		ablehnen(w, http.StatusForbidden, errSchluessel.Error())
		return
	}
	s.melden()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

// kindUmziehen: Öffnet ein Kind das Quiz noch einmal, auch auf einem anderen Gerät, spielt es dort
// mit seinen Punkten weiter. Das alte Gerät ist abgemeldet.
func (s *Server) kindUmziehen(k *kindSitzung, token string) {
	for alt, vorher := range s.kinder {
		if vorher.id != k.id || vorher.klasse.ID != k.klasse.ID {
			continue
		}
		if s.spiel != nil {
			if t := s.spiel.NachToken(alt); t != nil {
				t.Token = token
			}
		}
		delete(s.kinder, alt)
	}
}

func (s *Server) abgelaufeneLoeschen() {
	jetzt := time.Now()
	for token, l := range s.sitzungen {
		if !l.bis.IsZero() && jetzt.After(l.bis) {
			delete(s.sitzungen, token)
		}
	}
	for token, k := range s.kinder {
		if jetzt.After(k.bis) {
			delete(s.kinder, token)
		}
	}
}

// zentraleAbmelden: „Alle abmelden“ in der Zentrale. Wer gerade mitspielt, bleibt bis zum Ende des Quiz.
func (s *Server) zentraleAbmelden(w http.ResponseWriter, r *http.Request) {
	var ein struct{ Key string }
	if !lesen(w, r, &ein) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	z, err := s.schluesselPruefen(ein.Key)
	if err != nil || z.Rolle != "abmelden" {
		ablehnen(w, http.StatusUnauthorized, errSchluessel.Error())
		return
	}
	for token, k := range s.kinder {
		if slices.ContainsFunc(z.Klassen, func(kl spiel.Klasse) bool { return kl.ID == k.klasse.ID }) {
			delete(s.kinder, token)
		}
	}
	s.melden()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

// kindAbmelden: Am geteilten iPad sitzt jetzt ein anderes Kind.
func (s *Server) kindAbmelden(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	token := keks(r, keksSchueler)
	if s.kinder[token] != nil {
		delete(s.kinder, token)
		if s.spiel != nil {
			if t := s.spiel.NachToken(token); t != nil && s.spiel.Phase == spiel.PhaseWarten {
				s.spiel.Entfernen(t.ID)
			} else if t != nil {
				t.Token = zufall.Text() // die Punkte bleiben in der Tabelle
			}
		}
		s.melden()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) kindVon(token string) *kindSitzung {
	if k := s.kinder[token]; k != nil && time.Now().Before(k.bis) {
		return k
	}
	return nil
}

// OhneCode: Spielt gerade die Klasse dieses Kindes?
func (s *Server) ohneCode(k *kindSitzung) bool {
	return k != nil && s.spiel != nil && s.spiel.Klasse.ID != "" && s.spiel.Klasse.ID == k.klasse.ID
}

// vorDemBeitritt ist die Seite eines Geräts, das noch nicht mitspielt. Kinder aus der Kinderliste
// nimmt sie gleich auf, wenn ihre Klasse spielt: Dafür muss ihre Seite offen sein.
func (s *Server) vorDemBeitritt(token string) (spiel.Ansicht, *spiel.Teilnehmer) {
	a := spiel.Ansicht{Phase: "beitreten", Einreichen: s.einreichung.Offen}
	if s.spiel != nil {
		if name := s.spiel.RueckkehrName(token); name != "" {
			a.Weg, a.Name = "rueckkehr", name
			return a, nil
		}
	}
	k := s.kindVon(token)
	if k == nil {
		return a, nil
	}
	a.Name, a.Klasse = k.name, k.klasse.Name
	switch {
	case s.spiel == nil || s.spiel.Vorbei():
		a.Weg = "warten"
	case k.name == "" && s.ohneCode(k):
		a.Weg = "name"
	case k.name == "":
		a.Weg = "" // Code und Name wie ohne Zentrale
	case s.ohneCode(k) && !s.spiel.Entfernt[k.id]:
		t, err := s.spiel.KindBeitreten(k.id, k.name, token)
		if err == nil {
			t.OhneCode = true
			s.melden()
			return s.spiel.Seite(t), t
		}
		a.Weg, a.Fehler = "warten", err.Error()
	default:
		a.Weg = "code"
	}
	return a, nil
}

// klasseWaehlen legt fest, welche Klasse ohne Code hineinkommt. Leer: nur mit Code.
func (s *Server) klasseWaehlen(w http.ResponseWriter, r *http.Request) {
	var ein struct{ ID string }
	if !lesen(w, r, &ein) {
		return
	}
	if s.spiel == nil {
		ablehnen(w, http.StatusConflict, "Gerade läuft kein Quiz.")
		return
	}
	var neu spiel.Klasse
	if ein.ID != "" {
		klassen := s.sitzungen[keks(r, keksLehrkraft)].klassen
		i := slices.IndexFunc(klassen, func(k spiel.Klasse) bool { return k.ID == ein.ID })
		if i < 0 {
			ablehnen(w, http.StatusForbidden, "Diese Klasse gehört nicht zu deinem Konto.")
			return
		}
		neu = klassen[i]
	}
	if neu.ID != s.spiel.Klasse.ID && s.spiel.Phase == spiel.PhaseWarten {
		// Vertippt? Dann gehen die Kinder der falschen Klasse wieder hinaus, wer den Code hatte, bleibt.
		s.spiel.Teilnehmer = slices.DeleteFunc(s.spiel.Teilnehmer, func(t *spiel.Teilnehmer) bool { return t.OhneCode })
	}
	s.spiel.Klasse = neu
	s.melden()
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}
