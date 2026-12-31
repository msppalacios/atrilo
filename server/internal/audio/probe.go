package audio

// What a person's own recording says about itself.

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"atrilo/internal/child"
)

// Info is the metadata of an audio file.
type Info struct {
	Seconds       float64
	Title, Author string
	Chapters      []Chapter
	Cover         []byte
}

// Chapter is a named stretch of one file.
type Chapter struct {
	Title      string
	Start, End float64
}

var durationLine = regexp.MustCompile(`Duration: (\d+):(\d\d):(\d\d(?:\.\d+)?)`)

// Probe reads a file of the given FFmpeg format, "mp3" or "mov". The format is
// fixed so that a file cannot be taken for a playlist that opens other files.
func (p *Player) Probe(ctx context.Context, path, format string) (Info, error) {
	var info Info
	if err := p.Ready(); err != nil {
		return info, err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	in := []string{"-hide_banner", "-protocol_whitelist", "file", "-f", format, "-i", path}
	var meta, said bytes.Buffer
	cmd := child.CommandContext(ctx, p.ffmpeg, append(in, "-f", "ffmetadata", "pipe:1")...)
	cmd.Stdout, cmd.Stderr = &meta, &said
	if err := cmd.Run(); err != nil {
		return info, errors.New("that audio file cannot be read")
	}
	m := durationLine.FindStringSubmatch(said.String())
	if m == nil || !strings.Contains(said.String(), "Audio:") {
		return info, errors.New("that audio file cannot be read")
	}
	h, _ := strconv.Atoi(m[1])
	min, _ := strconv.Atoi(m[2])
	sec, _ := strconv.ParseFloat(m[3], 64)
	info.Seconds = float64(h*3600+min*60) + sec
	parseMetadata(meta.Bytes(), &info)
	// Most files have no picture, and then this fails.
	cover, err := child.CommandContext(ctx, p.ffmpeg, append(append([]string{"-v", "error"}, in...),
		"-an", "-frames:v", "1", "-c:v", "mjpeg", "-f", "image2pipe", "pipe:1")...).Output()
	if err == nil {
		info.Cover = cover
	}
	return info, nil
}

// parseMetadata reads FFmpeg's ffmetadata text.
func parseMetadata(text []byte, info *Info) {
	sc := bufio.NewScanner(bytes.NewReader(text))
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	var section string
	base := 0.001
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "[") {
			section, base = line, 0.001
			if line == "[CHAPTER]" {
				info.Chapters = append(info.Chapters, Chapter{})
			}
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.NewReplacer(`\\`, `\`, `\=`, "=", `\;`, ";", `\#`, "#").Replace(v)
		switch {
		case section == "" && k == "album":
			info.Title = v
		case section == "" && k == "title" && info.Title == "":
			info.Title = v
		case section == "" && (k == "artist" || k == "album_artist") && info.Author == "":
			info.Author = v
		case section == "[CHAPTER]":
			c := &info.Chapters[len(info.Chapters)-1]
			switch k {
			case "TIMEBASE":
				a, b, _ := strings.Cut(v, "/")
				num, _ := strconv.ParseFloat(a, 64)
				den, _ := strconv.ParseFloat(b, 64)
				if num > 0 && den > 0 {
					base = num / den
				}
			case "START", "END":
				n, _ := strconv.ParseFloat(v, 64)
				if k == "START" {
					c.Start = n * base
				} else {
					c.End = n * base
				}
			case "title":
				c.Title = v
			}
		}
	}
}
