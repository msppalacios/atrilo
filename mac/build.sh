#!/usr/bin/env bash
# Builds Atrilo.app and its disk image for Apple silicon. Run on a Mac, after
# the screens are built (scripts/build does that).
# Usage: mac/build.sh <version>
# With SPARKLE_PRIVATE_KEY set, the app updates itself from the releases, and
# appcast.xml is written beside the disk image. ATRILO_FEED and ATRILO_DOWNLOAD
# change where the app looks and where the image is, for tests.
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
mac/sparkle.sh "$out/work"
sparkle=$out/work/sparkle
swiftc -O -target arm64-apple-macos14.0 -F "$sparkle" -framework Sparkle \
  -Xlinker -rpath -Xlinker @executable_path/../Frameworks \
  mac/Sources/main.swift mac/Sources/menu.swift -o "$app/Contents/MacOS/Atrilo"
mkdir -p "$app/Contents/Frameworks"
cp -R "$sparkle/Sparkle.framework" "$app/Contents/Frameworks/"
# Only a sandboxed app needs these.
framework=$app/Contents/Frameworks/Sparkle.framework
rm -rf "$framework/XPCServices" "$framework/Versions/B/XPCServices"
cp "$sparkle/LICENSE" "$app/Contents/Resources/licenses/sparkle.txt"

sed "s/VERSION/$version/g" mac/Info.plist >"$app/Contents/Info.plist"
repository=$(cat REPOSITORY)
if [[ -n ${SPARKLE_PRIVATE_KEY:-} ]]; then
  plist() { /usr/libexec/PlistBuddy -c "Add :$1 $2 $3" "$app/Contents/Info.plist"; }
  # On its own line, so a bad key stops the build.
  public=$(go run packaging/edpub.go)
  plist SUFeedURL string "${ATRILO_FEED:-$repository/releases/latest/download/appcast.xml}"
  plist SUPublicEDKey string "$public"
  plist SUEnableAutomaticChecks bool true
fi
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
for part in Versions/B/Autoupdate Versions/B/Updater.app ""; do codesign --force --sign - "$framework/$part"; done
codesign --force --sign - "$app"
codesign --verify --strict "$app"

python3 -m venv "$out/venv"
"$out/venv/bin/pip" install --quiet --require-hashes -r mac/requirements.txt
rm -f "$out/Atrilo-$version-apple-silicon.dmg"
"$out/venv/bin/dmgbuild" -s mac/dmg.py -D app="$app" Atrilo "$out/Atrilo-$version-apple-silicon.dmg"

if [[ -n ${SPARKLE_PRIVATE_KEY:-} ]]; then
  name=Atrilo-$version-apple-silicon.dmg
  # Prints the signature and length attributes of the download.
  signed=$(printf '%s' "$SPARKLE_PRIVATE_KEY" | tr -d '[:space:]' | "$sparkle/bin/sign_update" --ed-key-file - "$out/$name")
  cat >"$out/appcast.xml" <<FEED
<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle">
  <channel>
    <title>Atrilo</title>
    <item>
      <title>$version</title>
      <sparkle:version>$version</sparkle:version>
      <sparkle:minimumSystemVersion>14.0</sparkle:minimumSystemVersion>
      <sparkle:hardwareRequirements>arm64</sparkle:hardwareRequirements>
      <enclosure url="${ATRILO_DOWNLOAD:-$repository/releases/download/v$version}/$name" $signed type="application/octet-stream" />
    </item>
  </channel>
</rss>
FEED
fi
