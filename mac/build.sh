#!/usr/bin/env bash
# Builds Atrilo.app and its disk image for Apple silicon. Run on a Mac, after
# the screens are built (scripts/build does that).
# Usage: mac/build.sh <version>
set -euo pipefail
cd "$(dirname "$0")/.."

version=${1:?usage: mac/build.sh <version>}
out=$PWD/bin/mac
app=$out/Atrilo.app
rm -rf "$app" && mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources/bin"

mac/tools.sh "$out/work" "$out/tools"
# The server looks for its tools next to itself. They sit under Resources
# because everything in Contents/MacOS must be code.
bin=$app/Contents/Resources/bin
cp "$out/tools/ffmpeg" "$out/tools/espeak-ng" "$bin/"
cp -R "$out/tools/espeak-ng-data" "$bin/espeak-ng-data"
cp -R "$out/tools/licenses" "$app/Contents/Resources/licenses"
cp LICENSE "$app/Contents/Resources/licenses/atrilo.txt"

(cd server && GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X main.version=$version -X main.repository=$(cat ../REPOSITORY)" -o "$bin/atrilo" .)
swiftc -O -target arm64-apple-macos14.0 mac/Sources/main.swift -o "$app/Contents/MacOS/Atrilo"

sed "s/VERSION/$version/g" mac/Info.plist >"$app/Contents/Info.plist"
cp web/dist-shell/choose.html "$app/Contents/Resources/"

icons=$out/AppIcon.iconset
rm -rf "$icons" && mkdir -p "$icons"
for size in 16 32 128 256 512; do
  sips -z $size $size web/public/icon-512.png --out "$icons/icon_${size}x$size.png" >/dev/null
  sips -z $((size * 2)) $((size * 2)) web/public/icon-512.png --out "$icons/icon_${size}x$size@2x.png" >/dev/null
done
iconutil -c icns "$icons" -o "$app/Contents/Resources/AppIcon.icns"

# Apple silicon runs only signed code. This signature is our own, not Apple's,
# so the first start still needs "Open Anyway".
for tool in ffmpeg espeak-ng atrilo; do codesign --force --sign - "$bin/$tool"; done
codesign --force --sign - "$app"
codesign --verify --strict "$app"

python3 -m venv "$out/venv"
"$out/venv/bin/pip" install --quiet --require-hashes -r mac/requirements.txt
rm -f "$out/Atrilo-$version-apple-silicon.dmg"
"$out/venv/bin/dmgbuild" -s mac/dmg.py -D app="$app" Atrilo "$out/Atrilo-$version-apple-silicon.dmg"
