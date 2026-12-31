package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Phasen eines Spiels
const (
	phaseWarten        = "warten"        // Klasse tritt bei
	phaseFrage         = "frage"         // Antworten sind offen
	phaseAufloesung    = "aufloesung"    // Lösung und Verteilung sind zu sehen
	phaseZwischenstand = "zwischenstand" // Rangliste nach einer Frage
	phaseSiegerehrung  = "siegerehrung"  // Podest, ein Platz nach dem anderen
	phaseEnde          = "ende"          // Podest und ganze Tabelle
)

const (
	maxTeilnehmer = 200
	maxName       = 20
	maxEingabe    = 80
)

type Teilnehmer struct {
	ID        int
	Name      string
	token     string
	kind      string    // Kennung aus der Kinderliste der Schulapp-Zentrale, sonst leer
	ohneCode  bool      // kam über die Klasse herein, siehe zentrale.go
	verbunden int       // offene Live-Verbindungen
	getrennt  time.Time // seitdem ist keine mehr offen
	antworten map[int]abgabe
	uebung    *uebung // nach dem Quiz, sonst nil
}

// abgabe ist die Antwort auf eine Frage, je nach Fragetyp Auswahl, Text oder Zahl.
type abgabe struct {
	wahl []int
	text string
	zahl float64
	// von der Frage bis zur letzten Änderung der Antwort
	dauer time.Duration
}

// Spiel ist eine laufende Runde. Sie liegt nur im Arbeitsspeicher:
// Namen und Antworten sind nach dem Beenden weg. Die Sperre hält der Server.
type Spiel struct {
	Code       string
	quiz       *Quiz
	phase      string
	nr         int // aktuelle Frage, ab 0
	teilnehmer []*Teilnehmer
	letzteID   int
	mischung   [][]int // je Frage zum Ordnen: gezeigte Stelle -> Antwort
	// Bild aufdecken, für die aktuelle Frage:
	aufgedeckt int
	angehalten bool
	teilfolge  []int           // zufällige Reihenfolge der Teile
	bildmarke  string          // geheim, bis die Frage zu sehen ist
	enthuellt  int             // Siegerehrung: bester schon gezeigter Platz
	beginn     time.Time       // der aktuellen Frage
	ende       time.Time       // des Zeitlimits, sonst leer
	klasse     klasse          // kommt über die Schulapp-Zentrale ohne Code herein, sonst leer
	entfernt   map[string]bool // Kinder aus der Zentrale, die nur noch mit Code hereinkommen
	automatik  automatik
}

func neuesSpiel(q *Quiz) *Spiel {
	return &Spiel{Code: zufallsZiffern(4), quiz: q, mischung: mischungen(q), phase: phaseWarten, bildmarke: zufallsText(), enthuellt: letzterPodest + 1, entfernt: map[string]bool{}}
}

func (s *Spiel) frage() *Frage { return &s.quiz.Fragen[s.nr] }

func (s *Spiel) nachToken(token string) *Teilnehmer {
	if token == "" {
		return nil
	}
	for _, t := range s.teilnehmer {
		if t.token == token {
			return t
		}
	}
	return nil
}

func nameSaeubern(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if !unicode.IsPrint(r) && r != '\u200d' { // \u200d verbindet Emojis
			return -1
		}
		return r
	}, name)
	return strings.Join(strings.Fields(name), " ")
}

func (s *Spiel) vorbei() bool { return s.phase == phaseSiegerehrung || s.phase == phaseEnde }

func (s *Spiel) nameVergeben(name string) bool {
	return slices.ContainsFunc(s.teilnehmer, func(t *Teilnehmer) bool { return strings.EqualFold(t.Name, name) })
}

func (s *Spiel) beitreten(name string) (*Teilnehmer, error) { return s.aufnehmen(name, maxName) }

func (s *Spiel) aufnehmen(name string, hoechstens int) (*Teilnehmer, error) {
	name = nameSaeubern(name)
	if strings.Trim(name, "\u200d ") == "" {
		return nil, errors.New("Bitte gib einen Spitznamen ein.")
	}
	if utf8.RuneCountInString(name) > hoechstens {
		return nil, fmt.Errorf("Der Name darf höchstens %d Zeichen lang sein.", hoechstens)
	}
	if s.vorbei() {
		return nil, errors.New("Dieses Quiz ist schon zu Ende.")
	}
	if len(s.teilnehmer) >= maxTeilnehmer {
		return nil, errors.New("Das Quiz ist voll.")
	}
	if s.nameVergeben(name) {
		return nil, errors.New("Diesen Namen hat schon jemand. Nimm bitte einen anderen.")
	}
	s.letzteID++
	t := &Teilnehmer{ID: s.letzteID, Name: name, token: zufallsText(), getrennt: time.Now(), antworten: map[int]abgabe{}}
	s.teilnehmer = append(s.teilnehmer, t)
	return t, nil
}

func (s *Spiel) entfernen(id int) {
	s.teilnehmer = slices.DeleteFunc(s.teilnehmer, func(t *Teilnehmer) bool { return t.ID == id })
}

// antworten nimmt eine Antwort an. Bis zur Auflösung darf sie sich noch ändern.
func (s *Spiel) antworten(t *Teilnehmer, nr int, wahl []int, text string) error {
	if s.phase != phaseFrage || nr != s.nr {
		return errors.New("Diese Frage ist schon beendet.")
	}
	f := s.frage()
	text = nameSaeubern(text)
	switch f.Typ {
	case typSchaetzen:
		zahl, err := zahlLesen(text)
		if err != nil {
			return err
		}
		s.abgeben(t, abgabe{zahl: zahl})
		return nil
	case typText:
		if text == "" {
			return errors.New("Bitte gib eine Antwort ein.")
		}
		if utf8.RuneCountInString(text) > maxEingabe {
			return errors.New("Die Antwort ist zu lang.")
		}
		s.abgeben(t, abgabe{text: text})
		return nil
	case typReihenfolge, typZuordnen:
		if !ordnungGueltig(wahl, len(f.Antworten)) {
			return errors.New("Deine Antwort ist noch nicht vollständig.")
		}
		s.abgeben(t, abgabe{wahl: slices.Clone(wahl)})
		return nil
	}
	wahl = slices.Clone(wahl)
	slices.Sort(wahl)
	wahl = slices.Compact(wahl)
	if len(wahl) == 0 || wahl[0] < 0 || wahl[len(wahl)-1] >= len(f.Antworten) ||
		(len(f.Richtig) == 1 && len(wahl) != 1) {
		return errors.New("Diese Auswahl geht hier nicht.")
	}
	s.abgeben(t, abgabe{wahl: wahl})
	return nil
}

// weiter schaltet einen Schritt vor: Frage zeigen, auflösen, Zwischenstand, nächste Frage.
// Nach der letzten Frage folgt statt des Zwischenstands die Siegerehrung.
func (s *Spiel) weiter() {
	switch s.phase {
	case phaseWarten:
		s.frageZeigen()
	case phaseFrage:
		s.phase = phaseAufloesung
	case phaseAufloesung:
		if s.nr+1 < len(s.quiz.Fragen) {
			s.phase = phaseZwischenstand
		} else {
			s.ehren()
		}
	case phaseZwischenstand:
		s.nr++
		s.frageZeigen()
	case phaseSiegerehrung:
		s.ehren()
	}
}

func (s *Spiel) hatRichtig(t *Teilnehmer, nr int) bool {
	f := &s.quiz.Fragen[nr]
	a, da := t.antworten[nr]
	if !da {
		return false
	}
	switch f.Typ {
	case typSchaetzen:
		var grenze float64
		if f.Toleranz != nil {
			grenze = *f.Toleranz
		} else {
			grenze = slices.Min(s.abstaende(nr))
		}
		return hoechstens(math.Abs(a.zahl-f.Zahl), grenze)
	case typText:
		return slices.ContainsFunc(f.Loesungen, func(l string) bool { return vereinfacht(l) == vereinfacht(a.text) })
	case typReihenfolge, typZuordnen:
		return anzahlRichtig(s.richtigeStellen(t, nr)) == len(f.Antworten)
	}
	return slices.Equal(a.wahl, f.Richtig)
}

// abstaende sagt, wie weit die Schätzungen der Klasse von der Lösung weg sind.
func (s *Spiel) abstaende(nr int) []float64 {
	var alle []float64
	for _, t := range s.teilnehmer {
		if a, da := t.antworten[nr]; da {
			alle = append(alle, math.Abs(a.zahl-s.quiz.Fragen[nr].Zahl))
		}
	}
	return alle
}

var umlaute = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss", "\u0308", "e")

// vereinfacht macht eingetippte Antworten vergleichbar: Groß- und Kleinschreibung, Umlaute,
// Leerzeichen, Bindestriche, Satzzeichen am Rand und ein Artikel davor sind egal.
func vereinfacht(text string) string {
	kern := strings.Trim(strings.ToLower(text), " .,;:!?\"'„“”‚‘’»«")
	worte := strings.Fields(umlaute.Replace(kern))
	if len(worte) == 0 {
		return text // nur Satzzeichen
	}
	if len(worte) > 1 && slices.Contains([]string{"der", "die", "das", "ein", "eine", "the"}, worte[0]) {
		worte = worte[1:]
	}
	kern = strings.Join(worte, "")
	return kern[:1] + strings.ReplaceAll(kern[1:], "-", "") // vorn kann es ein Minus sein
}

// gelten nimmt eine eingetippte Antwort nachträglich als richtig an, für alle, die dasselbe schrieben.
func (s *Spiel) gelten(id int) {
	if s.phase != phaseAufloesung || s.frage().Typ != typText {
		return
	}
	for _, t := range s.teilnehmer {
		if a, da := t.antworten[s.nr]; t.ID == id && da && !s.hatRichtig(t, s.nr) {
			s.frage().Loesungen = append(s.frage().Loesungen, a.text)
		}
	}
}

// ---------- Was die einzelnen Seiten sehen ----------

type ansichtFrage struct {
	Nr        int      `json:"nr"` // ab 0
	Von       int      `json:"von"`
	Typ       string   `json:"typ"`
	Text      string   `json:"text"`
	Antworten []string `json:"antworten"`
	Mehrere   bool     `json:"mehrere"`
	Bild      string   `json:"bild,omitempty"` // Adresse
	Einheit   string   `json:"einheit,omitempty"`
	// Schätzfrage ohne Toleranz: Die nächste Schätzung bekommt den Punkt
	AmNaechsten bool     `json:"amNaechsten,omitempty"`
	Links       []string `json:"links,omitempty"`      // Zuordnen
	Ton         string   `json:"ton,omitempty"`        // Adresse, wenn der Ton hier abspielbar ist
	TonVorne    bool     `json:"tonVorne,omitempty"`   // Schüler: Der Ton läuft nur vorne
	Teile       int      `json:"teile,omitempty"`      // Bild aufdecken: Teile insgesamt
	Aufgedeckt  int      `json:"aufgedeckt,omitempty"` // davon sichtbar
	Takt        int      `json:"takt,omitempty"`       // Sekunden je Teil, 0: von Hand
	Angehalten  bool     `json:"angehalten,omitempty"`
	// Serverzeit in Millisekunden, Ende nur bei laufendem Zeitlimit
	Beginn int64 `json:"beginn"`
	Ende   int64 `json:"ende,omitempty"`
	// erst bei der Auflösung:
	Folge        []string `json:"folge,omitempty"` // Reihenfolge und Zuordnen: die Texte an der richtigen Stelle
	Richtig      []int    `json:"richtig,omitempty"`
	Verteilung   []int    `json:"verteilung,omitempty"`
	AllesRichtig int      `json:"allesRichtig"`
	Loesung      string   `json:"loesung,omitempty"` // Schätzen und Eintippen
	Hinweis      string   `json:"hinweis,omitempty"`
}

type ansichtTeilnehmer struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Verbunden   bool   `json:"verbunden"`
	Geantwortet bool   `json:"geantwortet"`
	// nur Lehrkraft, bei der Auflösung einer Schätz- oder Tippfrage:
	Eingabe    string `json:"eingabe,omitempty"`
	WarRichtig bool   `json:"warRichtig,omitempty"`
}

type ansicht struct {
	Phase       string              `json:"phase"`
	Titel       string              `json:"titel,omitempty"`
	Code        string              `json:"code,omitempty"`
	Adresse     string              `json:"adresse,omitempty"`
	Frage       *ansichtFrage       `json:"frage,omitempty"`
	Teilnehmer  []ansichtTeilnehmer `json:"teilnehmer,omitempty"`
	Klasse      string              `json:"klasse,omitempty"` // aus der Schulapp-Zentrale, kommt ohne Code herein
	Anzahl      int                 `json:"anzahl"`
	Geantwortet int                 `json:"geantwortet"`
	Fragen      int                 `json:"fragen,omitempty"`
	Rangliste   []rang              `json:"rangliste,omitempty"`
	TempoMax    int                 `json:"tempoMax,omitempty"` // höchster Tempo-Bonus, 0 = Tempo zählt nicht
	Podest      []rang              `json:"podest,omitempty"`
	Toene       bool                `json:"toene,omitempty"`   // Beamer und Lehrkraft
	Effekte     bool                `json:"effekte,omitempty"` // Bewegung und Pause vor der Lösung
	// Serverzeit in Millisekunden: Dann geht es von selbst weiter (Beamer und Lehrkraft)
	WeiterAb int64 `json:"weiterAb,omitempty"`
	WeiterUm int64 `json:"weiterUm,omitempty"`
	// nur Lehrkraft
	// Wartezeiten in Sekunden, 0: nur von Hand
	AutoAufloesen  int               `json:"autoAufloesen,omitempty"`
	AutoWeiter     int               `json:"autoWeiter,omitempty"`
	Pausiert       bool              `json:"pausiert,omitempty"`
	NaechsterPlatz int               `json:"naechsterPlatz,omitempty"`
	Stand          string            `json:"stand,omitempty"`
	Quizze         []quizEintrag     `json:"quizze,omitempty"`
	Ordner         string            `json:"ordner,omitempty"`
	Fehler         string            `json:"fehler,omitempty"`
	Eingereicht    int               `json:"eingereicht,omitempty"` // ungeprüfte Fragen der Klasse
	Einreichen     bool              `json:"einreichen,omitempty"`  // Einreichen ist offen (auch Schüler)
	Auswertung     []frageAuswertung `json:"auswertung,omitempty"`  // schwerste Frage zuerst
	Uebende        int               `json:"uebende,omitempty"`     // so viele üben gerade
	Vorab          string            `json:"vorab,omitempty"`       // Lösung schon während der Frage
	Klassen        []klasse          `json:"klassen,omitempty"`     // des Kontos in der Zentrale
	KlasseID       string            `json:"klasseID,omitempty"`    // davon gewählt
	// nur Schüler
	Weg        string        `json:"weg,omitempty"`      // aus der Zentrale, noch nicht dabei: warten, name oder code
	Zentrale   bool          `json:"zentrale,omitempty"` // spielt mit dem Namen aus der Zentrale
	Name       string        `json:"name,omitempty"`
	Wahl       []int         `json:"wahl,omitempty"`
	Eingabe    string        `json:"eingabe,omitempty"`
	WarRichtig *bool         `json:"warRichtig,omitempty"`
	Ich        *rang         `json:"ich,omitempty"`
	Plus       int           `json:"plus,omitempty"` // Punkte für die aktuelle Frage
	Ueben      *ansichtUeben `json:"ueben,omitempty"`
	Falsche    int           `json:"falsche,omitempty"`   // am Ende: So viele Fragen lohnen sich zum Üben
	PlusTempo  int           `json:"plusTempo,omitempty"` // davon für das Tempo
}

// frageAnsicht gibt die Lösung erst bei der Auflösung heraus.
func (s *Spiel) frageAnsicht(verteilung bool) *ansichtFrage {
	if s.phase != phaseFrage && s.phase != phaseAufloesung {
		return nil
	}
	f := s.frage()
	a := &ansichtFrage{Nr: s.nr, Von: len(s.quiz.Fragen), Typ: f.Typ, Text: f.Text,
		Antworten: f.Antworten, Mehrere: len(f.Richtig) > 1,
		Einheit: f.Einheit, AmNaechsten: f.Typ == typSchaetzen && f.Toleranz == nil}
	if s.phase == phaseFrage && !s.beginn.IsZero() {
		a.Beginn = s.beginn.UnixMilli()
		if !s.ende.IsZero() {
			a.Ende = s.ende.UnixMilli()
		}
	}
	if f.Bild != "" {
		a.Bild = "/api/bild/" + s.bildname()
	}
	if f.Aufdecken != 0 && s.phase == phaseFrage {
		a.Teile, a.Aufgedeckt, a.Takt, a.Angehalten = aufdeckTeile, s.aufgedeckt, max(0, f.Aufdecken), s.angehalten
		a.Bild += fmt.Sprintf("?teile=%d", s.aufgedeckt)
	}
	if f.zumOrdnen() {
		a.Antworten, a.Links = gemischt(f, s.mischung[s.nr]), f.Links
	}
	if f.Ton != "" {
		if verteilung || f.TonGeraete {
			a.Ton = "/api/ton/" + s.bildname()
		} else {
			a.TonVorne = true
		}
	}
	if s.phase == phaseAufloesung {
		a.Richtig = f.Richtig
		a.Loesung, a.Hinweis = s.loesung()
		if f.zumOrdnen() {
			a.Folge = f.Antworten
		}
		if verteilung {
			a.Verteilung = make([]int, len(f.Antworten))
			for _, t := range s.teilnehmer {
				if f.zumOrdnen() { // Wie viele haben diese Stelle richtig?
					for i, r := range s.richtigeStellen(t, s.nr) {
						if r {
							a.Verteilung[i]++
						}
					}
				} else {
					for _, w := range t.antworten[s.nr].wahl {
						a.Verteilung[w]++
					}
				}
				if s.hatRichtig(t, s.nr) {
					a.AllesRichtig++
				}
			}
		}
	}
	return a
}

// bildname verrät weder den Dateinamen noch lässt er sich für spätere Fragen erraten.
func (s *Spiel) bildname() string { return fmt.Sprintf("%s-%d", s.bildmarke, s.nr) }

func mitEinheit(f *Frage, z float64) string { return strings.TrimSpace(zahlText(z) + " " + f.Einheit) }

func (s *Spiel) loesung() (loesung, hinweis string) {
	f := s.frage()
	switch f.Typ {
	case typText:
		return f.Loesungen[0], ""
	case typSchaetzen:
		if f.Toleranz != nil && *f.Toleranz > 0 {
			hinweis = "Richtig ist alles von " + mitEinheit(f, runden(f.Zahl-*f.Toleranz)) + " bis " + mitEinheit(f, runden(f.Zahl+*f.Toleranz)) + "."
		} else if f.Toleranz == nil {
			var beste []float64
			for _, t := range s.teilnehmer {
				if s.hatRichtig(t, s.nr) {
					beste = append(beste, t.antworten[s.nr].zahl)
				}
			}
			slices.Sort(beste)
			texte := []string{}
			for _, z := range slices.Compact(beste) { // höchstens zwei: gleich weit darunter und darüber
				texte = append(texte, mitEinheit(f, z))
			}
			if len(texte) > 0 {
				hinweis = "Am nächsten dran: " + strings.Join(texte, " und ")
			}
		}
		return mitEinheit(f, f.Zahl), hinweis
	}
	return "", ""
}

// eingabe ist die getippte Antwort, wie sie Lehrkraft und Kind wieder sehen.
func (s *Spiel) eingabe(t *Teilnehmer) string {
	a, da := t.antworten[s.nr]
	if da && s.frage().Typ == typSchaetzen {
		return zahlText(a.zahl)
	}
	return a.text
}

// gemeinsam ist, was Beamer und Lehrkraft beide sehen.
func (s *Spiel) gemeinsam() ansicht {
	a := ansicht{Phase: s.phase, Titel: s.quiz.Titel, Code: s.Code, Klasse: s.klasse.Name, Frage: s.frageAnsicht(true),
		Anzahl: len(s.teilnehmer), Fragen: len(s.quiz.Fragen), TempoMax: s.tempoMax()}
	a.WeiterAb, a.WeiterUm = s.automatik.zeiten()
	for _, t := range s.teilnehmer {
		_, geantwortet := t.antworten[s.nr]
		if geantwortet {
			a.Geantwortet++
		}
		a.Teilnehmer = append(a.Teilnehmer, ansichtTeilnehmer{ID: t.ID, Name: t.Name,
			Verbunden: t.verbunden > 0, Geantwortet: geantwortet})
	}
	switch s.phase {
	case phaseSiegerehrung:
		a.Podest = s.podest(s.enthuellt)
	case phaseEnde:
		a.Podest = s.podest(1)
	}
	return a
}

func (s *Spiel) beamerAnsicht() ansicht {
	a := s.gemeinsam()
	if s.phase != phaseWarten {
		a.Teilnehmer = nil // Wer schon geantwortet hat, geht nur die Lehrkraft etwas an
	}
	switch s.phase {
	case phaseZwischenstand:
		liste := s.rangliste()
		a.Rangliste = liste[:min(len(liste), topZwischenstand)]
	case phaseEnde:
		a.Rangliste = s.rangliste()
	}
	return a
}

func (s *Spiel) stand() string {
	return fmt.Sprintf("%s-%s-%d-%d", s.Code, s.phase, s.nr, s.enthuellt)
}

func (s *Spiel) lehrkraftAnsicht() ansicht {
	a := s.gemeinsam()
	a.Stand = s.stand()
	a.Uebende = s.uebende()
	if s.phase == phaseAufloesung && s.nr+1 == len(s.quiz.Fragen) || s.phase == phaseSiegerehrung {
		a.NaechsterPlatz = s.naechsterPlatz()
	}
	if s.phase == phaseZwischenstand || s.phase == phaseEnde {
		a.Rangliste = s.rangliste()
	}
	if s.phase == phaseEnde {
		a.Auswertung = schwerZuerst(s.auswertung())
	}
	if s.phase == phaseFrage {
		a.Vorab = vorab(s.frage())
	}
	if s.phase == phaseAufloesung {
		for i, t := range s.teilnehmer {
			a.Teilnehmer[i].Eingabe, a.Teilnehmer[i].WarRichtig = s.eingabe(t), s.hatRichtig(t, s.nr)
			if _, da := t.antworten[s.nr]; da && s.frage().zumOrdnen() {
				a.Teilnehmer[i].Eingabe = fmt.Sprintf("%d von %d", anzahlRichtig(s.richtigeStellen(t, s.nr)), len(s.frage().Antworten))
			}
		}
	}
	return a
}

// vorab ist die Lösung als kurzer Text, nur für die Lehrkraft.
func vorab(f *Frage) string {
	switch f.Typ {
	case typSchaetzen:
		return mitEinheit(f, f.Zahl)
	case typText:
		return strings.Join(f.Loesungen, " / ")
	case typReihenfolge:
		return strings.Join(f.Antworten, " → ")
	case typZuordnen:
		paare := make([]string, len(f.Links))
		for i, l := range f.Links {
			paare[i] = l + " = " + f.Antworten[i]
		}
		return strings.Join(paare, ", ")
	}
	texte := make([]string, len(f.Richtig))
	for i, r := range f.Richtig {
		texte[i] = string(rune('A'+r)) + " " + f.Antworten[r]
	}
	return strings.Join(texte, ", ")
}

func (s *Spiel) schuelerAnsicht(t *Teilnehmer) ansicht {
	a := ansicht{Phase: s.phase, Titel: s.quiz.Titel, Name: t.Name, Zentrale: t.kind != "", Frage: s.frageAnsicht(false),
		Fragen: len(s.quiz.Fragen), TempoMax: s.tempoMax()}
	switch s.phase {
	case phaseFrage:
		a.Wahl, a.Eingabe = t.antworten[s.nr].wahl, s.eingabe(t)
	case phaseAufloesung:
		a.Wahl, a.Eingabe = t.antworten[s.nr].wahl, s.eingabe(t)
		richtig := s.hatRichtig(t, s.nr)
		a.WarRichtig = &richtig
		a.Plus, a.PlusTempo = s.punkte(t, s.nr), s.tempoBonus(t, s.nr)
	case phaseZwischenstand, phaseEnde: // während der Siegerehrung bleibt der Platz geheim
		for _, r := range s.rangliste() {
			if r.id == t.ID {
				a.Ich = &r
			}
		}
	}
	return a
}
