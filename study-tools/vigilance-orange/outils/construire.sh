#!/bin/sh
# Compile l'écran puis le serveur Linux (depuis Git Bash, sous Windows).
set -e
cd "$(dirname "$0")/.."
[ -f outils/ecran.mjs ] && node outils/ecran.mjs
cd serveur && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o ../bin/vigilance .
