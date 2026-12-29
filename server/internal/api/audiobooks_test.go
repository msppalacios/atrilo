package api

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// tone records a few seconds as m4a, with the given ffmetadata if any.
func tone(t *testing.T, seconds int, metadata string) []byte {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "a.m4a")
	// Written here: the FFmpeg in the Mac app makes no sounds of its own.
	wav := filepath.Join(dir, "in.wav")
	size := 16000 * seconds
	head := []byte("RIFF\x00\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x40\x1f\x00\x00\x80\x3e\x00\x00\x02\x00\x10\x00data\x00\x00\x00\x00")
	binary.LittleEndian.PutUint32(head[4:], uint32(36+size))
	binary.LittleEndian.PutUint32(head[40:], uint32(size))
	samples := make([]byte, size)
	for i := 0; i < size; i += 2 {
		binary.LittleEndian.PutUint16(samples[i:], uint16(i*397%8000))
	}
	if err := os.WriteFile(wav, append(head, samples...), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-v", "error", "-i", wav}
	if metadata != "" {
		meta := filepath.Join(dir, "meta")
		if err := os.WriteFile(meta, []byte(";FFMETADATA1\n"+metadata), 0o600); err != nil {
			t.Fatal(err)
		}
		args = append(args, "-i", meta, "-map_metadata", "1", "-map_chapters", "1")
	}
	if b, err := exec.Command("ffmpeg", append(args, "-c:a", "aac", out)...).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestOwnAudiobooks(t *testing.T) {
	s, someone := start(t)
	if s.Player.Ready() != nil {
		t.Skip("no ffmpeg")
	}
	ana := someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	text := idOf(t, ana.do("POST", "/api/books?name=a.epub", epub(t, "The Ferry"), 200))

	m4b := tone(t, 6, "album=The Ferry: A Novel\nartist=A. Writer\n[CHAPTER]\nTIMEBASE=1/1000\nSTART=0\nEND=2000\ntitle=Quay\n[CHAPTER]\nTIMEBASE=1/1000\nSTART=2000\nEND=6000\ntitle=Crossing\n")
	raw := ana.do("POST", "/api/books?name=ferry.m4b", m4b, 200)
	audio := idOf(t, raw)
	if !strings.Contains(string(raw), `"match":{"id":`+text) || !strings.Contains(string(raw), `"author":"A. Writer"`) || !strings.Contains(string(raw), `"blocks":6`) {
		t.Errorf("added: %s", raw)
	}
	var full struct {
		Chapters []chapterRow
		Tracks   []trackRow
	}
	json.Unmarshal(ana.do("GET", "/api/books/"+audio, nil, 200), &full)
	if len(full.Chapters) != 2 || full.Chapters[1].Title != "Crossing" || full.Chapters[1].First != 2 || full.Tracks[1].Start != 2 {
		t.Fatalf("chapters: %+v", full)
	}
	if got := ana.do("GET", "/api/books/"+audio+"/audio/1", nil, 200); !bytes.Equal(got, m4b) {
		t.Error("the recording came back changed")
	}
	ana.do("GET", "/api/books/"+audio+"/audio/9", nil, 404)
	ana.do("PUT", "/api/books/"+audio+"/position", map[string]int{"block": 5}, 204)

	ana.do("PUT", "/api/books/"+text+"/recording", map[string]any{"audio": json.Number(audio)}, 204)
	ana.do("PUT", "/api/books/"+audio+"/recording", map[string]any{"audio": json.Number(text)}, 400)
	if got := string(ana.do("GET", "/api/books/"+text, nil, 200)); !strings.Contains(got, `"recording":`+audio) {
		t.Errorf("together: %s", got)
	}

	// A zip of parts, in the order their numbers count.
	var zipped bytes.Buffer
	z := zip.NewWriter(&zipped)
	for _, n := range []string{"Part 10.m4a", "Part 2.m4a", "notes.txt", "../evil.m4a"} {
		f, _ := z.Create(n)
		f.Write(tone(t, 1, ""))
	}
	z.Close()
	parts := idOf(t, ana.do("POST", "/api/books?name=Long+Walk.zip", zipped.Bytes(), 200))
	got := string(ana.do("GET", "/api/books/"+parts, nil, 200))
	if !strings.Contains(got, `"title":"Long Walk"`) || strings.Index(got, "Part 2") > strings.Index(got, "Part 10") {
		t.Errorf("zip: %s", got)
	}
	if _, err := os.Stat(filepath.Join(s.Store.Dir, "books", "evil.m4a")); err == nil {
		t.Error("a zip wrote outside its book")
	}
	ana.do("POST", "/api/books?name=x.mp3", []byte("ID3 but nothing else"), 400)
	if left, _ := filepath.Glob(filepath.Join(s.Store.Dir, "upload-*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}

	var inv struct{ Invite string }
	json.Unmarshal(ana.do("POST", "/api/invites", nil, 200), &inv)
	ben := someone()
	ben.do("POST", "/api/join", map[string]string{"invite": inv.Invite, "name": "Ben", "password": "password2"}, 204)
	ben.do("GET", "/api/books/"+audio+"/audio/0", nil, 404)
	ben.do("PUT", "/api/books/"+text+"/recording", map[string]any{"audio": json.Number(audio)}, 404)
	ben.do("DELETE", "/api/books/"+text+"/recording", nil, 404)
	own := idOf(t, ben.do("POST", "/api/books?name=a.epub", epub(t, "Mine"), 200))
	ben.do("PUT", "/api/books/"+own+"/recording", map[string]any{"audio": json.Number(audio)}, 404)

	ana.do("DELETE", "/api/books/"+audio, nil, 204)
	if got := string(ana.do("GET", "/api/books/"+text, nil, 200)); strings.Contains(got, `"recording"`) {
		t.Errorf("after removing the recording: %s", got)
	}
}
