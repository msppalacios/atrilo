// Package voice runs the built-in voice (Kokoro) on this computer, with no
// account and nothing sent anywhere.
package voice

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
)

const (
	modelRepo = "https://huggingface.co/onnx-community/Kokoro-82M-v1.0-ONNX-timestamped/resolve/dd4401a9add81ac692d20e240d22ec9dda82cc29/"
	ortRepo   = "https://github.com/microsoft/onnxruntime/releases/download/v1.32.0/"
)

// Voice is one built-in voice.
type Voice struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	About string `json:"about"`
	sum   string
}

// Voices are the built-in English voices. The first is the default.
var Voices = []Voice{
	{"af_heart", "Heart", "Warm, American", "d583ccff3cdca2f7fae535cb998ac07e9fcb90f09737b9a41fa2734ec44a8f0b"},
	{"af_bella", "Bella", "Bright, American", "f69d836209b78eb8c66e75e3cda491e26ea838a3674257e9d4e5703cbaf55c8b"},
	{"bf_emma", "Emma", "Measured, British", "669fe0647f9dd04fcab92f1439a40eeb4c8b4ab1f82e4996fe3d918ce4a63b73"},
	{"af_nicole", "Nicole", "Close and quiet, American", "cd2191ab31b914ed7b318416b0e4440fdf392ddad9106a060819aa600a64f59a"},
	{"am_michael", "Michael", "Steady, American", "1d1f21dd8da39c30705cd4c75d039d265e9bc4a2a93ed09bc9e1b1225eb95ba1"},
	{"am_fenrir", "Fenrir", "Low, American", "c27989f741f7ee34d273a39d8a595cc0837d35f5ced9a29b7cc162614616df43"},
	{"bm_george", "George", "Older, British", "c4b235a4c1f2cd3b939fed08b899ce9385638b763f7b73a59616c4fc9bd6c9bc"},
}

// Find looks a built-in voice up by id.
func Find(id string) (Voice, bool) {
	for _, v := range Voices {
		if v.ID == id {
			return v, true
		}
	}
	return Voice{}, false
}

// File is something to download, checked against its SHA-256.
type File struct{ URL, Sum, Name string }

type runtimeFile struct{ archive, sum, lib string }

var runtimes = map[string]runtimeFile{
	"linux/amd64":  {"onnxruntime-linux-x64-1.32.0.tgz", "bb169b7e374731730d2ae406fb39de7be4b315f413a9132efe896261c31bb503", "libonnxruntime-1.32.so"},
	"linux/arm64":  {"onnxruntime-linux-aarch64-1.32.0.tgz", "81a46251dd90da4122f4b9ceb4433f836fbc79ee1eddffca7c09033af81a1939", "libonnxruntime-1.32.so"},
	"darwin/arm64": {"onnxruntime-osx-arm64-1.32.0.tgz", "8ddca23f532b9d4fbb279ba9b08dab6c0ac94fdc9aec2eb44a1db7049216c043", "libonnxruntime-1.32.dylib"},
}

func platform() runtimeFile { return runtimes[runtime.GOOS+"/"+runtime.GOARCH] }

// Supported reports whether the built-in voice can run here, and why not.
func Supported() error {
	if _, ok := runtimes[runtime.GOOS+"/"+runtime.GOARCH]; !ok {
		return fmt.Errorf("the built-in voice does not run on %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	_, err := espeak()
	return err
}

// Installed reports whether the download for a voice is already in dir.
func Installed(dir, id string) bool {
	for _, p := range []string{"model.onnx", "tokenizer.json", platform().lib, id + ".bin"} {
		if _, err := os.Stat(filepath.Join(dir, p)); err != nil {
			return false
		}
	}
	return true
}

// How far the download under way has got, in bytes.
var got, want atomic.Int64

// Progress reports the bytes fetched and expected. Both are zero when nothing
// is being fetched, and want is zero if the size is not known.
func Progress() (done, total int64) { return got.Load(), want.Load() }

// size asks how large the files still missing are, or gives zero if one will not say.
func size(ctx context.Context, files []File, dir string) (total int64) {
	for _, f := range files {
		if _, err := os.Stat(filepath.Join(dir, f.Name)); err == nil {
			continue
		}
		req, err := http.NewRequestWithContext(ctx, "HEAD", f.URL, nil)
		if err != nil {
			return 0
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK || res.ContentLength <= 0 {
			return 0
		}
		total += res.ContentLength
	}
	return total
}

type counter struct{}

func (counter) Write(p []byte) (int, error) { got.Add(int64(len(p))); return len(p), nil }

// Ensure downloads anything missing for a voice, checking every checksum.
func Ensure(ctx context.Context, dir, id string) error {
	v, ok := Find(id)
	if !ok {
		return errors.New("unknown voice")
	}
	if err := Supported(); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	files := []File{
		{modelRepo + "onnx/model_quantized.onnx", "c0c02b3299fd97c34ea92a98e6d41eaa1a739c8f77bf685aac34bd7b34c1132c", "model.onnx"},
		{modelRepo + "tokenizer.json", "77a02c8e164413299b4b4c403b14f8e0e1c1b727db4d46a09d6327b861060a34", "tokenizer.json"},
		{modelRepo + "voices/" + v.ID + ".bin", v.sum, v.ID + ".bin"},
	}
	rt := platform()
	lib := filepath.Join(dir, rt.lib)
	_, missing := os.Stat(lib)
	library := File{ortRepo + rt.archive, rt.sum, rt.archive}
	if missing != nil {
		files = append(files, library)
	}
	// What a download cut off by a stop left behind.
	left, _ := filepath.Glob(filepath.Join(dir, "download-*"))
	for _, p := range left {
		os.Remove(p)
	}
	got.Store(0)
	want.Store(size(ctx, files, dir))
	defer func() {
		got.Store(0)
		want.Store(0)
	}()
	for _, f := range files {
		borrow(f, filepath.Join(dir, f.Name))
		if err := fetch(ctx, f, filepath.Join(dir, f.Name)); err != nil {
			return err
		}
	}
	if missing == nil {
		return nil
	}
	tgz := filepath.Join(dir, rt.archive)
	defer os.Remove(tgz)
	return unpackLibrary(tgz, lib)
}

// LibraryName is the file of the runtime that models run on here.
func LibraryName() string { return platform().lib }

// EnsureModel gets another model's files into dir, with the runtime beside
// them: the voice's own copy where there is one.
func EnsureModel(ctx context.Context, dir, voiceDir string, files []File) error {
	rt := platform()
	if rt.archive == "" {
		return fmt.Errorf("models do not run on %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for _, f := range files {
		if err := fetch(ctx, f, filepath.Join(dir, f.Name)); err != nil {
			return err
		}
	}
	lib := filepath.Join(dir, rt.lib)
	if _, err := os.Stat(lib); err == nil {
		return nil
	}
	if have := filepath.Join(voiceDir, rt.lib); voiceDir != "" && (os.Link(have, lib) == nil || copyFile(have, lib) == nil) {
		return nil
	}
	tgz := filepath.Join(dir, rt.archive)
	defer os.Remove(tgz)
	if err := fetch(ctx, File{ortRepo + rt.archive, rt.sum, rt.archive}, tgz); err != nil {
		return err
	}
	return unpackLibrary(tgz, lib)
}

func fetch(ctx context.Context, f File, dest string) error {
	if _, err := os.Stat(dest); err == nil {
		return nil // verified before it was renamed into place
	}
	req, err := http.NewRequestWithContext(ctx, "GET", f.URL, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return unreached(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading the voice: %s", res.Status)
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), "download-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h, counter{}), io.LimitReader(res.Body, 1<<29)); err != nil {
		if errors.Is(err, syscall.ENOSPC) {
			return errors.New("there is not enough free space for the voice; free some and try again")
		}
		return unreached(err)
	}
	if hex.EncodeToString(h.Sum(nil)) != f.Sum {
		return fmt.Errorf("the download of %s does not match its checksum", path.Base(f.URL))
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dest)
}

// unreached says a download failed in words a reader can act on. The cause is kept
// for the log.
func unreached(err error) error {
	log.Printf("voice download: %v", err)
	return errors.New("the voice could not be downloaded; check the internet connection and try again")
}

// unpackLibrary takes the one versioned shared library out of the release tarball.
func unpackLibrary(tgz, dest string) error {
	f, err := os.Open(tgz)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err != nil {
			return fmt.Errorf("the voice runtime is not in the download: %w", err)
		}
		base := path.Base(h.Name)
		if h.Typeflag != tar.TypeReg || !strings.HasPrefix(base, "libonnxruntime") || strings.Contains(base, "providers") ||
			!(strings.Contains(base, ".so") || strings.HasSuffix(base, ".dylib")) {
			continue
		}
		out, err := os.OpenFile(dest+".part", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o700)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, io.LimitReader(tr, 1<<28))
		if err = errors.Join(err, out.Close()); err != nil {
			return err
		}
		return os.Rename(dest+".part", dest)
	}
}
