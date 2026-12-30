// Package book turns an untrusted EPUB or PDF into plain blocks. Nothing from
// the file's own markup or scripts is ever shown to a reader.
package book

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrNotABook marks files Atrilo turns down, with a short reason for the reader.
var ErrNotABook = errors.New("not a book Atrilo can read")

// Block is one paragraph-sized piece of a book.
type Block struct {
	Kind string // p, h, quote, li, img
	Text string // for img: the alt text
	Src  string // for img: a name in Book.Images
}

type Chapter struct {
	Title  string
	Blocks []Block
}

type Book struct {
	Title, Author, Format string
	Chapters              []Chapter
	Subjects              []string // what the file says it is about
	Cover                 []byte   // encoded image, may be nil
	Images                map[string][]byte
}

// Parse reads a book from its bytes; name is used only as a last-resort title.
func Parse(ctx context.Context, data []byte, name string) (*Book, error) {
	var b *Book
	var err error
	switch {
	case bytes.HasPrefix(data, []byte("%PDF-")):
		b, err = parsePDF(ctx, data)
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		b, err = parseEPUB(data)
	default:
		err = ErrNotABook
	}
	if err != nil {
		return nil, err
	}
	if b.Words() == 0 {
		return nil, errors.Join(ErrNotABook, errors.New("no readable text"))
	}
	if b.Title = clean(b.Title); b.Title == "" {
		if i := strings.LastIndexByte(name, '.'); i > 0 {
			name = name[:i]
		}
		b.Title = clean(name)
	}
	b.Title = truncate(b.Title, 300)
	if b.Author = truncate(clean(b.Author), 200); b.Author == "" {
		b.Author = "Unknown author"
	}
	return b, nil
}

// Words counts words across the book.
func (b *Book) Words() (n int) {
	for _, c := range b.Chapters {
		for _, bl := range c.Blocks {
			if bl.Kind != "img" {
				n += len(strings.Fields(bl.Text))
			}
		}
	}
	return n
}

// clean collapses whitespace and drops control characters.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || r == utf8.RuneError || r == '\u00ad' {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
