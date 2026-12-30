set -uo pipefail
curl -fsSL -o a.dmg https://github.com/msppalacios/atrilo/releases/download/v0.3.0/Atrilo-0.3.0-apple-silicon.dmg
hdiutil attach -quiet -mountpoint /tmp/dmg a.dmg; cp -R /tmp/dmg/Atrilo.app /Applications/
defaults write io.github.msppalacios.Atrilo place local
# As from a browser, opened once with Open Anyway.
[ -n "${Q:-}" ] && xattr -r -w com.apple.quarantine "01c3;65900000;Safari;8E2B9C1D-0000-4000-8000-000000000001" /Applications/Atrilo.app
date; open /Applications/Atrilo.app
u=http://127.0.0.1:8484; data="$HOME/Library/Application Support/Atrilo"
for i in $(seq 60); do curl -fs $u >/dev/null && break; sleep 1; done
code=$(cat "$data/setup-code")
call() { curl -fsS -m 200 -b jar -c jar "$@"; }
call -d "{\"code\":\"$code\",\"name\":\"T\",\"password\":\"password-123\"}" $u/api/setup
python3 - <<'PY'
import zipfile
with zipfile.ZipFile("a.epub","w") as z:
    z.writestr("META-INF/container.xml",'<container><rootfiles><rootfile full-path="c.opf"/></rootfiles></container>')
    z.writestr("c.opf",'<package><metadata><title>T</title><creator>A</creator></metadata><manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/></spine></package>')
    z.writestr("a.xhtml","<html><body><h1>One</h1>"+"<p>The ferry left at seven, and nobody on the quay waved. It was cold, and the gulls had gone inland.</p>"*200+"</body></html>")
PY
call --data-binary @a.epub "$u/api/books?name=a.epub"; echo
time call -d '{"voice":"af_heart"}' $u/api/voices/download
ls -l@ "$data/voice"
id=$(call -d '{"book":1,"block":0,"sound":""}' $u/api/play); echo "$id"; sid=$(echo "$id" | cut -d'"' -f4)
(time call "$u/api/play/$sid/index.m3u8" | head -5) & 
sleep 4; date; ps -axo pid,ppid,stat,%cpu,command | grep -iE "atrilo|espeak|ffmpeg" | grep -v grep
for p in $(pgrep -f "voice-worker") $(pgrep espeak-ng) ; do sample $p 2 -file /tmp/s-$p.txt >/dev/null 2>&1; echo "== $p"; head -120 /tmp/s-$p.txt; done
sleep 60; ps -axo pid,ppid,stat,%cpu,command | grep -iE "atrilo|espeak|ffmpeg" | grep -v grep
call "$u/api/play/$sid/marks" | head -c 300; echo
time call -m 30 -d '{"book":1,"block":3,"sound":""}' $u/api/play
cat "$data/atrilo.log"
log show --last 5m --predicate 'process == "syspolicyd" OR process == "amfid" OR process == "tccd"' --style compact 2>/dev/null | grep -iE "atrilo|espeak|onnx" | tail -40; true
