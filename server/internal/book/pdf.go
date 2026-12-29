package book

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/jpeg"
	"strings"
	"sync"
	"time"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
)

const (
	maxPages     = 5000
	pagesPerPart = 12
)

// PDFium runs inside a WebAssembly sandbox, so a hostile PDF stays boxed in.
var pool = sync.OnceValues(func() (pdfium.Pool, error) {
	return webassembly.Init(webassembly.Config{MinIdle: 0, MaxIdle: 1, MaxTotal: 2})
})

func parsePDF(ctx context.Context, data []byte) (*Book, error) {
	p, err := pool()
	if err != nil {
		return nil, fmt.Errorf("starting the PDF reader: %w", err)
	}
	inst, err := p.GetInstance(30 * time.Second)
	if err != nil {
		return nil, err
	}
	defer inst.Close()
	doc, err := inst.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		return nil, errors.Join(ErrNotABook, errors.New("the PDF cannot be opened"))
	}
	ref := doc.Document
	count, err := inst.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: ref})
	if err != nil || count.PageCount == 0 || count.PageCount > maxPages {
		return nil, ErrNotABook
	}
	b := &Book{Format: "pdf", Images: map[string][]byte{}}
	meta := func(tag string) string {
		r, err := inst.FPDF_GetMetaText(&requests.FPDF_GetMetaText{Document: ref, Tag: tag})
		if err != nil {
			return ""
		}
		return r.Value
	}
	b.Title, b.Author = meta("Title"), meta("Author")
	b.Cover = render(inst, ref)

	var part []Block
	for i := range count.PageCount {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		r, err := inst.GetPageText(&requests.GetPageText{Page: requests.Page{ByIndex: &requests.PageByIndex{Document: ref, Index: i}}})
		if err == nil {
			part = append(part, paragraphs(r.Text)...)
		}
		if (i+1)%pagesPerPart == 0 || i == count.PageCount-1 {
			if len(part) > 0 {
				first := i/pagesPerPart*pagesPerPart + 1
				b.Chapters = append(b.Chapters, Chapter{fmt.Sprintf("Pages %d to %d", first, i+1), part})
			}
			part = nil
		}
	}
	return b, nil
}

func render(inst pdfium.Pdfium, ref references.FPDF_DOCUMENT) []byte {
	r, err := inst.RenderPageInDPI(&requests.RenderPageInDPI{DPI: 60, Page: requests.Page{ByIndex: &requests.PageByIndex{Document: ref, Index: 0}}})
	if err != nil {
		return nil
	}
	defer r.Cleanup()
	var out bytes.Buffer
	if jpeg.Encode(&out, r.Result.Image, &jpeg.Options{Quality: 85}) != nil {
		return nil
	}
	return out.Bytes()
}

// paragraphs joins a page's hard-wrapped lines. A blank line, or a short line
// ending a sentence, closes a paragraph.
func paragraphs(page string) []Block {
	lines := strings.Split(strings.ReplaceAll(page, "\r", ""), "\n")
	longest := 0
	for _, l := range lines {
		longest = max(longest, len([]rune(l)))
	}
	var out []Block
	var sb strings.Builder
	flush := func() {
		if t := clean(sb.String()); t != "" {
			out = append(out, Block{Kind: "p", Text: truncate(t, 20000)})
		}
		sb.Reset()
	}
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" {
			flush()
			continue
		}
		// PDFium marks a word split across lines with U+0002.
		if joined, ok := strings.CutSuffix(t, "\u0002"); ok {
			sb.WriteString(joined)
			continue
		}
		sb.WriteString(t)
		sb.WriteByte(' ')
		if len([]rune(t)) < longest*3/4 && strings.ContainsRune(".!?:\"”", []rune(t)[len([]rune(t))-1]) {
			flush()
		}
	}
	flush()
	return out
}
