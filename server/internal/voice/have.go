package voice

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// borrow takes a file of the voice from the Hugging Face cache, where other
// programs keep the same model, instead of downloading it again. Only an exact
// copy is taken: the checksum must match. A link costs no extra space.
func borrow(f File, dest string) {
	at, ok := strings.CutPrefix(f.URL, modelRepo)
	if !ok {
		return
	}
	if _, err := os.Stat(dest); err == nil {
		return
	}
	for _, found := range cached(at) {
		real, err := filepath.EvalSymlinks(found)
		if err != nil || !matches(real, f.Sum) {
			continue
		}
		if os.Link(real, dest) == nil || copyFile(real, dest) == nil {
			return
		}
	}
}

// cached lists where the Hugging Face cache would keep a file of the model.
func cached(at string) []string {
	hub := os.Getenv("HF_HUB_CACHE")
	if hub == "" {
		home := os.Getenv("HF_HOME")
		if home == "" {
			user, err := os.UserHomeDir()
			if err != nil {
				return nil
			}
			home = filepath.Join(user, ".cache", "huggingface")
		}
		hub = filepath.Join(home, "hub")
	}
	found, _ := filepath.Glob(filepath.Join(hub, "models--onnx-community--Kokoro-82M-v1.0-ONNX-timestamped", "snapshots", "*", filepath.FromSlash(at)))
	return found
}

func matches(path, sum string) bool {
	in, err := os.Open(path)
	if err != nil {
		return false
	}
	defer in.Close()
	h := sha256.New()
	_, err = io.Copy(h, in)
	return err == nil && hex.EncodeToString(h.Sum(nil)) == sum
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(to), "download-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(out.Name(), to)
}

// Kept is the space the downloaded voice takes in dir.
func Kept(dir string) (total int64) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
			total += info.Size()
		}
	}
	return total
}

// Remove deletes the downloaded voice. It is downloaded again when next wanted.
func Remove(dir string) error {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	for _, e := range entries {
		if err2 := os.Remove(filepath.Join(dir, e.Name())); err == nil {
			err = err2
		}
	}
	return err
}

// Needed is about how much getting the first voice downloads here, in MB.
func Needed() int {
	if platform().archive == "" {
		return 0
	}
	library := 14
	if strings.Contains(platform().archive, "osx") {
		library = 39
	}
	// The model is 93 MB wherever it runs.
	return 93 + library
}
