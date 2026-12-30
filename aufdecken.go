package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"math/rand/v2"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// „Bild aufdecken“: Das Bild einer Frage wird Teil für Teil sichtbar. Die verdeckten Teile
// schwärzt der Server, sonst ließe sich das ganze Bild auf dem Gerät einfach öffnen.
const (
	aufdeckRaster  = 4 // 4 mal 4 Teile
	aufdeckTeile   = aufdeckRaster * aufdeckRaster
	aufdeckVonHand = -1
	maxAufdeckTakt = 120 // Sekunden
	maxAufdeckBild = 1600
)

// aufdeckenLesen versteht Sekunden je Teil oder „von Hand“.
func aufdeckenLesen(text string) (int, error) {
	if strings.EqualFold(einzeilig(text), "von Hand") {
		return aufdeckVonHand, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || n < 1 || n > maxAufdeckTakt {
		return 0, fmt.Errorf("Beim Aufdecken geht eine ganze Zahl von 1 bis %d Sekunden oder „von Hand“", maxAufdeckTakt)
	}
	return n, nil
}

func aufdeckenText(n int) string {
	if n == aufdeckVonHand {
		return "von Hand"
	}
	return strconv.Itoa(n)
}

func (f *Frage) aufdeckenPruefen() error {
	switch {
	case f.Aufdecken == 0:
		return nil
	case f.Bild == "":
		return errors.New("Zum Aufdecken fehlt das Bild")
	case f.Typ != typAuswahl && f.Typ != typText:
		return errors.New("Aufdecken geht nur, wenn die Klasse eine Antwort auswählt oder eintippt")
	case strings.EqualFold(filepath.Ext(f.Bild), ".webp"):
		return errors.New("Zum Aufdecken bitte ein Bild als JPG oder PNG nehmen")
	}
	return nil
}

// aufdeckenBeginnen gehört zum Anfang jeder Frage: Ein Teil ist gleich zu sehen.
func (s *Spiel) aufdeckenBeginnen() {
	s.aufgedeckt, s.angehalten, s.teilfolge = 1, false, rand.Perm(aufdeckTeile)
}

func (s *Spiel) aufdecken() {
	if s.phase == phaseFrage && s.frage().Aufdecken != 0 {
		s.aufgedeckt = min(s.aufgedeckt+1, aufdeckTeile)
	}
}

// sichtbar sind die offenen Teile des aktuellen Bilds, nil heißt: das ganze Bild.
func (s *Spiel) sichtbar() []int {
	if s.frage().Aufdecken == 0 || s.phase != phaseFrage || s.aufgedeckt >= aufdeckTeile {
		return nil
	}
	return s.teilfolge[:s.aufgedeckt]
}

// aufdeckenPlanen stellt den Wecker für das nächste Teil. Braucht die gehaltene Sperre.
func (s *Server) aufdeckenPlanen() {
	if s.aufdeckWecker != nil {
		s.aufdeckWecker.Stop()
		s.aufdeckWecker = nil
	}
	spiel := s.spiel
	if spiel == nil || spiel.phase != phaseFrage || spiel.frage().Aufdecken <= 0 || spiel.angehalten || spiel.aufgedeckt >= aufdeckTeile {
		return
	}
	var wecker *time.Timer
	wecker = time.AfterFunc(time.Duration(spiel.frage().Aufdecken)*time.Second, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.aufdeckWecker != wecker || s.spiel != spiel {
			return
		}
		spiel.aufdecken()
		s.aufdeckenPlanen()
		s.melden()
	})
	s.aufdeckWecker = wecker
}

// aufdeckenSteuern: Die Lehrkraft zeigt das nächste Teil oder hält das Aufdecken an.
func (s *Server) aufdeckenSteuern(w http.ResponseWriter, r *http.Request) {
	var ein struct {
		Stand      string
		Angehalten *bool // fehlt: nächstes Teil
	}
	if !lesen(w, r, &ein) {
		return
	}
	if s.spiel != nil && ein.Stand == s.spiel.stand() {
		if ein.Angehalten != nil {
			s.spiel.angehalten = *ein.Angehalten
		} else {
			s.spiel.aufdecken()
		}
		s.aufdeckenPlanen()
		s.melden()
	}
	antworten(w, http.StatusOK, map[string]bool{"ok": true})
}

// verdeckteBilder merkt sich das zuletzt gerechnete Bild: Alle Geräte fragen gleichzeitig danach.
type verdeckteBilder struct {
	mu       sync.Mutex
	name     string
	quelle   image.Image
	sichtbar string
	fertig   []byte
}

func (v *verdeckteBilder) holen(name string, roh []byte, sichtbar []int) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if name != v.name {
		quelle, _, err := image.Decode(bytes.NewReader(roh))
		if err != nil {
			return nil, err
		}
		v.name, v.quelle, v.sichtbar = name, verkleinert(quelle), ""
	}
	if teile := fmt.Sprint(sichtbar); teile != v.sichtbar {
		var b bytes.Buffer
		if err := jpeg.Encode(&b, verdeckt(v.quelle, sichtbar), &jpeg.Options{Quality: 85}); err != nil {
			return nil, err
		}
		v.sichtbar, v.fertig = teile, b.Bytes()
	}
	return v.fertig, nil
}

// verkleinert begrenzt von Hand abgelegte Riesenfotos, damit auch ein Raspi mitkommt.
func verkleinert(q image.Image) image.Image {
	g := q.Bounds()
	gross := max(g.Dx(), g.Dy())
	if gross <= maxAufdeckBild {
		return q
	}
	klein := image.NewRGBA(image.Rect(0, 0, max(1, g.Dx()*maxAufdeckBild/gross), max(1, g.Dy()*maxAufdeckBild/gross)))
	for y := range klein.Rect.Dy() {
		for x := range klein.Rect.Dx() {
			klein.Set(x, y, q.At(g.Min.X+x*g.Dx()/klein.Rect.Dx(), g.Min.Y+y*g.Dy()/klein.Rect.Dy()))
		}
	}
	return klein
}

func verdeckt(q image.Image, sichtbar []int) image.Image {
	g := q.Bounds()
	b, h := g.Dx(), g.Dy()
	bild := image.NewRGBA(image.Rect(0, 0, b, h))
	fuellen := func(r image.Rectangle, f color.Color) {
		draw.Draw(bild, r, image.NewUniform(f), image.Point{}, draw.Src)
	}
	fuellen(bild.Rect, color.RGBA{0x5b, 0x74, 0x90, 255}) // Fugen
	teil := func(i int) image.Rectangle {
		x, y := i%aufdeckRaster, i/aufdeckRaster
		return image.Rect(x*b/aufdeckRaster, y*h/aufdeckRaster, (x+1)*b/aufdeckRaster, (y+1)*h/aufdeckRaster)
	}
	for i := range aufdeckTeile {
		fuellen(teil(i).Inset(max(b, h)/400), color.RGBA{0x17, 0x32, 0x4d, 255})
	}
	for _, i := range sichtbar {
		r := teil(i)
		fuellen(r, color.White) // hinter durchsichtigen PNGs
		draw.Draw(bild, r, q, g.Min.Add(r.Min), draw.Over)
	}
	return bild
}
