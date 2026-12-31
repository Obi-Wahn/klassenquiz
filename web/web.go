// Package web enthält die Seiten für Beamer, Klasse und Lehrkraft. Sie stecken fest im Programm.
package web

import "embed"

//go:embed *.html *.css *.js *.svg schrift
var Dateien embed.FS
