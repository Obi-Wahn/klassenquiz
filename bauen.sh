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
cp -r README.md LICENSE docs dist/
cd dist
zip -qr Klassenquiz-Windows.zip README.md LICENSE docs klassenquiz-windows-*
zip -qr Klassenquiz-Mac.zip README.md LICENSE docs klassenquiz-darwin-*
zip -qr Klassenquiz-Linux-und-Raspi.zip README.md LICENSE docs klassenquiz-linux-*
rm -r README.md LICENSE docs
ls -l
