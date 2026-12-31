// Klassenquiz: Quiz im Unterricht. Ein Rechner startet das Programm,
// die Klasse macht im Browser mit.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"klassenquiz/beispiele"
	"klassenquiz/internal/netz"
	"klassenquiz/internal/pin"
	"klassenquiz/internal/server"
)

var version = "entwicklung" // setzt bauen.sh

const standardPort = 8500

func main() {
	port := flag.Int("port", 0, "Port des Webservers (sonst Umgebungsvariable PORT, sonst 8500)")
	daten := flag.String("daten", "", "Ordner für Quizze und PIN (sonst „daten“ neben dem Programm)")
	adresse := flag.String("adresse", "", "Adresse im Schulnetz für den QR-Code, z. B. 192.168.1.20 (sonst automatisch)")
	keinBrowser := flag.Bool("kein-browser", false, "Beim Start keinen Browser öffnen")
	pinStatus := flag.Bool("pin-status", false, "Zeigen, ob eine Lehrkraft-PIN gesetzt ist, und beenden")
	neuePin := flag.Bool("neue-pin", false, "Neue zufällige Lehrkraft-PIN setzen und beenden")
	pinStdin := flag.Bool("pin-stdin", false, "Lehrkraft-PIN aus der ersten Zeile der Standardeingabe setzen und beenden")
	alsJSON := flag.Bool("json", false, "Ausgabe der PIN-Befehle als JSON")
	zeigeVersion := flag.Bool("version", false, "Version zeigen und beenden")
	flag.Parse()

	if *zeigeVersion {
		fmt.Println("Klassenquiz", version)
		return
	}
	ordner := *daten
	if ordner == "" {
		ordner = "daten"
		if programm, err := os.Executable(); err == nil {
			ordner = filepath.Join(filepath.Dir(programm), "daten")
		}
	}
	speicher := &pin.Speicher{Pfad: filepath.Join(ordner, "pin.json")}
	if *pinStatus || *neuePin || *pinStdin {
		os.Exit(pinBefehl(speicher, *pinStatus, *neuePin, *alsJSON))
	}

	// Von Hand gestartet (Doppelklick, Terminal) oder von der Schulapp-Zentrale?
	// Sie leitet die Ausgabe in eine Datei und setzt PORT.
	vonHand := os.Getenv("PORT") == "" && netz.IstTerminal(os.Stdout)
	if err := starten(*port, ordner, *adresse, speicher, vonHand && !*keinBrowser); err != nil {
		fmt.Fprintln(os.Stderr, "Fehler:", err)
		if vonHand && netz.IstTerminal(os.Stdin) {
			fmt.Println("Zum Schließen die Eingabetaste drücken.")
			bufio.NewReader(os.Stdin).ReadString('\n')
		}
		os.Exit(1)
	}
}

func starten(port int, ordner, adresse string, speicher *pin.Speicher, browser bool) error {
	if port == 0 {
		port = standardPort
		if p, err := strconv.Atoi(os.Getenv("PORT")); err == nil {
			port = p
		}
	}
	if port < 1 || port > 65535 {
		return fmt.Errorf("Port %d gibt es nicht (erlaubt: 1 bis 65535)", port)
	}
	quizze := filepath.Join(ordner, "quizze")
	if err := beispiele.Anlegen(quizze); err != nil {
		return fmt.Errorf("der Ordner %s lässt sich nicht anlegen: %w", quizze, err)
	}
	gesetzt, err := speicher.Gesetzt()
	if err != nil {
		return err
	}
	// Erst den Port belegen: Klappt das nicht, soll auch keine neue PIN entstehen.
	lauscher, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		return fmt.Errorf("Port %d ist schon belegt oder nicht erlaubt. Läuft das Quiz schon? Sonst mit -port 8600 einen anderen wählen (%w)", port, err)
	}
	if !gesetzt {
		neu, err := speicher.Zufall()
		if err != nil {
			return err
		}
		fmt.Printf("Erster Start: Die PIN für die Lehrkraft lautet %s\n", neu)
	}

	s := server.Neu(quizze, speicher, port, adresse)
	s.Geheimnis, s.Version = server.ZentraleGeheimnis(), version
	fmt.Println("Klassenquiz", version, "läuft.")
	fmt.Printf("  Lehrkraft an diesem Rechner:  http://localhost:%d/lehrkraft\n", port)
	if ip := s.NetzAdresse(); ip != "" {
		fmt.Printf("  Klasse im Schulnetz:          http://%s/schueler\n", net.JoinHostPort(ip, strconv.Itoa(port)))
	} else {
		fmt.Println("  Kein Netzwerk gefunden: Andere Geräte erreichen das Quiz so nicht.")
	}
	fmt.Println("  Quizze liegen in:            ", quizze)
	fmt.Println("Zum Beenden dieses Fenster schließen oder Strg+C drücken.")
	if browser {
		go netz.BrowserOeffnen(fmt.Sprintf("http://localhost:%d/lehrkraft#k=%s", port, s.Startschluessel))
	}
	// Kein WriteTimeout: Die Live-Verbindungen bleiben offen (Frist je Nachricht in internal/server/live.go).
	web := &http.Server{Handler: s.Routen(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
		IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 32 << 10}
	return web.Serve(lauscher)
}

// pinBefehl führt -pin-status, -neue-pin oder -pin-stdin aus (Format der Schulapp-Zentrale).
func pinBefehl(speicher *pin.Speicher, status, neu, alsJSON bool) int {
	antwort := map[string]any{"ok": true}
	var text string
	var err error
	switch {
	case status:
		var gesetzt bool
		gesetzt, err = speicher.Gesetzt()
		antwort["action"], antwort["pin_set"] = "status", gesetzt
		text = "Es ist noch keine PIN gesetzt."
		if gesetzt {
			text = "Eine PIN ist gesetzt."
		}
	case neu:
		var wert string
		wert, err = speicher.Zufall()
		antwort["action"], antwort["pin"] = "new", wert
		text = "Neue PIN für die Lehrkraft: " + wert
	default:
		zeile, leseFehler := bufio.NewReader(os.Stdin).ReadString('\n')
		if leseFehler != nil && zeile == "" {
			err = errors.New("es kam keine PIN über die Standardeingabe")
		} else {
			err = speicher.Setzen(strings.TrimRight(zeile, "\r\n"))
		}
		antwort["action"] = "set"
		text = "Die PIN ist gesetzt."
	}
	if err != nil {
		antwort = map[string]any{"ok": false, "error": err.Error(), "error_code": "pin_fehler"}
		text = "Fehler: " + err.Error()
	}
	if alsJSON {
		json.NewEncoder(os.Stdout).Encode(antwort)
	} else {
		fmt.Println(text)
	}
	if err != nil {
		return 1
	}
	return 0
}
