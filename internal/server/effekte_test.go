package server

import (
	"net/http"
	"testing"

	"klassenquiz/internal/spiel"
)

func TestEffekteSchalten(t *testing.T) {
	s, neu := aufbau(t)
	l, kind := neu(), neu()
	kind.soll(http.StatusUnauthorized, "/api/lehrkraft/effekte", `{"toene":false}`)
	l.soll(http.StatusOK, "/api/lehrkraft/anmelden", `{"pin":"4711"}`)

	an := func(a spiel.Ansicht) bool { return a.Toene && a.Effekte }
	kind.live("/api/beamer/live", an) // von Anfang an beides
	l.soll(http.StatusOK, "/api/lehrkraft/start", `{"datei":"beispiel-allgemeinwissen.txt"}`)
	l.live("/api/lehrkraft/live", an)

	// Töne aus lässt die Bildeffekte an
	l.soll(http.StatusOK, "/api/lehrkraft/effekte", `{"toene":false}`)
	kind.live("/api/beamer/live", func(a spiel.Ansicht) bool { return !a.Toene && a.Effekte })
	kind.soll(http.StatusOK, "/api/schueler/beitreten", `{"code":"`+s.spiel.Code+`","name":"Mia"}`)
	kind.live("/api/schueler/live", func(a spiel.Ansicht) bool { return a.Phase == spiel.PhaseWarten && a.Effekte && !a.Toene })
	l.soll(http.StatusOK, "/api/lehrkraft/effekte", `{"bilder":false}`)
	kind.live("/api/schueler/live", func(a spiel.Ansicht) bool { return a.Phase == spiel.PhaseWarten && !a.Effekte })

	l.soll(http.StatusOK, "/api/lehrkraft/effekte", `{"aufloesen":5}`)
	l.soll(http.StatusUnprocessableEntity, "/api/lehrkraft/effekte", `{"weiter":-1}`)

	// Die Wahl übersteht einen Neustart
	if nochmal := Neu(s.quizOrdner, s.pin, 8500, ""); nochmal.effekte != (effekte{Aufloesen: 5, Weiter: 10}) {
		t.Errorf("nach dem Neustart: %+v", nochmal.effekte)
	}
}
