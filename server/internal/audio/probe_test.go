package audio

import "testing"

func TestParseMetadata(t *testing.T) {
	var info Info
	parseMetadata([]byte(";FFMETADATA1\ntitle=Part one\nalbum=The Ferry\nartist=A\\; B\n[CHAPTER]\nTIMEBASE=1/1000\nSTART=0\nEND=61500\ntitle=Quay\n"), &info)
	if info.Title != "The Ferry" || info.Author != "A; B" || len(info.Chapters) != 1 || info.Chapters[0].End != 61.5 || info.Chapters[0].Title != "Quay" {
		t.Fatalf("%+v", info)
	}
}
