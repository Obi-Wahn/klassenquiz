# Klassenquiz

**Fragen stellen, die Klasse antwortet im Browser.** Ein Rechner startet das Programm, die Schülerinnen und Schüler machen mit iPad oder Schul-PC im selben Netz mit. Auf ihren Geräten wird nichts installiert, niemand braucht ein Konto. Alles läuft lokal, ohne Cloud.

![Siegerehrung auf dem Beamer: ein Treppchen mit Platz 1, 2 und 3, darüber die Spitznamen, darin die Punkte, davor fliegt Konfetti](docs/bilder/siegerehrung.png)

- **Neun Fragearten:** vier Antworten, wahr oder falsch, Schätzfrage, Bilderrätsel, Antwort eintippen, Reihenfolge, Zuordnen, Hörfrage und ein Bild, das stückweise aufgedeckt wird
- **Frageneditor** im Browser, auf Wunsch ganz [als Text](#als-text-schreiben), dazu drei Beispiel-Quizze zum Ausprobieren
- **Demo** zum Prüfen: das Quiz vorher allein durchgehen, mit Beamer und Schülergerät nebeneinander
- **Zeitlimit** je Frage mit Countdown, dazu **Tempo-Punkte** für schnelle richtige Antworten
- **Fragen der Klasse:** Kinder reichen eigene Fragen ein, die Lehrkraft prüft sie und sammelt sie im **Fragenpool**
- **Läuft von selbst weiter:** Auflösung, sobald alle geantwortet haben, nach dem Zwischenstand die nächste Frage, mit einstellbarer Wartezeit und Pause
- **Zwischenstand** nach jeder Frage, am Ende **Siegerehrung** und Tabelle
- **Töne und Effekte** auf dem Beamer: Trommelwirbel vor der Lösung, Fanfare und Konfetti für die Sieger, beides abschaltbar
- **Üben nach dem Quiz:** Jedes Kind geht die Fragen in seinem Tempo noch einmal durch
- **Auswertung** für die Lehrkraft: Welche Fragen fielen schwer? Auf Wunsch als Datei ohne Namen
- **Heller und dunkler Modus** auf allen Seiten, der Beamer lässt sich eigens umstellen
- **Datensparsam:** Spitznamen genügen, Antworten werden nicht gespeichert, Namen nur freiwillig [bei eingereichten Fragen](#fragen-der-klasse) bis zur Prüfung
- Läuft unter **Windows, macOS, Linux und auf dem Raspberry Pi**, allein oder mit der [Schulapp-Zentrale](#mit-der-schulapp-zentrale)

| So sieht es die Klasse | So entsteht eine Frage |
| --- | --- |
| <img src="docs/bilder/schueler.png" width="380" alt="Gerät eines Kindes: Bilderrätsel mit einer Flagge, darunter vier farbige Antworten zum Antippen"> | <img src="docs/bilder/editor.png" width="380" alt="Frageneditor: dieselbe Frage mit Bild, Art der Antwort und vier Antwortfeldern, bei der richtigen ist ein Haken gesetzt"> |

## Inhalt

1. [Starten](#starten)
2. [Mit der Schulapp-Zentrale](#mit-der-schulapp-zentrale)
3. [Ablauf im Unterricht](#ablauf-im-unterricht)
4. [Eigene Quizze](#eigene-quizze)
5. [Fragen der Klasse](#fragen-der-klasse)
6. [Optionen](#optionen)
7. [Entwickeln](#entwickeln)
8. [Lizenz](#lizenz)

## Starten

Unter [Releases](https://github.com/Obi-Wahn/klassenquiz/releases) das Paket für das eigene System herunterladen (Windows, Mac oder Linux und Raspi), entpacken und das passende Programm starten:

| System | Programm |
| --- | --- |
| Windows | `klassenquiz-windows-amd64.exe` |
| Mac mit Apple-Chip (M1 und neuer) | `klassenquiz-darwin-arm64` |
| Mac mit Intel-Chip | `klassenquiz-darwin-amd64` |
| Linux-PC | `klassenquiz-linux-amd64` |
| Raspberry Pi 4/5 (64 Bit) | `klassenquiz-linux-arm64` |

Von Hand gestartet öffnet es die Seite der Lehrkraft im Browser und meldet sie dort an. Beim ersten Start zeigt es außerdem die **PIN**, mit der sich die Lehrkraft an anderen Geräten anmeldet.

- **Windows** warnt vor dem unbekannten Programm („Weitere Informationen“ → „Trotzdem ausführen“) und fragt nach der Firewall. Dort den Zugriff erlauben, sonst erreichen die Geräte der Klasse den Rechner nicht.
- **macOS** blockiert den ersten Start. Danach unter Systemeinstellungen → Datenschutz & Sicherheit auf „Dennoch öffnen“ klicken.
- **Linux:** im Terminal starten, z. B. mit `./klassenquiz-linux-amd64`.

## Mit der Schulapp-Zentrale

Die [Schulapp-Zentrale](https://github.com/Obi-Wahn/schulapp-control-center) installiert, startet und aktualisiert das Quiz, auch auf dem Raspberry Pi:

1. In der Verwaltung **＋ App hinzufügen** und **Von GitHub** wählen.
2. `https://github.com/Obi-Wahn/klassenquiz` einfügen. Die Zentrale erkennt Port und Seiten selbst und holt das passende Programm aus dem neuesten Release.
3. **Hinzufügen und installieren**, danach auf der Karte **Starten**.

Die PIN der Lehrkraft steht auf der Karte unter **Lehrer-PIN**. Dort lässt sie sich auch zurücksetzen. Neue Versionen holt **Aktualisieren**, die eigenen Quizze bleiben dabei erhalten.

**Ohne PIN und ohne Code:** Wer in der Zentrale angemeldet ist, muss sich im Quiz nicht noch einmal anmelden. Dafür muss auch die Zentrale aktuell sein und das Quiz nach dem Aktualisieren einmal neu starten.

- **Lehrkräfte** öffnen das Quiz mit **Admin-Bereich** an der Karte und sind gleich drin. Alle Lehrkräfte sehen dieselben Quizze, und es läuft immer nur ein Quiz.
- **Die Klasse:** Nach dem Start eines Quiz wählt die Lehrkraft, welche ihrer Klassen spielt. Hat sie nur eine, ist diese schon gewählt.
- **Kinder aus der Kinderliste** tippen in der Zentrale auf die Kachel und sind mit ihrem Namen dabei. Läuft noch kein Quiz, wartet die Seite darauf. Dieser Name steht dann auch auf dem Beamer. Sitzt am iPad ein anderes Kind, hilft **Abmelden** auf der Warteseite.
- **Klassen ohne Kinderliste** geben nur einen Spitznamen ein.

PIN, QR-Code und Code vom Beamer gelten weiter, zum Beispiel für Gäste. Namen und Klassen aus der Zentrale liegen nur im Arbeitsspeicher.

## Ablauf im Unterricht

1. Auf der Seite der Lehrkraft ein Quiz **starten** und die **Beamer-Ansicht** öffnen (am besten in einem eigenen Fenster auf dem Beamer).
2. Die Klasse scannt den QR-Code oder öffnet die angezeigte Adresse, gibt Code und Spitznamen ein. [Mit der Schulapp-Zentrale](#mit-der-schulapp-zentrale) geht es auch ohne Code.
3. **Erste Frage zeigen**, antworten lassen, **Auflösen**, **Zwischenstand zeigen**, **Nächste Frage**. Bis zur Auflösung lässt sich eine Antwort noch ändern. **Lösung nur hier zeigen** blendet sie auf der Seite der Lehrkraft schon vorher ein.
4. Nach der letzten Frage folgt die **Siegerehrung**: Platz 3, 2 und 1 erscheinen nacheinander auf dem Beamer, danach die Tabelle mit allen.
5. Solange die Tabelle zu sehen ist, kann jedes Kind auf seinem Gerät **üben**: alle Fragen oder nur die falschen, mit der Lösung nach jeder Antwort. Das Ergebnis des Quiz ändert sich dadurch nicht. **Fertig, Ergebnisse löschen** beendet auch das Üben.

**Von selbst weiter:** Haben alle verbundenen Geräte geantwortet, löst das Quiz nach 3 Sekunden auf. So lange lässt sich die letzte Antwort noch ändern, es zählt, was abgeschickt ist. Reißt bei einem Gerät die Verbindung ab, wartet das Quiz 10 Sekunden darauf und macht dann ohne es weiter. Der Zwischenstand bleibt 10 Sekunden stehen, danach kommt die nächste Frage. Die Knöpfe zum Weiterschalten gehen trotzdem jederzeit.

- Unter **Von selbst weiter** auf der Seite der Lehrkraft lassen sich beide Wartezeiten einstellen oder abschalten, auch mitten im Quiz. Die Wahl gilt für alle Quizze und bleibt nach einem Neustart.
- **Pausieren** hält beides an, bis du es fortsetzt. Danach zählt die Wartezeit von vorn. Ein Zeitlimit läuft dabei weiter, dafür gibt es **Uhr stoppen**.
- Nach der Auflösung wartet das Quiz immer auf die Lehrkraft, damit Zeit zum Erklären bleibt.

<img src="docs/bilder/steuerung.png" width="70%" alt="Seite der Lehrkraft während einer Frage: links die Frage und der Knopf „Auflösen“, rechts, wer noch fehlt und wer fertig ist, darunter die Wartezeiten und die Schalter für Töne und Bildeffekte">

**Punkte:** Eine richtige Antwort bringt 10 Punkte, eine falsche keine. Bei mehreren richtigen Antworten müssen alle stimmen. Bei Reihenfolge und Zuordnen gibt es für jede richtige Stelle anteilig Punkte. Bei Schätzfragen bekommen die drei nächsten Schätzungen 10, 6 und 3 Punkte, außer es ist eine erlaubte Abweichung eingestellt. Beim Üben ist eine Schätzung richtig, wenn sie in der Klasse für Punkte gereicht hätte. Wer gleich viele Punkte hat, teilt sich den Platz. Ändern lässt sich das in `internal/spiel/wertung.go`.

**Tempo:** Wer schnell richtig antwortet, bekommt bis zu 5 Punkte extra. Die Zeit für eine Frage ist in fünf gleiche Abschnitte geteilt: im ersten gibt es 5 Punkte dazu, im zweiten 4, im letzten noch 1. Bei einer Frage ohne Zeitlimit gelten dafür 30 Sekunden, danach bleibt es bei 10 Punkten. Ändert ein Kind seine Antwort, zählt die Zeit der letzten Änderung. Bei Schätzfragen, bei denen die nächste Schätzung gewinnt, zählt nur die Genauigkeit. Für ein Quiz ohne Zeitdruck lässt sich das Tempo im Frageneditor abschalten.

**Zeitlimit:** Im Frageneditor für das ganze Quiz oder für einzelne Fragen einstellen. Beamer und Geräte zeigen die Restzeit, danach löst das Quiz von selbst auf. Was dann schon ausgewählt oder getippt, aber noch nicht abgeschickt ist, zählt mit. Mit **Uhr stoppen** läuft die Frage ohne Limit weiter, zum Beispiel bei einer Störung.

Beim Zwischenstand zeigt der Beamer die ersten fünf, jedes Kind sieht seinen eigenen Platz auf seinem Gerät. Die Tabelle am Ende zeigt alle Namen.

<img src="docs/bilder/zwischenstand.png" width="70%" alt="Zwischenstand auf dem Beamer: die ersten fünf mit Platz, Spitzname und Punkten, oben rechts die Sekunden bis zur nächsten Frage, darunter der Hinweis „Deinen Platz siehst du auf deinem Gerät.“">

**Töne und Effekte:** Vor jeder Frage erscheint auf dem Beamer groß ihre Nummer. Nach **Auflösen** kommt knapp zwei Sekunden Trommelwirbel, dann die Lösung, auf den Geräten der Kinder zur selben Zeit. Bei der Siegerehrung folgen auf den Trommelwirbel Fanfare und Konfetti. Die Seite der Lehrkraft zeigt alles sofort.

- Töne kommen nur aus dem Gerät mit der Beamer-Ansicht. Viele Browser sperren sie, bis dort einmal jemand klickt. Dann steht auf dem Beamer **Töne einschalten**.
- Unter **Effekte** auf der Seite der Lehrkraft lassen sich **Töne** und **Bildeffekte** einzeln abschalten, auch mitten im Quiz. Ohne Bildeffekte erscheint die Lösung ohne Pause. Die Wahl gilt für alle Quizze und bleibt nach einem Neustart.
- Geräte, auf denen „Bewegung reduzieren“ eingestellt ist, zeigen weder Konfetti noch Übergänge.

**Auswertung:** Neben der Tabelle sieht die Lehrkraft auf ihrer Seite, welche Fragen schwer waren, die schwerste zuerst, mit dem Anteil richtiger Antworten und dem häufigsten Fehler. Falsche Antworten stehen dort erst, wenn mindestens zwei sie gegeben haben. Bei Schätzfragen, bei denen der nächste Tipp gewinnt, steht statt des Anteils die mittlere Schätzung.

<img src="docs/bilder/auswertung.png" width="70%" alt="Auswertung auf der Seite der Lehrkraft: Fragen mit Balken für den Anteil richtiger Antworten, die schwerste oben">

**Als Datei ohne Namen herunterladen** legt eine Tabelle (`.csv`) für Excel, Numbers oder LibreOffice im Download-Ordner ab. Sie enthält je Frage nur Zahlen für die ganze Klasse und den häufigsten Fehler. Das Programm selbst speichert keine Auswertung.

Namen und Antworten liegen nur im Arbeitsspeicher. Mit **Fertig, Ergebnisse löschen** oder beim Beenden des Programms sind sie weg.

**Heller und dunkler Modus:** Der Knopf dafür steht auf jeder Seite in der Leiste oben, beim Warten auf dem Beamer unten rechts. Ohne eigene Wahl richten sich die Seiten nach der Einstellung des Geräts. Der Beamer ist zuerst immer hell und merkt sich seine Wahl getrennt.

| Seite | Für wen |
| --- | --- |
| `/schueler` | die Klasse |
| `/schueler/frage` | eigene Fragen einreichen, solange es offen ist |
| `/lehrkraft` | Steuerung, Frageneditor und Fragenpool, mit PIN oder über die Schulapp-Zentrale |
| `/beamer` | Anzeige für alle, ohne PIN |

## Eigene Quizze

Auf der Seite der Lehrkraft **Neues Quiz** oder bei einem vorhandenen **Bearbeiten** wählen, Fragen eingeben, **Speichern**. Links steht die Liste aller Fragen, rechts die gewählte. Neun Arten gibt es:

| Art | So antwortet die Klasse |
| --- | --- |
| Vier Antworten | eine oder mehrere richtige auswählen; leere Felder fallen weg |
| Wahr oder falsch | auswählen |
| Schätzfrage | Zahl eintippen. Punkte gibt es für die drei nächsten Schätzungen oder für alle innerhalb einer erlaubten Abweichung |
| Bilderrätsel | zum Bild eine Antwort auswählen oder eintippen |
| Antwort eintippen | eintippen. Groß- und Kleinschreibung, Leerzeichen und ein Artikel davor sind egal |
| Reihenfolge | die gemischten Schritte der Reihe nach antippen |
| Zuordnen | zu jedem Begriff den passenden Partner antippen |
| Hörfrage | zum Ton eine Antwort auswählen oder eintippen |
| Bild aufdecken | erkennen, was ein Bild zeigt, während es Teil für Teil sichtbar wird |

Ein Bild geht bei jeder Frage. Der Browser verkleinert es vor dem Hochladen, Aufnahmeort und Kameradaten fallen dabei weg. Hat sich bei einer eingetippten Antwort jemand nur vertippt, zählt sie bei der Auflösung mit **Gelten lassen** doch, auch für alle mit derselben Schreibweise.

**Ton:** MP3, M4A, AAC und WAV gehen direkt, andere Formate wandelt der Browser um, wenn er sie kennt. Aufnehmen geht im Editor nur an dem Rechner, auf dem das Quiz läuft, denn über das Schulnetz geben Browser das Mikrofon nicht frei. Der Ton startet auf Knopfdruck auf dem Beamer oder der Seite der Lehrkraft, auf Wunsch auch auf den Schülergeräten.

**Bild aufdecken:** Das Bild hat 16 Teile, eins ist gleich zu sehen. Die übrigen erscheinen von selbst im eingestellten Takt oder auf Knopfdruck der Lehrkraft. Verdeckte Teile sind auch auf den Schülergeräten nicht abrufbar. Beim Üben ist gleich das ganze Bild da.

<img src="docs/bilder/aufdecken.png" width="70%" alt="Bild aufdecken auf dem Beamer: Einige der 16 Teile sind sichtbar, darin Stücke eines Leuchtturms, die übrigen sind dunkel">

### Vorher prüfen: die Demo

**Demo** in der Quizliste oder im Editor zeigt das Quiz so, wie die Klasse es sieht: links der Beamer, rechts ein Schülergerät (iPad quer, hochkant oder Handy). Mit **Lösung zeigen** und **Nächste Frage** oder den Pfeiltasten geht es Schritt für Schritt durch alle Fragen, die Nummern springen direkt zu einer.

<img src="docs/bilder/demo.png" width="85%" alt="Demo: links die Beamer-Ansicht, rechts ein iPad mit derselben Frage, darunter die Knöpfe „Zurück“ und „Lösung zeigen“">

- Auf dem Schülergerät lässt sich wirklich antworten, zum Beispiel um zu prüfen, ob eine getippte Schreibweise gilt.
- **In eigenem Fenster** öffnet die Beamer-Ansicht der Demo getrennt. Auf den echten Beamer geschoben, zeigt sie, ob alles bis in die letzte Reihe lesbar ist.
- **Diese Frage bearbeiten** führt in den Editor und von dort mit **Demo** oder **Speichern und Demo** wieder zurück.
- Ein Zeitlimit läuft sichtbar mit, löst aber nicht auf, und Bilder deckt nur der Knopf auf. Die Demo ändert weder das Quiz noch eine laufende Runde.

### Ordnen, kopieren, importieren und exportieren

- **Fach und Klasse** lassen sich im Editor eintragen, mehrere Klassen mit Komma (`7a, 7b`). Die Quiz-Auswahl ist dann nach Fächern geordnet und lässt sich nach Fach und Klasse filtern.
- **Kopieren** (unter **Mehr …**) legt eine Kopie an und öffnet sie im Editor, zum Beispiel für eine leichtere Fassung.
- **Exportieren** (unter **Mehr …**) lädt ein Quiz samt Bildern und Tönen als eine Datei (`.klassenquiz`) herunter, zum Sichern oder für Kollegen.
- **Löschen** (unter **Mehr …**) entfernt das ganze Quiz nach einer Rückfrage. Rückgängig machen lässt sich das nicht.
- **Importieren** holt solche Dateien und einfache Textdateien in die Liste, auch mehrere auf einmal. Steckt in einer Textdatei ein Fehler, lässt sie sich gleich als Text öffnen und berichtigen.

### Als Text schreiben

**Als Text schreiben** öffnet das ganze Quiz in einem Textfeld, zum Tippen, Einfügen und Kopieren. Daneben steht beim Schreiben, welche Fragen erkannt sind oder in welcher Zeile etwas fehlt. **Einzeln** wechselt jederzeit zurück. So kurz geht es:

```
Titel: Frankreich

Wie heißt die Hauptstadt?
+ Paris
- Lyon
- Marseille

Frankreich grenzt an Spanien.
Wahr

Wie hoch ist der Eiffelturm?
Schätzen: 330 m ± 20

Wie heißt der Fluss in Paris?
Lösung: Seine

Sortiere nach der Zeit.
1. Karl der Große
2. Ludwig XIV.
3. Napoleon

Was gehört zusammen?
Seine = Paris
Rhône = Lyon
```

Eine Leerzeile trennt die Fragen, `Frage:` davor ist freiwillig. Nummerierte Fragen sowie Gedankenstriche und Aufzählungspunkte aus Word gehen auch. Folgt auf eine Reihenfolge eine nummerierte Frage, gehört `Frage:` davor.

### Als Textdatei

Jedes Quiz ist eine Textdatei (`.txt`, UTF-8) im Ordner `daten/quizze` neben dem Programm, Bilder liegen in `daten/quizze/bilder`, Töne in `daten/quizze/toene`. So lassen sie sich auch mit einem anderen Programm schreiben. Das Klassenquiz speichert die ausführliche Form, sie kennt alle Möglichkeiten:

```
Titel: Frankreich
Fach: Erdkunde
Klasse: 6, 7
Zeit: 30

Frage: Wie heißt die Hauptstadt?
+ Paris
- Lyon
- Marseille

Frage: Frankreich grenzt an Spanien.
Wahr

Frage: Wie hoch ist der Eiffelturm?
Schätzen: 330
Toleranz: 20
Einheit: m
Zeit: 60

Frage: Welches Bauwerk ist das?
Bild: turm.jpg
Lösung: Eiffelturm
Lösung: Tour Eiffel

Frage: Sortiere nach der Zeit.
1. Karl der Große
2. Ludwig XIV.
3. Napoleon

Frage: Was gehört zusammen?
Paar: Seine = Paris
Paar: Rhône = Lyon

Frage: Welches Lied ist das?
Ton: lied.mp3
Ton auf Geräten: ja
Lösung: Marseillaise

Frage: Was ist zu sehen?
Bild: schloss.jpg
Aufdecken: 5
Lösung: Schloss Versailles
```

`+` steht vor richtigen, `-` vor falschen Antworten (2 bis 6 je Frage). `Toleranz:` und `Einheit:` sind freiwillig, bei `Lösung:` gilt jede Zeile. Nummern geben die richtige Reihenfolge an. `Aufdecken:` nennt die Sekunden je Teil oder `von Hand`. `Ton:` geht bei jeder Frage. `Fach:` und `Klasse:` stehen vor der ersten Frage und sind freiwillig. `Zeit:` nennt das Zeitlimit in Sekunden, vor der ersten Frage für das ganze Quiz, sonst für eine Frage (`Zeit: ohne` nimmt sie aus). `Tempo: aus` vor der ersten Frage schaltet die Tempo-Punkte ab. Zeilen mit `#` sind Notizen. Steckt ein Fehler in der Datei, nennt die Seite der Lehrkraft die Zeile.

## Fragen der Klasse

Zur Vorbereitung kann die Klasse eigene Fragen mit Antworten einreichen:

1. Auf der Seite der Lehrkraft **Fragen der Klasse und Fragenpool** öffnen, auf Wunsch Fach, Klasse und Thema eintragen und **Einreichen öffnen**.
2. Die Klasse scannt den QR-Code oder gibt Adresse und Code ein. Das geht im selben Netz, solange das Programm läuft, auch über mehrere Tage.
3. Jede Frage **prüfen**: ändern, **In den Fragenpool aufnehmen** oder **Ablehnen**. Bis dahin sieht sie sonst niemand.
4. Im Fragenpool Fragen ankreuzen und daraus ein **neues Quiz** erstellen. In ein vorhandenes Quiz kommen sie im Editor mit **Aus dem Fragenpool**.

<img src="docs/bilder/einreichen.png" width="50%" alt="Gerät eines Kindes: Formular mit Frage, vier Antworten, Haken bei der richtigen, Code und freiwilligem Namen">

Möglich sind vier Antworten, wahr oder falsch, Schätzfrage, Antwort eintippen, Reihenfolge und Zuordnen. Bilder und Töne kann nur die Lehrkraft beim Prüfen ergänzen. Der Name ist freiwillig. Er steht bis zur Prüfung in `daten/eingereicht.json` und wird beim Aufnehmen oder Ablehnen gelöscht. Der Fragenpool liegt als Textdatei in `daten/fragenpool.txt`, im selben Format wie ein Quiz, dazu `Fach:`, `Klasse:` und `Thema:` je Frage.

## Optionen

| Option | Bedeutung |
| --- | --- |
| `-port 8500` | Port (sonst Umgebungsvariable `PORT`, sonst 8500) |
| `-daten ORDNER` | Ordner für Quizze und PIN |
| `-adresse 192.168.1.20` | Adresse für den QR-Code, falls die falsche erkannt wird |
| `-kein-browser` | keinen Browser öffnen |
| `-neue-pin` | neue zufällige PIN setzen, z. B. wenn sie vergessen wurde |
| `-pin-stdin` | eigene PIN über die Standardeingabe setzen |
| `-pin-status` | zeigen, ob eine PIN gesetzt ist |
| `-json` | Ausgabe der PIN-Befehle als JSON |
| `-version` | Version zeigen und beenden |

## Entwickeln

Go ab 1.25. `go test ./...` prüft alles, `go run . -daten daten` startet, `./bauen.sh` baut die Programme und Pakete für alle Systeme nach `dist/` (braucht `zip`).

| Ordner | Inhalt |
| --- | --- |
| `main.go` | Start des Programms und seine Optionen |
| `internal/quiz` | Quiz und Fragen: Textformat lesen und schreiben, Eingaben prüfen |
| `internal/spiel` | laufende Runde: Teilnehmer, Antworten, Punkte, Auswertung, Üben |
| `internal/server` | Webserver: Anmeldung, Live-Verbindungen, Editor, Fragenpool, Zentrale |
| `internal/pin`, `internal/netz`, `internal/zufall` | PIN der Lehrkraft, Adresse im Schulnetz, Codes und Schlüssel |
| `web` | Seiten für Beamer, Klasse und Lehrkraft |
| `beispiele` | Quizze, die beim ersten Start angelegt werden |
| `docs` | Bilder für diese Seite und Lizenz der Schrift |

`internal/quiz` kennt weder Spiel noch Server, `internal/spiel` kennt den Server nicht. Die Tests liegen jeweils neben dem Code.

**Neue Version veröffentlichen:** auf GitHub ein [neues Release](https://github.com/Obi-Wahn/klassenquiz/releases/new) mit einer Versionsnummer wie `v0.2.0` anlegen und veröffentlichen. GitHub testet, baut die Pakete und hängt sie nach ein paar Minuten an das Release. Schlägt etwas fehl, lassen sie sich unter [Actions → Pakete](https://github.com/Obi-Wahn/klassenquiz/actions/workflows/pakete.yml) mit **Run workflow** nachreichen.

## Lizenz

[MIT-Lizenz](LICENSE): Das Klassenquiz darf frei genutzt, verändert und weitergegeben werden, solange der Lizenztext dabeibleibt. Die QR-Codes erzeugt [rsc.io/qr](https://github.com/rsc/qr) (BSD-Lizenz). Die Schrift ist [Lexend](https://github.com/googlefonts/lexend) (SIL Open Font License, [Lizenztext](docs/Lexend-Lizenz.txt)).
