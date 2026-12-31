#!/usr/bin/env bash
# Opens the packaged app, clicks through it from the first screen on, and fails
# unless a book is heard every time one is played. Every copy its server would make
# of itself hangs (stuck.c), as happens on some Macs. For build runners: it puts
# this machine's library aside. Usage: mac/test/app.sh <Atrilo.app>
set -euo pipefail
app=$(cd "$1" && pwd)
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
data="$HOME/Library/Application Support/Atrilo"
[ ! -e "$data" ] || mv "$data" "$work/library"
defaults write io.github.msppalacios.Atrilo place local

clang -dynamiclib -fobjc-arc -framework Cocoa -framework WebKit "$here/app.m" -o "$work/app.dylib"
clang -dynamiclib "$here/stuck.c" -o "$work/stuck.dylib"
codesign -s - "$work/app.dylib" "$work/stuck.dylib"
python3 -I "$here/app.py" book "$work/book.epub"
python3 -I "$here/app.py" voice >"$work/service" &
voice=$!
finish() {
  kill $voice $! 2>/dev/null || true
  rm -rf "$data"
  [ ! -e "$work/library" ] || mv "$work/library" "$data"
}
trap finish EXIT

for part in 1 2; do
  sed "s/PART/$part/g" "$here/app.js" >"$work/app.js"
  APP_JS=$work/app.js APP_BOOK=$work/book.epub APP_NEXT=${APP_NEXT-$work/stuck.dylib} DYLD_INSERT_LIBRARIES=$work/app.dylib \
    "$app/Contents/MacOS/Atrilo" >"$work/said" 2>&1 &
  for _ in $(seq 480); do grep -q "^APP.*DONE" "$work/said" && break; sleep 1; done
  grep "^APP" "$work/said" | cut -c1-900
  osascript -e 'tell application "Atrilo" to quit' || true
  sleep 6
  if ! grep -q "^APP.*DONE RIGHT" "$work/said"; then
    grep -v "^APP" "$work/said" | head -300 || true
    tail -60 "$data/atrilo.log"
    exit 1
  fi
  if grep -q "STUCK: a copy hangs" "$data/atrilo.log"; then
    echo "the server made a copy of itself, which can hang"
    exit 1
  fi
done
grep -q "^read /v1/audio/speech" "$work/service" || { echo "the voice service was never asked"; exit 1; }
