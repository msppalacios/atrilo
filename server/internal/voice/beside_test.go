package voice

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSystemEspeakIsNotTakenForShipped(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "espeak-ng")
	if err := os.WriteFile(bin, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := beside(dir); got != "" {
		t.Fatalf("without its data: %q", got)
	}
	if err := os.Mkdir(filepath.Join(dir, "espeak-ng-data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := beside(dir); got != bin {
		t.Fatalf("with its data: %q", got)
	}
}
