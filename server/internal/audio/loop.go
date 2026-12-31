package audio

import (
	"errors"
	"io"
	"math"
)

// night is about how long a soundscape plays before its stream ends, in bytes
// at 128 kbit/s: eight hours.
const night = 8 * 3600 * 16000

// loop is a recording over and over as one long file. Each soundscape's file is
// a whole number of MP3 frames whose end runs into its start, so joining copies
// of it leaves nothing to hear, and a phone with its screen locked needs no
// help from the page to go on.
type loop struct {
	one []byte
	at  int64
	len int64
}

func (l *loop) Read(p []byte) (int, error) {
	if l.at >= l.len {
		return 0, io.EOF
	}
	n := copy(p, l.one[l.at%int64(len(l.one)):])
	l.at += int64(n)
	return n, nil
}

func (l *loop) Seek(to int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		to += l.at
	case io.SeekEnd:
		to += l.len
	}
	if to < 0 {
		return 0, errors.New("before the start")
	}
	l.at = to
	return to, nil
}

// quieter turns an MP3 down without making it again: every frame says how loud
// it is, in steps of 1.5 dB. For phones that do not let a page set the volume.
func quieter(b []byte, level int) []byte {
	level = min(max(level, 0), 100)
	// The same curve as the page's own volume.
	steps := 255
	if level > 0 {
		steps = int(math.Round(-30 * math.Log10(float64(level)/100) / 1.505))
	}
	out := append([]byte(nil), b...)
	for i := 0; i+36 <= len(out); {
		n := frameLen(out[i:])
		if n == 0 {
			break
		}
		// After the header: 20 bits, then 59 for each of two halves and two
		// channels, with the loudness in bits 21 to 28.
		for part := range 4 {
			bit := (i+4)*8 + 20 + 59*part + 21
			set8(out, bit, max(0, get8(out, bit)-steps))
		}
		i += n
	}
	return out
}

// frameLen is the length of a stereo 44.1 kHz MPEG-1 Layer III frame, or 0.
func frameLen(h []byte) int {
	rates := [...]int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320, 0}
	if h[0] != 0xff || h[1] != 0xfb || h[2]&0x0c != 0 || h[3]>>6 == 3 {
		return 0
	}
	return 144000*rates[h[2]>>4]/44100 + int(h[2]>>1&1)
}

func get8(b []byte, bit int) int {
	return int(uint16(b[bit/8])<<8|uint16(b[bit/8+1])) >> (8 - bit%8) & 0xff
}

func set8(b []byte, bit, v int) {
	shift := 8 - bit%8
	w := uint16(b[bit/8])<<8 | uint16(b[bit/8+1])
	w = w&^(0xff<<shift) | uint16(v)<<shift
	b[bit/8], b[bit/8+1] = byte(w>>8), byte(w)
}
