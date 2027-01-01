// Atrilo is a self-hosted smart book reader. This program is the whole server.
package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"atrilo/internal/ai"
	"atrilo/internal/api"
	"atrilo/internal/audio"
	"atrilo/internal/machine"
	"atrilo/internal/meaning"
	"atrilo/internal/reach"
	"atrilo/internal/store"
	"atrilo/internal/voice"
	"atrilo/internal/web"
)

var version = "dev"

// repository is where releases are published. Builds set it from REPOSITORY.
var repository = ""

// latestRelease is where to ask for the newest version, for a released build.
func latestRelease() string {
	path, ok := strings.CutPrefix(repository, "https://github.com/")
	if !ok || version == "dev" || version == "0.0.0" || os.Getenv("ATRILO_UPDATE_CHECK") == "off" {
		return ""
	}
	return "https://api.github.com/repos/" + path + "/releases/latest"
}

// The machine's own type table can be wrong for these.
func init() {
	for ext, typ := range map[string]string{".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8",
		".woff2": "font/woff2", ".webmanifest": "application/manifest+json", ".svg": "image/svg+xml"} {
		if err := mime.AddExtensionType(ext, typ); err != nil {
			panic(err)
		}
	}
}

func main() {
	log.SetFlags(log.LstdFlags)
	if len(os.Args) > 1 && os.Args[1] == "voice-worker" {
		// Also set by the parent; this covers a worker started by hand.
		os.Setenv("ORT_DISABLE_TELEMETRY", "1")
		f := flag.NewFlagSet("voice-worker", flag.ExitOnError)
		dir := f.String("dir", "", "voice files")
		f.Parse(os.Args[2:])
		if err := voice.Serve(*dir, os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "meaning-worker" {
		os.Setenv("ORT_DISABLE_TELEMETRY", "1")
		f := flag.NewFlagSet("meaning-worker", flag.ExitOnError)
		dir := f.String("dir", "", "model files")
		f.Parse(os.Args[2:])
		if err := meaning.Serve(*dir, os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "reset-password" {
		if err := resetPassword(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(); err != nil {
		if slices.Contains(os.Args, "-stop-with-stdin") {
			// The app shows this line; the next one is for the log.
			fmt.Fprintln(os.Stderr, "problem: "+plain(err))
		}
		log.Fatal(err)
	}
}

func resetPassword(args []string) error {
	f := flag.NewFlagSet("reset-password", flag.ExitOnError)
	data := f.String("data", dataDir(), "library folder")
	f.Parse(args)
	if f.NArg() != 1 {
		return errors.New("usage: atrilo reset-password [-data folder] <name>")
	}
	st, err := store.Open(*data)
	if err != nil {
		return fmt.Errorf("%w; stop Atrilo first", err)
	}
	defer st.Close()
	pass, err := api.ResetPassword(st, f.Arg(0))
	if err != nil {
		return err
	}
	fmt.Printf("New password for %s: %s\nSign in with it, then change it in Settings.\n", f.Arg(0), pass)
	return nil
}

func dataDir() string {
	if d := os.Getenv("ATRILO_DATA"); d != "" {
		return d
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "atrilo")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "atrilo-data"
	}
	if d, err := os.UserConfigDir(); err == nil && filepath.Base(d) == "Application Support" {
		return filepath.Join(d, "Atrilo")
	}
	return filepath.Join(home, ".local", "share", "atrilo")
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func envInt(name string, fallback int64) int64 {
	if n, err := strconv.ParseInt(os.Getenv(name), 10, 64); err == nil {
		return n
	}
	return fallback
}

func run() error {
	addr := flag.String("listen", env("ATRILO_LISTEN", ":"+env("ATRILO_PORT", "8484")), "address to serve on; 127.0.0.1:8484 for this computer only")
	basePath := flag.String("base-path", env("ATRILO_BASE_PATH", ""), "path Atrilo is served under behind a proxy, such as /atrilo")
	data := flag.String("data", dataDir(), "library folder")
	funnel := flag.Bool("tailscale", env("ATRILO_TAILSCALE", "") == "yes", "also serve at a Tailscale HTTPS address")
	name := flag.String("tailscale-name", env("ATRILO_TAILSCALE_NAME", "atrilo"), "machine name on Tailscale (appears in a public certificate log)")
	cacheMB := flag.Int64("cache-mb", envInt("ATRILO_CACHE_MB", 0), "most space for saved speech, in MB (default: a tenth of the free space)")
	child := flag.Bool("stop-with-stdin", false, "stop when standard input closes; the desktop apps use this")
	showVersion := flag.Bool("version", false, "print the version")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return nil
	}

	if os.Getenv("ATRILO_INSTALL") == "docker" {
		ai.InContainer()
	}
	base, err := api.CleanBasePath(*basePath)
	if err != nil {
		return err
	}
	st, err := store.Open(*data)
	if errors.Is(err, store.ErrInUse) && *child {
		st, err = takeOver(*data)
	}
	if err != nil {
		return err
	}
	defer st.Close()
	if *child {
		keepLog(filepath.Join(*data, "atrilo.log"))
	}
	player, err := audio.NewPlayer(filepath.Join(*data, "cache"))
	if err != nil {
		return err
	}
	defer player.Close()
	size := machine.Measure(*data)
	if *cacheMB > 0 {
		size.CacheBytes = max(*cacheMB, 100) << 20
	}
	player.Limit.Store(size.CacheBytes)
	player.Ahead = size.Ahead.Seconds()
	go player.Trim()
	voiceDir := filepath.Join(*data, "voice")
	worker := &voice.Worker{Dir: voiceDir, Idle: size.Idle}
	defer worker.Close()

	finder := &meaning.Finder{Dir: filepath.Join(*data, "meaning"), Lib: voiceDir}
	defer finder.Close()

	s := &api.Server{Store: st, Player: player, Worker: worker, Finder: finder, VoiceDir: voiceDir, Web: web.Files(), Version: version, BasePath: base,
		Releases: &api.Releases{Latest: latestRelease(), Page: repository + "/releases/latest"}, Install: os.Getenv("ATRILO_INSTALL")}
	var users int
	if err := st.DB.QueryRow("SELECT count(*) FROM users").Scan(&users); err != nil {
		return err
	}
	if users == 0 {
		s.SetupCode = setupCode()
		if err := os.WriteFile(filepath.Join(*data, "setup-code"), []byte(s.SetupCode+"\n"), 0o600); err != nil {
			return err
		}
	} else {
		os.Remove(filepath.Join(*data, "setup-code"))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	commands := make(chan string, 8)
	if *child {
		// However the app that started this ends, even by crashing, the pipe closes.
		go func() {
			lines := bufio.NewScanner(os.Stdin)
			for lines.Scan() {
				select {
				case commands <- lines.Text():
				default: // nothing is waiting for the menu yet
				}
			}
			stop()
		}()
		// Something else may still hold the pipe open, so the app is watched too.
		go watchParent(os.Getppid(), stop)
	}
	go s.CheckFiction(ctx)
	go s.CheckColors(ctx)
	inner := s.Handler()
	var handler http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		inner.ServeHTTP(w, r)
		if d := time.Since(t); d > time.Second {
			log.Printf("SLOW %s %s asked %s took %s", r.Method, r.URL.Path, t.Format("05.000"), d.Round(time.Millisecond))
		}
	})
	srv := func() *http.Server {
		return &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 32 << 10}
	}
	ln, err := net.Listen("tcp", *addr)
	if errors.Is(err, syscall.EADDRINUSE) {
		return fmt.Errorf("%s is already used by another program; choose another port with ATRILO_PORT", *addr)
	}
	if err != nil {
		return err
	}
	local := srv()
	errs := make(chan error, 2)
	phone := reach.New(*data, *name, func(ln net.Listener) error { return srv().Serve(ln) }, func(address string) {
		if address == "" {
			s.Address.Store(nil)
		} else {
			s.Address.Store(&address)
		}
	})
	s.Phone = phone
	go func() { errs <- local.Serve(ln) }()
	if at := ln.Addr().(*net.TCPAddr); at.IP.IsUnspecified() {
		fmt.Printf("Atrilo %s is listening on port %d. Open http://<this server's address>:%d%s\n", version, at.Port, at.Port, base)
	} else {
		fmt.Printf("Atrilo %s is at http://%s%s\n", version, at, base)
	}
	if s.SetupCode != "" {
		fmt.Printf("Setup code: %s\n", s.SetupCode)
	}
	if p := player.Ready(); p != nil {
		fmt.Println("Note:", p)
	}
	// -tailscale turns the phone address on the first time; after that the
	// owner's choice in Settings stands.
	phone.Resume(*funnel)
	defer phone.Close()
	if *child {
		go answerMenu(commands, os.Stdout, *data, s, phone, worker)
	}
	select {
	case <-ctx.Done():
		stop() // a second signal ends the process at once
		// Nothing may keep a stopped Atrilo alive: a request still open, the
		// voice or the phone address. A desktop app has nobody left to serve.
		if *child {
			time.AfterFunc(2*time.Second, func() { os.Exit(0) })
			local.Close()
			return nil
		}
		time.AfterFunc(10*time.Second, func() { os.Exit(0) })
		shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		local.Shutdown(shut)
		return nil
	case err := <-errs:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

// keepLog also writes the log to a file in the library: a desktop app's output
// is seen by nobody. One older file is kept, so it cannot keep growing.
func keepLog(path string) {
	if i, err := os.Stat(path); err == nil && i.Size() > 1<<20 {
		os.Rename(path, path+".old")
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		log.Printf("log file: %v", err)
		return
	}
	log.SetOutput(io.MultiWriter(os.Stderr, f))
}

// watchParent calls gone once the process that started this one has ended.
func watchParent(parent int, gone func()) {
	for os.Getppid() == parent {
		time.Sleep(500 * time.Millisecond)
	}
	gone()
}

// setupCode is short enough to type and drawn from unambiguous characters.
func setupCode() string {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	rand.Read(b)
	for i := range b {
		b[i] = letters[int(b[i])%len(letters)]
	}
	return string(b[:4]) + "-" + string(b[4:])
}
