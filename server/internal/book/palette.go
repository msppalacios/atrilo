package book

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"math"
	"math/rand/v2"
	"slices"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// Cover shrinks a cover once, at import, and reads its palette the same way the
// approved design did (dark, mid, main, light, accent).
func Cover(raw []byte) (small []byte, palette string) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width*cfg.Height > 40_000_000 {
		return nil, ""
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, ""
	}
	w := min(600, cfg.Width)
	dst := image.NewRGBA(image.Rect(0, 0, w, max(1, cfg.Height*w/cfg.Width)))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Over, nil)
	var out bytes.Buffer
	if jpeg.Encode(&out, dst, &jpeg.Options{Quality: 86}) != nil {
		return nil, ""
	}
	p, _ := json.Marshal(paletteOf(dst))
	return out.Bytes(), string(p)
}

// Square cuts the middle out of a picture for a portrait, or returns nil if the
// bytes are not one.
func Square(raw []byte) []byte {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width*cfg.Height > 40_000_000 {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	b := img.Bounds()
	side := min(b.Dx(), b.Dy())
	at := image.Pt(b.Min.X+(b.Dx()-side)/2, b.Min.Y+(b.Dy()-side)/2)
	dst := image.NewRGBA(image.Rect(0, 0, 256, 256))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, image.Rectangle{at, at.Add(image.Pt(side, side))}, draw.Over, nil)
	var out bytes.Buffer
	if jpeg.Encode(&out, dst, &jpeg.Options{Quality: 86}) != nil {
		return nil
	}
	return out.Bytes()
}

// Tiny is a cover as 60 by 90 pixels, three bytes each, for the screens to read
// its colors from.
func Tiny(cover []byte) []byte {
	img, _, err := image.Decode(bytes.NewReader(cover))
	if err != nil {
		return nil
	}
	tiny := image.NewRGBA(image.Rect(0, 0, 60, 90))
	draw.BiLinear.Scale(tiny, tiny.Bounds(), img, img.Bounds(), draw.Src, nil)
	out := make([]byte, 0, 60*90*3)
	for i := 0; i < len(tiny.Pix); i += 4 {
		out = append(out, tiny.Pix[i:i+3]...)
	}
	return out
}

type lab [3]float64 // OKLab

func dist(a, b lab, lw float64) float64 {
	return math.Hypot(math.Hypot((a[0]-b[0])*lw, a[1]-b[1]), a[2]-b[2])
}
func chroma(c lab) float64 { return math.Hypot(c[1], c[2]) }

func toLab(r, g, b float64) lab {
	lin := func(c float64) float64 {
		if c <= .04045 {
			return c / 12.92
		}
		return math.Pow((c+.055)/1.055, 2.4)
	}
	r, g, b = lin(r), lin(g), lin(b)
	l := math.Cbrt(.4122214708*r + .5363325363*g + .0514459929*b)
	m := math.Cbrt(.2119034982*r + .6806995451*g + .1073969566*b)
	s := math.Cbrt(.0883024619*r + .2817188376*g + .6299787005*b)
	return lab{.2104542553*l + .793617785*m - .0040720468*s,
		1.9779984951*l - 2.428592205*m + .4505937099*s,
		.0259040371*l + .7827717662*m - .808675766*s}
}

func hex(c lab) string {
	cube := func(x float64) float64 { return x * x * x }
	l := cube(c[0] + .3963377774*c[1] + .2158037573*c[2])
	m := cube(c[0] - .1055613458*c[1] - .0638541728*c[2])
	s := cube(c[0] - .0894841775*c[1] - 1.291485548*c[2])
	gam := func(x float64) int {
		x = min(1, max(0, x))
		if x <= .0031308 {
			x *= 12.92
		} else {
			x = 1.055*math.Pow(x, 1/2.4) - .055
		}
		return int(math.Round(x * 255))
	}
	return fmt.Sprintf("#%02x%02x%02x",
		gam(4.0767416621*l-3.3077115913*m+.2309699292*s),
		gam(-1.2684380046*l+2.6097574011*m-.3413193965*s),
		gam(-.0041960863*l-.7034186147*m+1.7076147010*s))
}

func paletteOf(img image.Image) []string {
	tiny := image.NewRGBA(image.Rect(0, 0, 60, 90))
	draw.ApproxBiLinear.Scale(tiny, tiny.Bounds(), img, img.Bounds(), draw.Src, nil)
	px := make([]lab, 0, 5400)
	for i := 0; i < len(tiny.Pix); i += 4 {
		px = append(px, toLab(float64(tiny.Pix[i])/255, float64(tiny.Pix[i+1])/255, float64(tiny.Pix[i+2])/255))
	}
	const k = 7
	rng := rand.New(rand.NewPCG(1, 1))
	var c [k]lab
	for i, j := range rng.Perm(len(px))[:k] {
		c[i] = px[j]
	}
	var n [k]float64
	for range 30 {
		var sum [k]lab
		n = [k]float64{}
		for _, p := range px {
			best := 0
			for i := range k {
				if dist(p, c[i], 1) < dist(p, c[best], 1) {
					best = i
				}
			}
			n[best]++
			for d := range 3 {
				sum[best][d] += p[d]
			}
		}
		for i := range k {
			if n[i] > 0 {
				for d := range 3 {
					c[i][d] = sum[i][d] / n[i]
				}
			}
		}
	}
	for i := range k {
		n[i] /= float64(len(px))
	}
	for i := range k {
		for j := range i {
			if n[i]*n[j] > 0 && dist(c[i], c[j], .6) < .085 {
				for d := range 3 {
					c[j][d] = (c[i][d]*n[i] + c[j][d]*n[j]) / (n[i] + n[j])
				}
				n[j] += n[i]
				n[i] = 0
			}
		}
	}
	order := []int{0, 1, 2, 3, 4, 5, 6}
	score := func(i int) float64 { return math.Pow(n[i], .75) * (chroma(c[i]) + .03) }
	slices.SortFunc(order, func(a, b int) int {
		if score(a) > score(b) {
			return -1
		}
		return 1
	})
	var p []lab
	var share []float64
	for _, i := range order {
		if n[i] > .012 && len(p) < 3 && !slices.ContainsFunc(p, func(o lab) bool { return dist(c[i], o, 1) <= .1 }) {
			p, share = append(p, c[i]), append(share, n[i])
		}
	}
	// The ground is what covers the cover. A small loud color that scores as
	// high as a ground twice its size must not take its place.
	for i := 1; i < len(p); i++ {
		if share[i] > 1.8*share[0] {
			p[0], p[i], share[0], share[i] = p[i], p[0], share[i], share[0]
		}
	}
	if len(p) == 0 {
		p = []lab{px[0]}
	}
	for len(p) < 3 {
		b := p[len(p)-1]
		if b[0] > .5 {
			b[0] *= .6
		} else {
			b[0] = min(.9, b[0]+.3)
		}
		p = append(p, b)
	}
	setL := func(c lab, l float64) lab {
		f := 1.0
		if l < c[0] {
			f = math.Sqrt(min(1, l/max(c[0], .01)))
		}
		return lab{l, c[1] * f, c[2] * f}
	}
	dom := p[0]
	other := p[1]
	if dist(p[2], dom, 1) > dist(p[1], dom, 1) {
		other = p[2]
	}
	light := dom[0] > .6
	main := p[0]
	for _, x := range p[1:] {
		if chroma(x) > chroma(main) {
			main = x
		}
	}
	accent := lab{min(.86, max(.72, main[0])), main[1], main[2]}
	third, fourth := other, setL(dom, .88)
	if light {
		third = dom
		if chroma(other) > .08 {
			fourth = setL(other, max(other[0], .6))
		}
	} else {
		fourth = setL(other, .88)
	}
	return []string{hex(setL(dom, .24)), hex(setL(dom, min(dom[0], .56))), hex(third), hex(fourth), hex(accent)}
}
