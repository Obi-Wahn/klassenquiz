package server

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"klassenquiz/internal/netz"
	"rsc.io/qr"
)

// ---------- Adresse und QR-Code ----------

func (s *Server) NetzAdresse() string {
	if s.festeAdresse != "" {
		return s.festeAdresse
	}
	return s.netz.adresse()
}

// lanSuche merkt sich die Adresse kurz, denn jede neue Ansicht fragt danach.
// Kommt der Rechner erst später ins Netz, erscheint sie dadurch von selbst.
type lanSuche struct {
	mu  sync.Mutex
	ip  string
	bis time.Time
}

func (l *lanSuche) adresse() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if jetzt := time.Now(); jetzt.After(l.bis) {
		l.ip, l.bis = lanAdresse(), jetzt.Add(3*time.Second)
	}
	return l.ip
}

// Variable für die Tests
var lanAdresse = netz.LanAdresse

// basis ist die Adresse, unter der die Klasse das Quiz erreicht. Hat die Lehrkraft die Seite selbst
// über das Netz geöffnet, gilt deren Adresse. Mit „localhost“ könnten andere Geräte nichts anfangen:
// Ohne Netz ist die Adresse leer.
func (s *Server) basis(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = strings.Trim(r.Host, "[]")
	}
	ip := net.ParseIP(host)
	lokal := host == "" || strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback())
	if s.festeAdresse != "" || lokal {
		if netz := s.NetzAdresse(); netz != "" {
			return "http://" + net.JoinHostPort(netz, strconv.Itoa(s.port))
		}
		return ""
	}
	return "http://" + r.Host
}

// adresse ist die ganze Adresse einer Seite für die Klasse oder leer.
func (s *Server) adresse(r *http.Request, seite string) string {
	if basis := s.basis(r); basis != "" {
		return basis + seite
	}
	return ""
}

func (s *Server) qrCode(w http.ResponseWriter, r *http.Request) {
	ziel := s.adresse(r, "/schueler")
	if r.URL.Query().Has("einreichen") {
		ziel = s.adresse(r, einreichSeite)
	}
	if ziel == "" {
		ablehnen(w, http.StatusConflict, "Kein Netz gefunden.")
		return
	}
	if code := r.URL.Query().Get("code"); code != "" {
		ziel += "?code=" + url.QueryEscape(code)
	}
	bild, err := qr.Encode(ziel, qr.M)
	if err != nil {
		ablehnen(w, http.StatusBadRequest, "Der QR-Code ließ sich nicht erzeugen.")
		return
	}
	const rand = 4
	var pfad strings.Builder
	for y := range bild.Size {
		for x := range bild.Size {
			if bild.Black(x, y) {
				fmt.Fprintf(&pfad, "M%d %dh1v1h-1z", x+rand, y+rand)
			}
		}
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "no-store")
	n := bild.Size + 2*rand
	fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges"><path fill="#fff" d="M0 0h%dv%dH0z"/><path d="%s"/></svg>`, n, n, n, n, pfad.String())
}
