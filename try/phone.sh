set -uxo pipefail
sw_vers
command -v go || brew install --quiet go
command -v pnpm || npm install --global --silent pnpm@10.28.0
scripts/build 0.0.0; mkdir -p shots data
xcrun simctl list devices available | grep iPhone | tail -5
id=$(xcrun simctl list devices available | grep iPhone | tail -1 | grep -oE '[0-9A-F-]{36}')
xcrun simctl boot "$id"; xcrun simctl bootstatus "$id"
bin/atrilo -data data -listen :18484 >shots/server.log 2>&1 &
for i in $(seq 40); do curl -fs http://127.0.0.1:18484 >/dev/null && break; sleep 1; done
shot() { xcrun simctl io "$id" screenshot "shots/$1.png"; }
go_to() { for i in $(seq 12); do xcrun simctl openurl "$id" "$1" && return; sleep 15; done; }
sleep 60; xcrun simctl launch "$id" com.apple.mobilesafari; sleep 20
go_to http://127.0.0.1:18484/
for s in 5 10 20 30; do sleep 8; shot "new-$s"; done
curl -fsS -d "{\"code\":\"$(cat data/setup-code)\",\"name\":\"T\",\"password\":\"password-123\"}" http://127.0.0.1:18484/api/setup
go_to "http://127.0.0.1:18484/?again"
for s in 5 10; do sleep 8; shot "account-$s"; done
kill %1
