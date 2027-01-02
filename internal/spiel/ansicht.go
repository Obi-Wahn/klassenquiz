package spiel

import (
	"fmt"
	"slices"
	"strings"

	"klassenquiz/internal/quiz"
)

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
	Links       []string `json:"links,omitempty"`      // Zuordnen, beim Zeitstrahl die Zeitangaben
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
	Folge        []string `json:"folge,omitempty"` // beim Ordnen: die Texte an der richtigen Stelle
	Richtig      []int    `json:"richtig,omitempty"`
	Verteilung   []int    `json:"verteilung,omitempty"`
	AllesRichtig int      `json:"allesRichtig"`
	Loesung      string   `json:"loesung,omitempty"` // Schätzen und Eintippen
	Hinweis      string   `json:"hinweis,omitempty"`
	Erklaerung   string   `json:"erklaerung,omitempty"`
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

type Ansicht struct {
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
	AutoAufloesen  int                `json:"autoAufloesen,omitempty"`
	AutoWeiter     int                `json:"autoWeiter,omitempty"`
	Pausiert       bool               `json:"pausiert,omitempty"`
	NaechsterPlatz int                `json:"naechsterPlatz,omitempty"`
	Stand          string             `json:"stand,omitempty"`
	Quizze         []quiz.Eintrag     `json:"quizze,omitempty"`
	Ordner         string             `json:"ordner,omitempty"`
	Fehler         string             `json:"fehler,omitempty"`
	Eingereicht    int                `json:"eingereicht,omitempty"` // ungeprüfte Fragen der Klasse
	Einreichen     bool               `json:"einreichen,omitempty"`  // Einreichen ist offen (auch Schüler)
	Auswertung     []frageAuswertung  `json:"auswertung,omitempty"`  // schwerste Frage zuerst
	Uebende        int                `json:"uebende,omitempty"`     // so viele üben gerade
	Vorab          string             `json:"vorab,omitempty"`       // Lösung schon während der Frage
	Klassen        []Klasse           `json:"klassen,omitempty"`     // des Kontos in der Zentrale
	KlasseID       string             `json:"klasseID,omitempty"`    // davon gewählt
	Konto          *Konto             `json:"konto,omitempty"`       // angemeldet aus der Zentrale
	Rueckkehr      []ansichtRueckkehr `json:"rueckkehr,omitempty"`   // möchten wieder herein
	// nur Schüler
	Weg        string        `json:"weg,omitempty"`      // noch nicht dabei: rueckkehr, aus der Zentrale auch warten, name oder code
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
	if s.Phase != PhaseFrage && s.Phase != PhaseAufloesung {
		return nil
	}
	f := s.Frage()
	a := &ansichtFrage{Nr: s.Nr, Von: len(s.Quiz.Fragen), Typ: f.Typ, Text: f.Text,
		Antworten: f.Antworten, Mehrere: len(f.Richtig) > 1,
		Einheit: f.Einheit, AmNaechsten: f.Typ == quiz.TypSchaetzen && f.Toleranz == nil}
	if s.Phase == PhaseFrage && !s.beginn.IsZero() {
		a.Beginn = s.beginn.UnixMilli()
		if !s.Ende.IsZero() {
			a.Ende = s.Ende.UnixMilli()
		}
	}
	if f.Bild != "" {
		a.Bild = "/api/bild/" + s.Bildname()
	}
	if f.Aufdecken != 0 && s.Phase == PhaseFrage {
		a.Teile, a.Aufgedeckt, a.Takt, a.Angehalten = AufdeckTeile, s.Aufgedeckt, max(0, f.Aufdecken), s.Angehalten
		a.Bild += fmt.Sprintf("?teile=%d", s.Aufgedeckt)
	}
	if f.ZumOrdnen() {
		a.Antworten, a.Links = gemischt(f, s.mischung[s.Nr]), f.Links
		if f.Typ == quiz.TypZeitstrahl && !f.ZeitenZeigen && s.Phase == PhaseFrage {
			a.Links = nil // die Zeitangaben wären schon die Lösung
		}
	}
	if f.Ton != "" {
		if verteilung || f.TonGeraete {
			a.Ton = "/api/ton/" + s.Bildname()
		} else {
			a.TonVorne = true
		}
	}
	if s.Phase == PhaseAufloesung {
		a.Richtig = f.Richtig
		a.Loesung, a.Hinweis = s.loesung()
		a.Erklaerung = f.Erklaerung
		if f.ZumOrdnen() {
			a.Folge = f.Antworten
		}
		if verteilung {
			a.Verteilung = make([]int, len(f.Antworten))
			for _, t := range s.Teilnehmer {
				if f.ZumOrdnen() { // Wie viele haben diese Stelle richtig?
					for i, r := range s.richtigeStellen(t, s.Nr) {
						if r {
							a.Verteilung[i]++
						}
					}
				} else {
					for _, w := range t.antworten[s.Nr].wahl {
						a.Verteilung[w]++
					}
				}
				if s.hatRichtig(t, s.Nr) {
					a.AllesRichtig++
				}
			}
		}
	}
	return a
}

// Bildname verrät weder den Dateinamen noch lässt er sich für spätere Fragen erraten.
func (s *Spiel) Bildname() string { return fmt.Sprintf("%s-%d", s.Bildmarke, s.Nr) }

func mitEinheit(f *quiz.Frage, z float64) string {
	return strings.TrimSpace(quiz.ZahlText(z) + " " + f.Einheit)
}

func (s *Spiel) loesung() (loesung, hinweis string) {
	f := s.Frage()
	switch f.Typ {
	case quiz.TypText:
		return f.Loesungen[0], ""
	case quiz.TypSchaetzen:
		if f.Toleranz != nil && *f.Toleranz > 0 {
			hinweis = "Richtig ist alles von " + mitEinheit(f, runden(f.Zahl-*f.Toleranz)) + " bis " + mitEinheit(f, runden(f.Zahl+*f.Toleranz)) + "."
		} else if f.Toleranz == nil {
			var beste []float64
			for _, t := range s.Teilnehmer {
				if s.hatRichtig(t, s.Nr) {
					beste = append(beste, t.antworten[s.Nr].zahl)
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
	a, da := t.antworten[s.Nr]
	if da && s.Frage().Typ == quiz.TypSchaetzen {
		return quiz.ZahlText(a.zahl)
	}
	return a.text
}

// gemeinsam ist, was Beamer und Lehrkraft beide sehen.
func (s *Spiel) gemeinsam() Ansicht {
	a := Ansicht{Phase: s.Phase, Titel: s.Quiz.Titel, Code: s.Code, Klasse: s.Klasse.Name, Frage: s.frageAnsicht(true),
		Anzahl: len(s.Teilnehmer), Fragen: len(s.Quiz.Fragen), TempoMax: s.tempoMax()}
	a.WeiterAb, a.WeiterUm = s.Automatik.zeiten()
	for _, t := range s.Teilnehmer {
		_, geantwortet := t.antworten[s.Nr]
		if geantwortet {
			a.Geantwortet++
		}
		a.Teilnehmer = append(a.Teilnehmer, ansichtTeilnehmer{ID: t.ID, Name: t.Name,
			Verbunden: t.Verbunden > 0, Geantwortet: geantwortet})
	}
	switch s.Phase {
	case PhaseSiegerehrung:
		a.Podest = s.podest(s.enthuellt)
	case PhaseEnde:
		a.Podest = s.podest(1)
	}
	return a
}

func (s *Spiel) BeamerAnsicht() Ansicht {
	a := s.gemeinsam()
	if s.Phase != PhaseWarten {
		a.Teilnehmer = nil // Wer schon geantwortet hat, geht nur die Lehrkraft etwas an
	}
	switch s.Phase {
	case PhaseZwischenstand:
		liste := s.Rangliste()
		a.Rangliste = liste[:min(len(liste), topZwischenstand)]
	case PhaseEnde:
		a.Rangliste = s.Rangliste()
	}
	return a
}

func (s *Spiel) Stand() string {
	return fmt.Sprintf("%s-%s-%d-%d", s.Code, s.Phase, s.Nr, s.enthuellt)
}

func (s *Spiel) LehrkraftAnsicht() Ansicht {
	a := s.gemeinsam()
	a.Stand = s.Stand()
	a.Uebende = s.uebende()
	a.Rueckkehr = s.rueckkehrAnsicht()
	if s.Phase == PhaseAufloesung && s.Nr+1 == len(s.Quiz.Fragen) || s.Phase == PhaseSiegerehrung {
		a.NaechsterPlatz = s.naechsterPlatz()
	}
	if s.Phase == PhaseZwischenstand || s.Phase == PhaseEnde {
		a.Rangliste = s.Rangliste()
	}
	if s.Phase == PhaseEnde {
		a.Auswertung = schwerZuerst(s.Auswertung())
	}
	if s.Phase == PhaseFrage {
		a.Vorab = vorab(s.Frage())
	}
	if s.Phase == PhaseAufloesung {
		for i, t := range s.Teilnehmer {
			a.Teilnehmer[i].Eingabe, a.Teilnehmer[i].WarRichtig = s.eingabe(t), s.hatRichtig(t, s.Nr)
			if _, da := t.antworten[s.Nr]; da && s.Frage().ZumOrdnen() {
				a.Teilnehmer[i].Eingabe = fmt.Sprintf("%d von %d", anzahlRichtig(s.richtigeStellen(t, s.Nr)), len(s.Frage().Antworten))
			}
		}
	}
	return a
}

// vorab ist die Lösung als kurzer Text, nur für die Lehrkraft.
func vorab(f *quiz.Frage) string {
	switch f.Typ {
	case quiz.TypSchaetzen:
		return mitEinheit(f, f.Zahl)
	case quiz.TypText:
		return strings.Join(f.Loesungen, " / ")
	case quiz.TypReihenfolge:
		return strings.Join(f.Antworten, " → ")
	case quiz.TypZeitstrahl:
		teile := make([]string, len(f.Antworten))
		for i := range teile {
			teile[i] = f.Ereignis(i)
		}
		return strings.Join(teile, " → ")
	case quiz.TypZuordnen:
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

func (s *Spiel) SchuelerAnsicht(t *Teilnehmer) Ansicht {
	a := Ansicht{Phase: s.Phase, Titel: s.Quiz.Titel, Name: t.Name, Zentrale: t.Kind != "", Frage: s.frageAnsicht(false),
		Fragen: len(s.Quiz.Fragen), TempoMax: s.tempoMax()}
	switch s.Phase {
	case PhaseFrage:
		a.Wahl, a.Eingabe = t.antworten[s.Nr].wahl, s.eingabe(t)
	case PhaseAufloesung:
		a.Wahl, a.Eingabe = t.antworten[s.Nr].wahl, s.eingabe(t)
		richtig := s.hatRichtig(t, s.Nr)
		a.WarRichtig = &richtig
		a.Plus, a.PlusTempo = s.punkte(t, s.Nr), s.tempoBonus(t, s.Nr)
	case PhaseZwischenstand, PhaseEnde: // während der Siegerehrung bleibt der Platz geheim
		for _, r := range s.Rangliste() {
			if r.id == t.ID {
				a.Ich = &r
			}
		}
	}
	return a
}
