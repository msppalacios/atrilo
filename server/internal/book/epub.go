package book

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Limits against zip bombs and absurd files.
const (
	maxEntries  = 20000
	maxEntry    = 40 << 20
	maxUnpacked = 600 << 20
)

type archive struct {
	files map[string]*zip.File
	read  int64
}

func (a *archive) get(name string) ([]byte, error) {
	f, ok := a.files[name]
	if !ok {
		return nil, fmt.Errorf("missing %q", name)
	}
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, maxEntry+1))
	if err != nil {
		return nil, err
	}
	a.read += int64(len(b))
	if len(b) > maxEntry || a.read > maxUnpacked {
		return nil, errors.New("the file unpacks to more than Atrilo accepts")
	}
	return b, nil
}

type opf struct {
	Title   []string `xml:"metadata>title"`
	Creator []string `xml:"metadata>creator"`
	Subject []string `xml:"metadata>subject"`
	Meta    []struct {
		Name    string `xml:"name,attr"`
		Content string `xml:"content,attr"`
	} `xml:"metadata>meta"`
	Items []struct {
		ID    string `xml:"id,attr"`
		Href  string `xml:"href,attr"`
		Type  string `xml:"media-type,attr"`
		Props string `xml:"properties,attr"`
	} `xml:"manifest>item"`
	Spine []struct {
		IDRef  string `xml:"idref,attr"`
		Linear string `xml:"linear,attr"`
	} `xml:"spine>itemref"`
}

func resolve(base, href string) string {
	href, _, _ = strings.Cut(href, "#")
	if u, err := url.PathUnescape(href); err == nil {
		href = u
	}
	return path.Join(path.Dir(base), href)
}

func parseEPUB(data []byte) (*Book, error) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) > maxEntries {
		return nil, ErrNotABook
	}
	a := &archive{files: map[string]*zip.File{}}
	for _, f := range z.File {
		a.files[f.Name] = f
	}
	if _, drm := a.files["META-INF/rights.xml"]; drm {
		return nil, errors.Join(ErrNotABook, errors.New("this book is copy protected"))
	}
	var container struct {
		Root []struct {
			Path string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	raw, err := a.get("META-INF/container.xml")
	if err != nil || xml.Unmarshal(raw, &container) != nil || len(container.Root) == 0 {
		return nil, ErrNotABook
	}
	opfPath := container.Root[0].Path
	var p opf
	if raw, err = a.get(opfPath); err != nil || xml.Unmarshal(raw, &p) != nil {
		return nil, ErrNotABook
	}

	b := &Book{Format: "epub", Images: map[string][]byte{}}
	if len(p.Title) > 0 {
		b.Title = p.Title[0]
	}
	b.Author = strings.Join(p.Creator, ", ")
	b.Subjects = p.Subject

	hrefs, types := map[string]string{}, map[string]string{}
	var cover, nav, ncx string
	for _, it := range p.Items {
		hrefs[it.ID], types[it.ID] = resolve(opfPath, it.Href), it.Type
		switch {
		case strings.Contains(it.Props, "cover-image"):
			cover = hrefs[it.ID]
		case strings.Contains(it.Props, "nav"):
			nav = hrefs[it.ID]
		case it.Type == "application/x-dtbncx+xml":
			ncx = hrefs[it.ID]
		}
	}
	for _, m := range p.Meta {
		if cover == "" && m.Name == "cover" {
			cover = hrefs[m.Content]
		}
	}
	if cover != "" {
		b.Cover, _ = a.get(cover)
	}
	titles := tocTitles(a, nav, ncx)

	images := map[string]string{} // archive path -> name in b.Images
	imageCount := 0
	for _, ref := range p.Spine {
		name := hrefs[ref.IDRef]
		if ref.Linear == "no" || name == "" || !strings.Contains(types[ref.IDRef], "html") {
			continue
		}
		raw, err := a.get(name)
		if err != nil {
			return nil, errors.Join(ErrNotABook, err)
		}
		doc, err := html.Parse(bytes.NewReader(raw))
		if err != nil {
			continue
		}
		blocks := extract(doc, func(src string) string {
			full := resolve(name, src)
			if n, ok := images[full]; ok {
				return n
			}
			img, err := a.get(full)
			if err != nil || imageType(img) == "" || len(images) >= 2000 {
				return ""
			}
			imageCount++
			n := fmt.Sprintf("%d.%s", imageCount, imageType(img))
			images[full], b.Images[n] = n, img
			return n
		})
		if len(blocks) == 0 {
			continue
		}
		title, listed := titles[name]
		// A file the table of contents does not list continues the chapter before it.
		if !listed && len(titles) > 0 && len(b.Chapters) > 0 {
			last := &b.Chapters[len(b.Chapters)-1]
			last.Blocks = append(last.Blocks, blocks...)
			continue
		}
		if title == "" {
			for _, bl := range blocks {
				if bl.Kind == "h" {
					title = truncate(bl.Text, 120)
					break
				}
			}
		}
		if title == "" {
			title = fmt.Sprintf("Part %d", len(b.Chapters)+1)
		}
		b.Chapters = append(b.Chapters, Chapter{title, blocks})
	}
	return b, nil
}

// imageType names the raster formats Atrilo serves. SVG is refused: it can script.
func imageType(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte("\xff\xd8\xff")):
		return "jpg"
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "png"
	case bytes.HasPrefix(b, []byte("GIF8")):
		return "gif"
	case len(b) > 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return "webp"
	}
	return ""
}

// ImageType is imageType for callers outside the package.
func ImageType(b []byte) string { return imageType(b) }

func tocTitles(a *archive, nav, ncx string) map[string]string {
	out := map[string]string{}
	add := func(base, href, title string) {
		if t := clean(title); href != "" && t != "" {
			if k := resolve(base, href); out[k] == "" {
				out[k] = truncate(t, 120)
			}
		}
	}
	if raw, err := a.get(nav); nav != "" && err == nil {
		if doc, err := html.Parse(bytes.NewReader(raw)); err == nil {
			for n := range doc.Descendants() {
				if n.DataAtom != atom.Nav || !strings.Contains(attr(n, "epub:type"), "toc") {
					continue
				}
				for l := range n.Descendants() {
					if l.DataAtom == atom.A {
						add(nav, attr(l, "href"), text(l))
					}
				}
			}
		}
	}
	if raw, err := a.get(ncx); len(out) == 0 && ncx != "" && err == nil {
		type point struct {
			Label string `xml:"navLabel>text"`
			Src   struct {
				Src string `xml:"src,attr"`
			} `xml:"content"`
			Points []point `xml:"navPoint"`
		}
		var doc struct {
			Points []point `xml:"navMap>navPoint"`
		}
		if xml.Unmarshal(raw, &doc) == nil {
			var walk func([]point)
			walk = func(ps []point) {
				for _, p := range ps {
					add(ncx, p.Src.Src, p.Label)
					walk(p.Points)
				}
			}
			walk(doc.Points)
		}
	}
	return out
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		k := a.Key
		if a.Namespace != "" {
			k = a.Namespace + ":" + k
		}
		if k == key {
			return a.Val
		}
	}
	return ""
}

func text(n *html.Node) string {
	var sb strings.Builder
	for d := range n.Descendants() {
		if d.Type == html.TextNode {
			sb.WriteString(d.Data)
		}
	}
	return sb.String()
}

// extract keeps only text and images. Scripts, styles and attributes are dropped.
func extract(doc *html.Node, image func(src string) string) []Block {
	var out []Block
	var sb strings.Builder
	kind := "p"
	flush := func() {
		if t := clean(sb.String()); t != "" {
			out = append(out, Block{Kind: kind, Text: truncate(t, 20000)})
		}
		sb.Reset()
	}
	var walk func(n *html.Node, k string, depth int)
	walk = func(n *html.Node, k string, depth int) {
		if depth > 200 {
			return
		}
		switch n.Type {
		case html.TextNode:
			sb.WriteString(n.Data)
			return
		case html.ElementNode:
			switch n.DataAtom {
			case atom.Script, atom.Style, atom.Head, atom.Template, atom.Iframe, atom.Object:
				return
			case atom.Img, atom.Image:
				src := attr(n, "src")
				if src == "" {
					src = attr(n, "xlink:href")
				}
				if src == "" {
					src = attr(n, "href")
				}
				if name := image(src); name != "" {
					flush()
					out = append(out, Block{Kind: "img", Text: truncate(clean(attr(n, "alt")), 500), Src: name})
				}
				return
			case atom.Br:
				sb.WriteByte(' ')
				return
			case atom.Td, atom.Th:
				sb.WriteByte(' ')
			}
		}
		block := ""
		if n.Type == html.ElementNode {
			switch n.DataAtom {
			case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
				block = "h"
			case atom.Blockquote:
				block = "quote"
			case atom.Li:
				block = "li"
			case atom.P, atom.Div, atom.Section, atom.Article, atom.Tr, atom.Table, atom.Ul, atom.Ol, atom.Pre, atom.Figure, atom.Figcaption, atom.Dt, atom.Dd, atom.Hr:
				block = k
			}
		}
		if block != "" {
			flush()
			kind, k = block, block
		}
		for c := range n.ChildNodes() {
			walk(c, k, depth+1)
		}
		if block != "" {
			flush()
			kind = "p"
		}
	}
	walk(doc, "p", 0)
	flush()
	return out
}
