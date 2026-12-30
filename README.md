# Klassenquiz

**Fragen stellen, die Klasse antwortet im Browser.** Ein Rechner startet das Programm, die Schülerinnen und Schüler machen mit iPad oder Schul-PC im selben Netz mit. Auf ihren Geräten wird nichts installiert, niemand braucht ein Konto.

Stand: Prototyp mit Multiple Choice (eine oder mehrere richtige Antworten) und Wahr/Falsch.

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

## Ablauf im Unterricht

1. Auf der Seite der Lehrkraft ein Quiz **starten** und die **Beamer-Ansicht** öffnen (am besten in einem eigenen Fenster auf dem Beamer).
2. Die Klasse scannt den QR-Code oder öffnet die angezeigte Adresse, gibt Code und Spitznamen ein.
3. **Erste Frage zeigen**, antworten lassen, **Auflösen**, **Zwischenstand zeigen**, **Nächste Frage**. Bis zur Auflösung lässt sich eine Antwort noch ändern.
4. Nach der letzten Frage folgt die **Siegerehrung**: Platz 3, 2 und 1 erscheinen nacheinander auf dem Beamer, danach die Tabelle mit allen.

**Punkte:** Eine richtige Antwort bringt 10 Punkte, eine falsche keine. Bei mehreren richtigen Antworten müssen alle stimmen. Tempo zählt nicht. Wer gleich viele Punkte hat, teilt sich den Platz. Ändern lässt sich das in `wertung.go`.

Beim Zwischenstand zeigt der Beamer die ersten fünf, jedes Kind sieht seinen eigenen Platz auf seinem Gerät. Die Tabelle am Ende zeigt alle Namen.

Namen und Antworten liegen nur im Arbeitsspeicher. Mit **Fertig, Ergebnisse löschen** oder beim Beenden des Programms sind sie weg.

| Seite | Für wen |
| --- | --- |
| `/schueler` | die Klasse |
| `/lehrkraft` | Steuerung, mit PIN |
| `/beamer` | Anzeige für alle, ohne PIN |

## Eigene Quizze

Ein Quiz ist eine Textdatei (`.txt`, UTF-8) im Ordner `daten/quizze` neben dem Programm:

```
Titel: Hauptstädte

Frage: Wie heißt die Hauptstadt von Frankreich?
+ Paris
- Lyon
- Marseille

Frage: Rom liegt in Italien.
Wahr
```

`+` steht vor richtigen, `-` vor falschen Antworten (2 bis 6 je Frage). Zeilen mit `#` sind Notizen. Steckt ein Fehler in der Datei, nennt die Seite der Lehrkraft die Zeile.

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

Die Optionen passen zur [Schulapp-Zentrale](https://github.com/Obi-Wahn/schulapp-control-center): Sie kann das Programm aus einem Release installieren, starten und seine PIN verwalten. Dafür muss dieses Repository öffentlich sein.

## Entwickeln

Go ab 1.25. `go test ./...` prüft alles, `go run . -daten daten` startet, `./bauen.sh` baut die Programme und Pakete für alle Systeme nach `dist/` (braucht `zip`).

**Neue Version veröffentlichen:** auf GitHub ein [neues Release](https://github.com/Obi-Wahn/klassenquiz/releases/new) mit einer Versionsnummer wie `v0.2.0` anlegen und veröffentlichen. GitHub testet, baut die Pakete und hängt sie nach ein paar Minuten an das Release. Schlägt etwas fehl, lassen sie sich unter [Actions → Pakete](https://github.com/Obi-Wahn/klassenquiz/actions/workflows/pakete.yml) mit **Run workflow** nachreichen.
