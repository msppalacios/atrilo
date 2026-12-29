// Spike: does Atrilo's audio survive a locked iPhone, and does the built-in
// Tailscale address work? Throwaway test code, not the product.
package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"tailscale.com/tsnet"
)

//go:embed assets web
var files embed.FS

// Never trust the machine's type table: some map ".ts" to Qt translation files.
func init() {
	for ext, typ := range map[string]string{
		".m3u8":        "application/vnd.apple.mpegurl",
		".ts":          "video/mp2t",
		".webmanifest": "application/manifest+json",
	} {
		if err := mime.AddExtensionType(ext, typ); err != nil {
			panic(err)
		}
	}
}

func main() {
	local := flag.Bool("local", false, "skip Tailscale; serve on this network only")
	port := flag.Int("port", 8787, "local network port")
	host := flag.String("name", "atrilo-test", "machine name on your Tailscale network (appears in a public certificate log)")
	flag.Parse()

	conf, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	dir := filepath.Join(conf, "atrilo-spike")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		log.Fatal(err)
	}
	token, err := loadToken(filepath.Join(dir, "token"))
	if err != nil {
		log.Fatal(err)
	}
	report, err := os.OpenFile(filepath.Join(dir, "report.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		log.Fatal(err)
	}
	handler := newHandler(token, io.MultiWriter(os.Stdout, report))
	fmt.Println("Test log is also saved to", report.Name())

	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	for _, ip := range lanIPs() {
		fmt.Printf("\nSame Wi-Fi address:  http://%s:%d/%s/\n", ip, *port, token)
	}
	if *local {
		log.Fatal(serve(ln, handler))
	}
	go func() { log.Fatal(serve(ln, handler)) }()

	ts := &tsnet.Server{
		Hostname: *host,
		Dir:      filepath.Join(dir, "tailscale"),
		UserLogf: log.Printf, // prints the sign-in link
		Logf:     func(string, ...any) {},
	}
	defer ts.Close()
	for {
		public, err := ts.ListenFunnel("tcp", ":443")
		if err == nil {
			domain := ts.CertDomains()[0]
			fmt.Printf("\nAnywhere address:    https://%s/%s/\n\nOpen it on your iPhone. Press Ctrl-C to stop.\n", domain, token)
			log.Fatal(serve(public, handler))
		}
		fmt.Printf(`
The public address is not on yet: %v

  1. https://login.tailscale.com/admin/dns   turn on MagicDNS and HTTPS Certificates
  2. https://login.tailscale.com/admin/acls  add this inside the outer { }:
       "nodeAttrs": [{"target": ["autogroup:member"], "attr": ["funnel"]}],

Trying again in 15 seconds.
`, err)
		time.Sleep(15 * time.Second)
	}
}

func serve(ln net.Listener, h http.Handler) error {
	s := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	return s.Serve(ln)
}

func loadToken(path string) (string, error) {
	if b, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(b))) == 16 {
		return strings.TrimSpace(string(b)), nil
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	t := hex.EncodeToString(b)
	return t, os.WriteFile(path, []byte(t), 0o600)
}

func lanIPs() (out []string) {
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			out = append(out, n.IP.String())
		}
	}
	return out
}

// newHandler serves everything under a secret path, because the Funnel address
// is reachable by anyone on the internet.
func newHandler(token string, report io.Writer) http.Handler {
	web, _ := fs.Sub(files, "web")
	assets, _ := fs.Sub(files, "assets")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web))
	mux.Handle("GET /audio/", http.StripPrefix("/audio/", http.FileServerFS(assets)))
	mux.HandleFunc("GET /live/{sound}/{start}/index.m3u8", live(assets))

	var mu sync.Mutex
	lines := 0
	mux.HandleFunc("POST /log", func(w http.ResponseWriter, r *http.Request) {
		var e struct{ Msg string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&e) != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if lines < 5000 {
			lines++
			fmt.Fprintf(report, "%s  %q\n", time.Now().Format("15:04:05"), e.Msg)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	root := http.NewServeMux()
	root.Handle("/"+token+"/", http.StripPrefix("/"+token, mux))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		root.ServeHTTP(w, r)
	})
}

// liveRounds is how many times the two chapters repeat in the growing stream.
const liveRounds = 10

// live imitates narration that is still being generated: an HLS EVENT playlist
// that reveals one more segment as time passes since start (a Unix time).
func live(assets fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sound := r.PathValue("sound")
		start, err := strconv.ParseInt(r.PathValue("start"), 10, 64)
		if err != nil || (sound != "off" && sound != "rain" && sound != "drift") {
			http.NotFound(w, r)
			return
		}
		ready := time.Since(time.Unix(start, 0)).Seconds() + 18 // a small head start
		var b strings.Builder
		b.WriteString("#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:7\n#EXT-X-MEDIA-SEQUENCE:0\n#EXT-X-PLAYLIST-TYPE:EVENT\n#EXT-X-START:TIME-OFFSET=0\n")
		total, done := 0.0, true
	build:
		for round := range liveRounds {
			for ch := 1; ch <= 2; ch++ {
				segs, err := segments(assets, fmt.Sprintf("%s/ch%d.m3u8", sound, ch))
				if err != nil {
					http.Error(w, "missing audio", http.StatusInternalServerError)
					return
				}
				if round > 0 || ch > 1 {
					b.WriteString("#EXT-X-DISCONTINUITY\n")
				}
				for _, s := range segs {
					if total > ready {
						done = false
						break build
					}
					total += s.dur
					fmt.Fprintf(&b, "#EXTINF:%.6f,\n../../../audio/%s/%s\n", s.dur, sound, s.name)
				}
			}
		}
		if done {
			b.WriteString("#EXT-X-ENDLIST\n")
		}
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, b.String())
	}
}

type segment struct {
	name string
	dur  float64
}

func segments(assets fs.FS, playlist string) (out []segment, err error) {
	b, err := fs.ReadFile(assets, playlist)
	if err != nil {
		return nil, err
	}
	dur := math.NaN()
	for line := range strings.Lines(string(b)) {
		line = strings.TrimSpace(line)
		if v, ok := strings.CutPrefix(line, "#EXTINF:"); ok {
			if dur, err = strconv.ParseFloat(strings.TrimSuffix(v, ","), 64); err != nil {
				return nil, err
			}
		} else if line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, segment{line, dur})
		}
	}
	return out, nil
}
