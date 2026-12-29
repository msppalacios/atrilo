#!/usr/bin/env bash
# Starts an older build of the app and checks that it replaces itself with a
# newer one from a signed feed. Uses a key made for the test, and changes this
# machine's settings for the app: for build runners.
# Needs the screens built (scripts/build).
set -euo pipefail
cd "$(dirname "$0")/../.."
id=io.github.msppalacios.Atrilo
work=$(mktemp -d)
port=18601
SPARKLE_PRIVATE_KEY=$(head -c 32 /dev/urandom | base64)
export SPARKLE_PRIVATE_KEY
export ATRILO_FEED=http://127.0.0.1:$port/appcast.xml ATRILO_DOWNLOAD=http://127.0.0.1:$port

# The real build is kept aside, and put back.
mv bin/mac "$work/release"
restore() { rm -rf bin/mac && mv "$work/release" bin/mac; }
trap restore EXIT

mac/build.sh 0.0.2 >/dev/null
mkdir "$work/feed" && cp bin/mac/appcast.xml bin/mac/*.dmg "$work/feed/"
mac/build.sh 0.0.1 >/dev/null
mkdir "$work/installed" && cp -R bin/mac/Atrilo.app "$work/installed/"
app=$work/installed/Atrilo.app

python3 -I -m http.server "$port" --bind 127.0.0.1 --directory "$work/feed" &
server=$!
trap 'kill $server; restore' EXIT

defaults delete "$id" 2>/dev/null || true
defaults write "$id" place local
# Install without asking, as when someone has ticked "automatically".
defaults write "$id" SUAutomaticallyUpdate -bool true
defaults write "$id" SUHasLaunchedBefore -bool true
open "$app"
# Downloaded and ready; it is put in place as the app quits.
for _ in $(seq 60); do pgrep -f "Sparkle.*Autoupdate|Autoupdate $id" >/dev/null && break; sleep 2; done
sleep 10
osascript -e 'tell application "Atrilo" to quit'
version() { /usr/libexec/PlistBuddy -c "Print :CFBundleShortVersionString" "$app/Contents/Info.plist"; }
for _ in $(seq 60); do [[ $(version) == 0.0.2 ]] && break; sleep 2; done
echo "installed version: $(version)"
[[ $(version) == 0.0.2 ]]
codesign --verify --strict "$app"
# The updated app starts.
open "$app"
for _ in $(seq 40); do curl -fs http://127.0.0.1:8484 >/dev/null && break; sleep 1; done
curl -fs http://127.0.0.1:8484 >/dev/null
osascript -e 'tell application "Atrilo" to quit'
sleep 8
defaults delete "$id"
