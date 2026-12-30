#!/bin/sh
# Baut die Programme für alle Systeme nach dist/. Version als erstes Argument, z. B. ./bauen.sh v0.1.0
set -e
cd "$(dirname "$0")"
version=${1:-$(git describe --tags --always 2>/dev/null || echo entwicklung)}
rm -rf dist
for ziel in linux/amd64 linux/arm64 windows/amd64 darwin/arm64 darwin/amd64; do
  system=${ziel%/*}; prozessor=${ziel#*/}; ende=
  [ "$system" = windows ] && ende=.exe
  CGO_ENABLED=0 GOOS=$system GOARCH=$prozessor go build -trimpath -ldflags "-s -w -X main.version=$version" \
    -o "dist/klassenquiz-$system-$prozessor$ende" .
done

# Pakete für das Release: Im ZIP bleiben die Programme unter Mac und Linux ausführbar
cp README.md dist/
cd dist
zip -q Klassenquiz-Windows.zip README.md klassenquiz-windows-*
zip -q Klassenquiz-Mac.zip README.md klassenquiz-darwin-*
zip -q Klassenquiz-Linux-und-Raspi.zip README.md klassenquiz-linux-*
rm README.md
ls -l
