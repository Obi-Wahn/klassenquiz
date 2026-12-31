package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"klassenquiz/internal/spiel"
)

const testGeheimnis = "geheim"

var testNummer int

// schluessel baut einen Einmal-Schlüssel wie zentrale/einmalschluessel.py. mehr überschreibt Felder.
func schluessel(geheimnis, rolle, id, name string, mehr map[string]any, klassen ...string) string {
	testNummer++
	liste := []spiel.Klasse{}
	for _, k := range klassen {
		liste = append(liste, spiel.Klasse{ID: "id-" + k, Name: k})
	}
	inhalt := map[string]any{"v": 1, "app": "klassenquiz", "rolle": rolle, "id": id, "name": name, "klassen": liste,
		"exp": time.Now().Unix() + 60, "n": fmt.Sprint(testNummer)}
	for k, v := range mehr {
		inhalt[k] = v
	}
	roh, _ := json.Marshal(inhalt)
	teil := base64.RawURLEncoding.EncodeToString(roh)
	mac := hmac.New(sha256.New, []byte(geheimnis))
	mac.Write([]byte(teil))
	return `{"key":"` + teil + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)) + `"}`
}

const (
	rein      = "/api/zentrale/anmelden"
	startQuiz = `{"datei":"beispiel-allgemeinwissen.txt"}`
)

func (g *geraet) kommt(rolle, id, name string, klassen ...string) {
	g.t.Helper()
	g.soll(200, rein, schluessel(testGeheimnis, rolle, id, name, nil, klassen...))
}

func (g *geraet) wartet(phase, weg string) spiel.Ansicht {
	g.t.Helper()
	a, _ := g.live("/api/schueler/live", func(a spiel.Ansicht) bool { return a.Phase == phase && a.Weg == weg })
	return a
}

func zentraleAufbau(t *testing.T) (*Server, func() *geraet) {
	s, neu := aufbau(t)
	s.Geheimnis = testGeheimnis
	return s, neu
}

// gesperrt liest oder ändert den Stand, während Live-Verbindungen laufen.
func gesperrt[T any](s *Server, f func() T) T {
	s.mu.Lock()
	defer s.mu.Unlock()
	return f()
}

func anzahl(s *Server) int { return gesperrt(s, func() int { return len(s.spiel.Teilnehmer) }) }

func TestZentraleSchluessel(t *testing.T) {
	s, neu := zentraleAufbau(t)
	g := neu()
	for name, key := range map[string]string{
		"fremdes Geheimnis": schluessel("anders", "admin", "a", "A", nil),
		"abgelaufen":        schluessel(testGeheimnis, "admin", "a", "A", map[string]any{"exp": time.Now().Unix() - 1}),
		"andere App":        schluessel(testGeheimnis, "admin", "a", "A", map[string]any{"app": "netzwerkstatt"}),
		"ohne Nummer":       schluessel(testGeheimnis, "admin", "a", "A", map[string]any{"n": ""}),
		"Unsinn":            `{"key":"a.b"}`, "leer": `{"key":""}`,
	} {
		if ist := g.post(rein, key); ist != 401 {
			t.Errorf("%s: %d", name, ist)
		}
	}
	g.soll(403, rein, schluessel(testGeheimnis, "abmelden", "", "", nil, "7a"))
	g.soll(403, rein, schluessel(testGeheimnis, "kind", "", "", nil, "7a"))
	key := schluessel(testGeheimnis, "lehrkraft", "l", "Frau M", nil, "7a")
	g.soll(200, rein, key)
	g.soll(401, rein, key) // nur einmal
	g.soll(200, "/api/lehrkraft/start", startQuiz)

	s.Geheimnis = "" // ohne Zentrale gestartet
	g.soll(401, rein, schluessel("", "admin", "a", "A", nil))
}

func TestZentraleGeheimnis(t *testing.T) {
	neu, frueher := strings.Repeat("n", 32), strings.Repeat("f", 32)
	for _, f := range [][3]string{{neu, frueher, neu}, {"", frueher, frueher}, {neu, "", neu}, {"zu-kurz", "", ""}, {"", "", ""}} {
		t.Setenv("ZENTRALE_SCHLUESSEL", f[0])
		t.Setenv("KLASSENQUIZ_ZENTRALE_SCHLUESSEL", f[1])
		if g := ZentraleGeheimnis(); g != f[2] {
			t.Errorf("%q: %q", f, g)
		}
	}
}

func TestZentraleInfo(t *testing.T) {
	s, neu := aufbau(t)
	g := neu()
	for _, geheimnis := range []string{"", testGeheimnis} {
		s.Geheimnis = geheimnis
		a, err := g.c.Get(g.url + "/api/info")
		if err != nil {
			t.Fatal(err)
		}
		roh, _ := io.ReadAll(a.Body)
		a.Body.Close()
		if soll := fmt.Sprintf(`"zentrale":1,"zentraleAktiv":%t`, geheimnis != ""); !strings.Contains(string(roh), soll) {
			t.Errorf("%s fehlt in %s", soll, roh)
		}
		if soll := `"anmeldung":{"lehrkraft":"/lehrkraft","namensliste":false,"schueler":"/schueler"},"app":"klassenquiz"`; !strings.Contains(string(roh), soll) {
			t.Errorf("%s fehlt in %s", soll, roh)
		}
	}
}

func TestZentraleLehrkraft(t *testing.T) {
	s, neu := zentraleAufbau(t)
	lehrer, kind := neu(), neu()
	lehrer.kommt("lehrkraft", "l", "Frau M", "7a", "8b")
	kind.kommt("kind", "k", "Mia", "7a")
	kind.soll(401, "/api/lehrkraft/start", startQuiz) // Kinder steuern nichts
	if err := s.pin.Setzen("9999"); err != nil {      // neue PIN: bleibt angemeldet
		t.Fatal(err)
	}
	if a, _ := lehrer.live("/api/lehrkraft/live", jede); a.Konto == nil || *a.Konto != (spiel.Konto{Name: "Frau M"}) {
		t.Errorf("Angemeldetes Konto: %+v", a.Konto)
	}
	lehrer.soll(200, "/api/lehrkraft/start", startQuiz)
	if gesperrt(s, func() string { return s.spiel.Klasse.ID }) != "" {
		t.Error("Bei mehreren Klassen soll die Lehrkraft wählen")
	}
	lehrer.soll(403, "/api/lehrkraft/klasse", `{"id":"id-9c"}`)
	lehrer.soll(200, "/api/lehrkraft/klasse", `{"id":"id-8b"}`)
	a, _ := lehrer.live("/api/lehrkraft/live", jede)
	if len(a.Klassen) != 2 || a.KlasseID != "id-8b" || a.Klasse != "8b" {
		t.Errorf("Klassen: %+v %q %q", a.Klassen, a.KlasseID, a.Klasse)
	}
	gesperrt(s, func() bool {
		for token, l := range s.sitzungen {
			l.bis = time.Now().Add(-time.Second)
			s.sitzungen[token] = l
		}
		return true
	})
	lehrer.soll(401, "/api/lehrkraft/beenden", `{}`)
}

func TestZentraleKind(t *testing.T) {
	s, neu := zentraleAufbau(t)
	lehrer, mia, mia2, tom, anna := neu(), neu(), neu(), neu(), neu()
	mia.kommt("kind", "m", "Mia", "7a")
	if a := mia.wartet("beitreten", "warten"); a.Name != "Mia" || a.Klasse != "7a" {
		t.Errorf("Warten: %+v", a)
	}
	lehrer.kommt("lehrkraft", "l", "Frau M", "7a") // nur eine Klasse: gleich gewählt
	lehrer.soll(200, "/api/lehrkraft/start", startQuiz)
	code := gesperrt(s, func() string { return s.spiel.Code })
	anna.soll(200, "/api/schueler/beitreten", `{"code":"`+code+`","name":"Tom"}`) // Ersatzweg
	if a := mia.wartet("warten", ""); a.Name != "Mia" || !a.Zentrale {
		t.Errorf("Beitritt: %+v", a)
	}
	mia.soll(200, "/api/schueler/beitreten", `{"code":"`+code+`"}`) // schon dabei
	if n := anzahl(s); n != 2 {
		t.Errorf("%d Teilnehmer", n)
	}

	// Andere Klasse: nur mit Code, der Name steht fest
	tom.kommt("kind", "t", "Tom", "8b")
	tom.wartet("beitreten", "code")
	tom.soll(403, "/api/schueler/beitreten", `{"code":"x"}`)
	tom.soll(200, "/api/schueler/beitreten", `{"code":"`+code+`","name":"Quatsch"}`)
	if a := tom.wartet("warten", ""); a.Name != "Tom 2" { // „Tom“ ist schon vergeben
		t.Errorf("Name: %q", a.Name)
	}

	// Anderes Gerät: Mia spielt dort weiter, das alte ist abgemeldet
	lehrer.weiter()
	mia.soll(200, "/api/schueler/antwort", `{"frage":0,"wahl":[0]}`)
	mia2.kommt("kind", "m", "Mia", "7a")
	if a := mia2.wartet("frage", ""); a.Name != "Mia" || len(a.Wahl) != 1 {
		t.Errorf("Umzug: %+v", a)
	}
	mia.soll(403, "/api/schueler/antwort", `{"frage":0,"wahl":[0]}`)

	// Entfernt: kommt nicht von selbst wieder, nur mit Code
	id := gesperrt(s, func() int {
		return s.spiel.Teilnehmer[slices.IndexFunc(s.spiel.Teilnehmer, func(x *spiel.Teilnehmer) bool { return x.Kind == "m" })].ID
	})
	lehrer.soll(200, "/api/lehrkraft/entfernen", fmt.Sprintf(`{"id":%d}`, id))
	mia2.wartet("beitreten", "code")
	mia2.soll(200, "/api/schueler/beitreten", `{"code":"`+code+`"}`)

	// Nächstes Quiz: wieder ohne Code dabei, bis die Zentrale die Klasse abmeldet
	lehrer.soll(200, "/api/lehrkraft/beenden", `{}`)
	mia2.wartet("beitreten", "warten")
	lehrer.soll(200, "/api/lehrkraft/start", startQuiz)
	mia2.wartet("warten", "")
	mia2.soll(401, "/api/zentrale/abmelden", schluessel(testGeheimnis, "kind", "m", "Mia", nil, "7a"))
	neu().soll(200, "/api/zentrale/abmelden", schluessel(testGeheimnis, "abmelden", "", "", nil, "7a"))
	mia2.wartet("warten", "") // spielt dieses Quiz noch zu Ende
	lehrer.soll(200, "/api/lehrkraft/beenden", `{}`)
	if a := mia2.wartet("beitreten", ""); a.Name != "" {
		t.Errorf("Noch angemeldet: %+v", a)
	}
	tom.wartet("beitreten", "warten") // andere Klasse bleibt
}

// Eine offene Seite kommt beim Start von selbst ins Quiz und gilt als verbunden.
func TestZentraleOffeneSeite(t *testing.T) {
	s, neu := zentraleAufbau(t)
	lehrer, kind := neu(), neu()
	lehrer.kommt("admin", "a", "Admin", "7a", "8b")
	kind.kommt("kind", "k", "Mia", "7a")
	fertig, bereit := make(chan bool), make(chan bool, 1)
	go func() {
		defer close(fertig)
		kind.live("/api/schueler/live", func(a spiel.Ansicht) bool {
			if a.Weg == "warten" {
				bereit <- true
			}
			if a.Phase == "warten" { // bis die Lehrkraft das verbundene Kind sieht
				lehrer.live("/api/lehrkraft/live", func(l spiel.Ansicht) bool { return len(l.Teilnehmer) == 1 && l.Teilnehmer[0].Verbunden })
				return true
			}
			return false
		})
	}()
	<-bereit
	lehrer.soll(200, "/api/lehrkraft/start", startQuiz)
	lehrer.soll(200, "/api/lehrkraft/klasse", `{"id":"id-7a"}`)
	<-fertig
	lehrer.live("/api/lehrkraft/live", func(l spiel.Ansicht) bool { return len(l.Teilnehmer) == 1 && !l.Teilnehmer[0].Verbunden })

	// Falsche Klasse gewählt: Wer nur darüber hereinkam, ist wieder draußen
	lehrer.soll(200, "/api/lehrkraft/klasse", `{"id":"id-8b"}`)
	kind.wartet("beitreten", "code")
	if anzahl(s) != 0 {
		t.Error("Das Kind der falschen Klasse ist noch dabei")
	}
}

func TestZentraleOhneKinderliste(t *testing.T) {
	s, neu := zentraleAufbau(t)
	lehrer, eins, zwei := neu(), neu(), neu()
	eins.kommt("klasse", "", "", "7a")
	zwei.kommt("klasse", "", "", "8b")
	eins.wartet("beitreten", "warten")
	lehrer.kommt("lehrkraft", "l", "Frau M", "7a")
	lehrer.soll(200, "/api/lehrkraft/start", startQuiz)
	eins.wartet("beitreten", "name")
	eins.soll(409, "/api/schueler/beitreten", `{"name":""}`)
	eins.soll(200, "/api/schueler/beitreten", `{"name":"Fuchs"}`)
	eins.wartet("warten", "")
	zwei.wartet("beitreten", "")
	zwei.soll(403, "/api/schueler/beitreten", `{"name":"Dachs"}`)
	zwei.soll(200, "/api/schueler/beitreten", `{"code":"`+gesperrt(s, func() string { return s.spiel.Code })+`","name":"Dachs"}`)
}

func TestZentraleGeteiltesGeraet(t *testing.T) {
	s, neu := zentraleAufbau(t)
	lehrer, ipad := neu(), neu()
	lehrer.kommt("lehrkraft", "l", "Frau M", "7a")
	lehrer.soll(200, "/api/lehrkraft/start", startQuiz)
	ipad.kommt("kind", "m", "Mia", "7a")
	ipad.wartet("warten", "")
	ipad.soll(200, "/api/schueler/abmelden", `{}`)
	if a := ipad.wartet("beitreten", ""); a.Name != "" || anzahl(s) != 0 {
		t.Errorf("Abmelden: %+v", a)
	}
	lang := strings.Repeat("ä", spiel.MaxZentraleName)
	ipad.kommt("kind", "x", lang, "7a")
	if a := ipad.wartet("warten", ""); a.Name != lang {
		t.Errorf("Langer Name: %q", a.Name)
	}
	err := gesperrt(s, func() error {
		for s.spiel.Phase != spiel.PhaseEnde {
			s.spiel.Weiter()
		}
		return s.spiel.UebenStarten(s.spiel.Teilnehmer[0], false)
	})
	if err != nil {
		t.Errorf("Üben mit langem Namen: %v", err)
	}
}
