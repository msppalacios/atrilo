package book

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

// EPUB builds a tiny book for tests.
func testEPUB(t *testing.T, chapter string) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, body := range map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="OPS/c.opf"/></rootfiles></container>`,
		"OPS/c.opf": `<package><metadata><title>A  Test</title><creator>Ann Writer</creator></metadata>
<manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/></spine></package>`,
		"OPS/a.xhtml": chapter,
	} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	z.Close()
	return buf.Bytes()
}

func TestEPUBKeepsTextOnly(t *testing.T) {
	b, err := Parse(context.Background(), testEPUB(t, `<html><body><h1>One</h1><p onclick="x()">Hello <em>there</em>.</p>
<script>steal()</script><img src="../../etc/passwd"/><blockquote><p>Quoted.</p></blockquote></body></html>`), "x.epub")
	if err != nil {
		t.Fatal(err)
	}
	if b.Title != "A Test" || b.Author != "Ann Writer" || len(b.Chapters) != 1 || b.Chapters[0].Title != "One" {
		t.Fatalf("got %q %q %+v", b.Title, b.Author, b.Chapters)
	}
	var got []string
	for _, bl := range b.Chapters[0].Blocks {
		got = append(got, bl.Kind+":"+bl.Text)
	}
	want := "h:One|p:Hello there.|quote:Quoted."
	if strings.Join(got, "|") != want {
		t.Errorf("got %q, want %q", strings.Join(got, "|"), want)
	}
}

func TestNotABook(t *testing.T) {
	for _, data := range [][]byte{[]byte("hello"), []byte("PK\x03\x04junk"), testEPUB(t, "<html><body><img src='x'/></body></html>")} {
		if _, err := Parse(context.Background(), data, "x"); !errors.Is(err, ErrNotABook) {
			t.Errorf("got %v", err)
		}
	}
}

func TestPalette(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 300))
	for y := range 300 {
		for x := range 200 {
			c := color.RGBA{15, 58, 82, 255}
			if y > 200 {
				c = color.RGBA{255, 112, 68, 255}
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	small, pal := Cover(buf.Bytes())
	if len(small) == 0 || strings.Count(pal, "#") != 5 {
		t.Fatalf("got %d bytes, %s", len(small), pal)
	}
}
