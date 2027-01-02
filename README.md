# Klassenquiz

**Fragen stellen, die Klasse antwortet im Browser.** Ein Rechner startet das Programm, die Schülerinnen und Schüler machen mit iPad oder Schul-PC im selben Netz mit. Auf ihren Geräten wird nichts installiert, niemand braucht ein Konto. Alles läuft lokal, ohne Cloud.

![Siegerehrung auf dem Beamer: ein Treppchen mit Platz 1, 2 und 3, darüber die Spitznamen, darin die Punkte, davor fliegt Konfetti](docs/bilder/siegerehrung.png)

- **Zehn Fragearten:** vier Antworten, wahr oder falsch, Schätzfrage, Bilderrätsel, Antwort eintippen, Reihenfolge, Zeitstrahl, Zuordnen, Hörfrage und ein Bild, das stückweise aufgedeckt wird
- **Frageneditor** im Browser, auf Wunsch ganz [als Text](docs/anleitung.md#als-text-schreiben), dazu vier Beispiel-Quizze zum Ausprobieren
- **Erklärung** zu jeder Frage, auf Wunsch: Sie erscheint mit der Lösung und beim Üben
- **KI-Vorlage:** Anweisung für ChatGPT, Claude und andere kopieren, die fertigen Fragen [als Text einfügen](docs/anleitung.md#fragen-von-einer-ki)
- **Demo** zum Prüfen: das Quiz vorher allein durchgehen, mit Beamer und Schülergerät nebeneinander
- **Zeitlimit** je Frage mit Countdown, dazu **Tempo-Punkte** für schnelle richtige Antworten
- **Fragen der Klasse:** Kinder reichen eigene Fragen ein, die Lehrkraft prüft sie und sammelt sie im **Fragenpool**
- **Läuft von selbst weiter:** Auflösung, sobald alle geantwortet haben, nach dem Zwischenstand die nächste Frage, mit einstellbarer Wartezeit und Pause
- **Zwischenstand** nach jeder Frage, am Ende **Siegerehrung** und Tabelle
- **Töne und Effekte** auf dem Beamer: Trommelwirbel vor der Lösung, Fanfare und Konfetti für die Sieger, beides abschaltbar
- **Üben nach dem Quiz:** Jedes Kind geht die Fragen in seinem Tempo noch einmal durch
- **Auswertung** für die Lehrkraft: Welche Fragen fielen schwer? Auf Wunsch als Datei ohne Namen
- **Heller und dunkler Modus** auf allen Seiten, der Beamer lässt sich eigens umstellen
- **Datensparsam:** Spitznamen genügen, Antworten werden nicht gespeichert, Namen nur freiwillig [bei eingereichten Fragen](docs/anleitung.md#fragen-der-klasse) bis zur Prüfung
- Läuft unter **Windows, macOS, Linux und auf dem Raspberry Pi**, allein oder mit der [Schulapp-Zentrale](docs/anleitung.md#anmeldung-über-die-schulapp-zentrale)

| So sieht es die Klasse | So entsteht eine Frage |
| --- | --- |
| <img src="docs/bilder/schueler.png" width="380" alt="Gerät eines Kindes: Bilderrätsel mit einer Flagge, darunter vier farbige Antworten zum Antippen"> | <img src="docs/bilder/editor.png" width="380" alt="Frageneditor: dieselbe Frage mit Bild, Art der Antwort und vier Antwortfeldern, bei der richtigen ist ein Haken gesetzt"> |

## Inhalt

1. [Starten](#starten)
2. [In fünf Schritten zum ersten Quiz](#in-fünf-schritten-zum-ersten-quiz)
3. [Mit der Schulapp-Zentrale](#mit-der-schulapp-zentrale)
4. [Optionen](#optionen)
5. [Entwickeln](#entwickeln)
6. [Lizenz](#lizenz)

**Ausführlich:** Die [Anleitung](docs/anleitung.md) erklärt Punkte, Zeitlimit, Fragearten, Textformat, Fragenpool und alles Weitere.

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

## In fünf Schritten zum ersten Quiz

1. Auf der Seite der Lehrkraft bei einem Beispiel **Starten** wählen, oder mit **Neues Quiz** ein [eigenes schreiben](docs/anleitung.md#eigene-quizze).
2. Die **Beamer-Ansicht** öffnen und auf den Beamer schieben.
3. Die Klasse scannt den QR-Code und gibt einen Spitznamen ein.
4. **Erste Frage zeigen**, antworten lassen, **Auflösen**, weiter zur nächsten Frage.
5. Am Ende folgt die Siegerehrung. Danach kann jedes Kind auf seinem Gerät üben, bis du auf **Fertig, Ergebnisse löschen** tippst.

| Seite | Für wen |
| --- | --- |
| `/schueler` | die Klasse |
| `/schueler/frage` | eigene Fragen einreichen, solange es offen ist |
| `/lehrkraft` | Steuerung, Frageneditor und Fragenpool, mit PIN oder über die Schulapp-Zentrale |
| `/beamer` | Anzeige für alle, ohne PIN |

## Mit der Schulapp-Zentrale

Die [Schulapp-Zentrale](https://github.com/Obi-Wahn/schulapp-control-center) installiert, startet und aktualisiert das Quiz, auch auf dem Raspberry Pi:

1. In der Verwaltung **＋ App hinzufügen** und **Von GitHub** wählen.
2. `https://github.com/Obi-Wahn/klassenquiz` einfügen. Die Zentrale erkennt Port und Seiten selbst und holt das passende Programm aus dem neuesten Release.
3. **Hinzufügen und installieren**, danach auf der Karte **Starten**.

Die PIN der Lehrkraft steht auf der Karte unter **Lehrer-PIN**. Dort lässt sie sich auch zurücksetzen. Neue Versionen holt **Aktualisieren**, die eigenen Quizze bleiben dabei erhalten.

Wer in der Zentrale angemeldet ist, braucht im Quiz weder PIN noch Code: [So geht die Anmeldung](docs/anleitung.md#anmeldung-über-die-schulapp-zentrale).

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
| `docs` | [Anleitung](docs/anleitung.md), Bilder und Lizenz der Schrift |
| `tests/browser` | ganzer Durchlauf im echten Browser |

`internal/quiz` kennt weder Spiel noch Server, `internal/spiel` kennt den Server nicht. Die Tests liegen jeweils neben dem Code. Dazu spielt `node tests/browser/durchlauf.cjs` ein ganzes Quiz im Browser durch (braucht Node und Playwright, siehe Anfang der Datei).

**Neue Version veröffentlichen:** auf GitHub ein [neues Release](https://github.com/Obi-Wahn/klassenquiz/releases/new) mit einer Versionsnummer wie `v0.2.0` anlegen und veröffentlichen. GitHub testet, baut die Pakete und hängt sie nach ein paar Minuten an das Release. Schlägt etwas fehl, lassen sie sich unter [Actions → Pakete](https://github.com/Obi-Wahn/klassenquiz/actions/workflows/pakete.yml) mit **Run workflow** nachreichen.

## Lizenz

[MIT-Lizenz](LICENSE): Das Klassenquiz darf frei genutzt, verändert und weitergegeben werden, solange der Lizenztext dabeibleibt. Die QR-Codes erzeugt [rsc.io/qr](https://github.com/rsc/qr) (BSD-Lizenz). Die Schrift ist [Lexend](https://github.com/googlefonts/lexend) (SIL Open Font License, [Lizenztext](docs/Lexend-Lizenz.txt)).
