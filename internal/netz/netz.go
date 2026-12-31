// Package netz findet die Adresse des Rechners im Schulnetz und öffnet den Browser.
package netz

import (
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func IstTerminal(datei *os.File) bool {
	info, err := datei.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func BrowserOeffnen(url string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Run()
	case "darwin":
		exec.Command("open", url).Run()
	default:
		// Ohne Bildschirm (Raspi per SSH) gibt es nichts zu öffnen
		if os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "" {
			exec.Command("xdg-open", url).Run()
		}
	}
}

// LanAdresse findet die IPv4-Adresse dieses Rechners im lokalen Netz.
func LanAdresse() string {
	// „Verbinden“ mit UDP schickt nichts, verrät aber, welche Adresse das System nach außen nutzt.
	if v, err := net.Dial("udp4", "192.0.2.1:9"); err == nil {
		ip := v.LocalAddr().(*net.UDPAddr).IP
		v.Close()
		if brauchbar(ip) {
			return ip.String()
		}
	}
	// Ohne Router (z. B. eigener Hotspot): die Netzwerkkarten durchsehen
	karten, _ := net.Interfaces()
	for _, karte := range karten {
		name := strings.ToLower(karte.Name)
		if karte.Flags&net.FlagUp == 0 || strings.HasPrefix(name, "docker") ||
			strings.HasPrefix(name, "br-") || strings.HasPrefix(name, "veth") || strings.HasPrefix(name, "vethernet") {
			continue
		}
		adressen, _ := karte.Addrs()
		for _, a := range adressen {
			if n, ok := a.(*net.IPNet); ok && brauchbar(n.IP) {
				return n.IP.String()
			}
		}
	}
	return ""
}

func brauchbar(ip net.IP) bool {
	return ip.To4() != nil && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !ip.IsUnspecified()
}
