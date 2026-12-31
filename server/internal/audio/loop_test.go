package audio

import (
	"bytes"
	"io"
	"math"
	"os/exec"
	"testing"
)

func TestSoundscapesAreWholeLoops(t *testing.T) {
	for _, s := range Sounds {
		b, err := soundFiles.ReadFile("sounds/" + s.ID + ".mp3")
		if err != nil {
			t.Fatal(err)
		}
		i := 0
		for i < len(b) {
			n := frameLen(b[i:])
			if n == 0 {
				t.Fatalf("%s: no frame at %d", s.ID, i)
			}
			i += n
		}
		if i != len(b) {
			t.Fatalf("%s: ends within a frame", s.ID)
		}
		f, _ := SoundFile(s.ID, 100)
		if _, err := f.Seek(int64(len(b))-10, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		got := make([]byte, 20)
		if _, err := io.ReadFull(f, got); err != nil || !bytes.Equal(got, append(append([]byte{}, b[len(b)-10:]...), b[:10]...)) {
			t.Fatalf("%s: the join is not whole: %v", s.ID, err)
		}
	}
}

func loudness(t *testing.T, mp3 []byte) float64 {
	t.Helper()
	cmd := exec.Command("ffmpeg", "-v", "error", "-xerror", "-i", "pipe:0", "-f", "s16le", "-")
	cmd.Stdin = bytes.NewReader(mp3)
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		t.Fatalf("it does not play: %v", err)
	}
	var sum float64
	for i := 0; i+1 < len(out); i += 2 {
		v := float64(int16(uint16(out[i]) | uint16(out[i+1])<<8))
		sum += v * v
	}
	return 10 * math.Log10(sum/float64(len(out)/2)+1)
}

func TestQuieter(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("no ffmpeg")
	}
	b, _ := soundFiles.ReadFile("sounds/hush.mp3")
	b = b[:417*400]
	full := loudness(t, b)
	for _, c := range []struct{ level, down int }{{100, 0}, {70, 5}, {30, 16}} {
		if got := full - loudness(t, quieter(b, c.level)); math.Abs(got-float64(c.down)) > 1 {
			t.Errorf("at %d of 100 it is %.1f dB quieter, not about %d", c.level, got, c.down)
		}
	}
	if l := loudness(t, quieter(b, 0)); l > 3 {
		t.Errorf("off is still heard: %.1f", l)
	}
}
