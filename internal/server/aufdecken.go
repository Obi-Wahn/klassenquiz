package server

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"net/http"
	"sync"
	"time"

	"klassenquiz/internal/spiel"
)

const maxAufdeckBild = 1600 // Pixel

// aufdeckenPlanen stellt den Wecker für das nächste Teil. Braucht die gehaltene Sperre.
func (s *Server) aufdeckenPlanen() {
	if s.aufdeckWecker != nil {
		s.aufdeckWecker.Stop()
		s.aufdeckWecker = nil
	}
	runde := s.spiel
	if runde == nil || runde.Phase != spiel.PhaseFrage || runde.Frage().Aufdecken <= 0 || runde.Angehalten || runde.Aufgedeckt >= spiel.AufdeckTeile {
		return
	}
	var wecker *time.Timer
	wecker = time.AfterFunc(time.Duration(runde.Frage().Aufdecken)*time.Second, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.aufdeckWecker != wecker || s.spiel != runde {
			return
		}
		runde.Aufdecken()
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
	if s.spiel != nil && ein.Stand == s.spiel.Stand() {
		if ein.Angehalten != nil {
			s.spiel.Angehalten = *ein.Angehalten
		} else {
			s.spiel.Aufdecken()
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
		x, y := i%spiel.AufdeckRaster, i/spiel.AufdeckRaster
		return image.Rect(x*b/spiel.AufdeckRaster, y*h/spiel.AufdeckRaster, (x+1)*b/spiel.AufdeckRaster, (y+1)*h/spiel.AufdeckRaster)
	}
	for i := range spiel.AufdeckTeile {
		fuellen(teil(i).Inset(max(b, h)/400), color.RGBA{0x17, 0x32, 0x4d, 255})
	}
	for _, i := range sichtbar {
		r := teil(i)
		fuellen(r, color.White) // hinter durchsichtigen PNGs
		draw.Draw(bild, r, q, g.Min.Add(r.Min), draw.Over)
	}
	return bild
}
