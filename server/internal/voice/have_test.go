package voice

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// A model another program already keeps is used where it matches exactly.
func TestBorrow(t *testing.T) {
	hub := t.TempDir()
	t.Setenv("HF_HUB_CACHE", hub)
	at := filepath.Join(hub, "models--onnx-community--Kokoro-82M-v1.0-ONNX-timestamped", "snapshots", "abc", "onnx")
	os.MkdirAll(at, 0o700)
	os.WriteFile(filepath.Join(at, "m.onnx"), []byte("model"), 0o600)
	sum := sha256.Sum256([]byte("model"))
	dir := t.TempDir()

	borrow(File{modelRepo + "onnx/m.onnx", "wrong", "model.onnx"}, filepath.Join(dir, "model.onnx"))
	if Kept(dir) != 0 {
		t.Fatal("took a File that does not match")
	}
	borrow(File{modelRepo + "onnx/m.onnx", hex.EncodeToString(sum[:]), "model.onnx"}, filepath.Join(dir, "model.onnx"))
	if Kept(dir) != 5 {
		t.Fatal("did not take the matching file")
	}
	if err := Remove(dir); err != nil || Kept(dir) != 0 {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(at, "m.onnx")); err != nil {
		t.Fatal("removing ours must leave theirs")
	}
}
