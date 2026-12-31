import { gently, lab, mix, shade, toned } from './light'

export type Color = { hex: string; share: number }

// Each book gets its own composition of light, taken from its cover: where the
// cover's accent color sits decides where the light falls.

export type Composition = {
  pal: string[]
  lay: [number, number, number, number]
  side: 1 | -1
  accent?: { hex: string; amount: number }
  lean: number
  /** A light pale enough that what is written on it must be dark. */
  pale: boolean
}

const rgb = (hex: string) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16))
const spread = (hex: string) => Math.max(...rgb(hex)) - Math.min(...rgb(hex))
const luma = (hex: string) => (rgb(hex)[0] * 0.21 + rgb(hex)[1] * 0.72 + rgb(hex)[2] * 0.07) / 255

/** The color that leads: a cover's one loud color counts, even when a pale one covers more of it. */
export const lead = (pal: string[]) => (pal[4] && spread(pal[2]) < 60 && spread(pal[4]) > 90 ? pal[4] : pal[2])

// Above this lightness a cover's color is pale.
const PALE = 0.85

export function compose(pal: string[], seed: number, at: [number, number], two: string[] = [], all: Color[] = []): Composition {
  let [dark, mid, main, light] = pal
  if (lead(pal) !== main) [main, light] = [lead(pal), lead(pal)]
  // A near black ground with one strong color keeps it. A gray picture does not.
  const gray = spread(mid) < 40 && (spread(main) < 40 || luma(mid) > 0.15)
  let colors = [dark, mid, main, light]
  let pale = false
  // A cover with little color still has its own: cream stays cream, gray stays
  // gray, from near black up to the cover's tone.
  if (gray) {
    // The tone is that of what covers most of it, leaving its blacks aside.
    const most = all.filter((c) => lab(c.hex)[0] > 0.25).sort((a, b) => b.share - a.share)[0]?.hex ?? pal[2]
    // Grays run from near black to light. A tint is a color: it is drawn in full,
    // and a pale one stays pale, so that only the fade below is dark.
    const [L, a, b] = lab(most)
    const stops = Math.hypot(a, b) < 0.01 ? [0.14, 0.38, 0.64, 0.82] : L > 0.8 ? [0.69, 0.75, 0.81, 0.85] : [0.24, 0.4, 0.55, 0.66]
    colors = stops.map((at) => toned(most, at))
    // A pale tinted cover is drawn in its own color, not dimmed: cream that is
    // taken down reads tan.
    pale = L > PALE && Math.hypot(a, b) >= 0.01
    if (pale) colors = [L - 0.05, L - 0.03, L - 0.015, L].map((at) => shade(most, at))
  }
  // Two colors sharing a cover: the deeper one is the ground, the other the light.
  if (two.length === 2) {
    const [deep, bright] = [...two].sort((a, b) => lab(a)[0] - lab(b)[0])
    colors = [shade(deep, 0.2), shade(deep, 0.42), bright, bright]
  }
  const [x, y] = at
  const turn = seed % 2 ? 1 : -1
  let lay: Composition['lay']
  // A strong light on a near black cover needs room, or it reads as a stripe.
  if (luma(colors[2]) - luma(colors[0]) > 0.6) lay = [0.16, 0.34, 0.3 * turn, -0.2]
  else if (y < 0.4) lay = [-0.05, 0.5, (x - 0.5) * 0.5 + 0.16 * turn, 0.22 * turn]
  else if (y < 0.62) lay = [0.3, 0.2, 0.3 * turn, seed % 3 ? -0.12 : 0.18]
  else lay = [0.56, 0.24, -0.22 * turn, 0.25 * turn]
  // A cover with one color of its own and an accent: the accent is the fourth
  // color of the blend. A blend that already runs between two hues keeps them.
  let accent: Composition['accent']
  const second = lab(colors[1])[0] > 0.2 && vivid(colors[1]) && !kin(colors[1], colors[2])
  if (!second && !two.length) {
    const other = (hex: string) => vivid(hex) && !kin(hex, colors[2])
    const found = all.find((c) => c.share >= 0.012 && lab(c.hex)[0] > 0.35 && other(c.hex))
    if (found) {
      // The more of the cover it takes, the more it shows.
      // Over a quiet ground the same accent speaks far louder, so it is turned down.
      const [, a, b] = lab(colors[2])
      const quiet = Math.min(1, Math.max(0.55, Math.hypot(a, b) / 0.07))
      // Over a pale color it takes no more than its part of the cover.
      accent = { hex: gently(found.hex), amount: pale ? Math.sqrt(found.share) : Math.min(0.8, 0.45 + Math.sqrt(found.share)) * quiet }
    }
  }
  // Two hues, a bright one on a dark ground: each gets room as the cover gives it.
  let lean = 0
  const [, ground, , bright] = colors
  if (colors[2] === bright && !kin(ground, bright) && lab(bright)[0] - lab(ground)[0] > 0.3) {
    const near = (x: string, y: string) => Math.hypot(...lab(x).map((v, i) => v - lab(y)[i])) < 0.15
    const covers = (hex: string) => all.filter((c) => near(c.hex, hex)).reduce((sum, c) => sum + c.share, 0)
    lean = Math.min(0.16, Math.max(0, covers(ground) - covers(bright)) * 0.2)
  }
  return { pal: colors, lay, side: seed % 3 === 2 ? -1 : 1, accent, lean, pale }
}

type Read = { at: [number, number]; hues: string[]; colors: Color[] }
const found = new Map<string, Promise<Read>>()

/**
 * What a cover's picture says: where its accent sits, each way from 0 to 1, and
 * the strong colors that share it, from the top down.
 */
export function readCover(url: string, accent: string): Promise<Read> {
  let have = found.get(url)
  if (!have) {
    have = (async () => {
      // The library reads the pixels. Asking a canvas for them can freeze Safari's
      // engine for 15 seconds and end what is playing (WebKit waits for its
      // graphics process, and gives up on it).
      const [path, version] = url.split('?')
      const res = await fetch(`${path}/tiny${version ? `?${version}` : ''}`)
      if (!res.ok) throw new Error('no cover')
      const three = new Uint8Array(await res.arrayBuffer())
      const d = new Uint8ClampedArray((three.length / 3) * 4).fill(255)
      for (let i = 0; i < three.length / 3; i++) d.set(three.subarray(i * 3, i * 3 + 3), i * 4)
      return { at: spot(d, accent), hues: hues(d), colors: colorsOf(d) }
    })().catch(() => ({ at: [0.5, 0.5] as [number, number], hues: [], colors: [] }))
    found.set(url, have)
  }
  return have
}

function spot(d: Uint8ClampedArray, accent: string): [number, number] {
  const a = rgb(accent)
  let sx = 0
  let sy = 0
  let n = 0
  for (let p = 0; p < d.length; p += 4) {
    const w = Math.max(0, 1 - Math.hypot(d[p] - a[0], d[p + 1] - a[1], d[p + 2] - a[2]) / 110)
    sx += (w * ((p / 4) % 60)) / 59
    sy += (w * Math.floor(p / 240)) / 89
    n += w
  }
  return n ? [sx / n, sy / n] : [0.5, 0.5]
}

const hexFrom = (c: number[]) => '#' + c.map((v) => Math.round(v).toString(16).padStart(2, '0')).join('')

// The colors of a cover and how much of it each one takes: the pixels grouped
// by how alike they look.
function colorsOf(d: Uint8ClampedArray): Color[] {
  const px: { c: number[]; v: number[] }[] = []
  for (let p = 0; p < d.length; p += 4) {
    const c = [d[p], d[p + 1], d[p + 2]]
    px.push({ c, v: lab(hexFrom(c)) })
  }
  const far = (a: number[], b: number[]) => Math.hypot((a[0] - b[0]) * 0.6, a[1] - b[1], a[2] - b[2])
  // Start from colors as unlike each other as the cover has, so that a small one is not missed.
  const seeds = [px[0].v]
  while (seeds.length < 8) {
    let best = px[0].v
    let most = -1
    for (const x of px) {
      const near = Math.min(...seeds.map((s) => far(s, x.v)))
      if (near > most) [best, most] = [x.v, near]
    }
    seeds.push(best)
  }
  let found: { v: number[]; c: number[]; n: number }[] = []
  for (let round = 0; round < 8; round++) {
    found = seeds.map(() => ({ v: [0, 0, 0], c: [0, 0, 0], n: 0 }))
    for (const x of px) {
      let best = 0
      for (let i = 1; i < seeds.length; i++) if (far(x.v, seeds[i]) < far(x.v, seeds[best])) best = i
      const f = found[best]
      f.n++
      for (let k = 0; k < 3; k++) (f.v[k] += x.v[k]), (f.c[k] += x.c[k])
    }
    found.forEach((f, i) => f.n && (seeds[i] = f.v.map((v) => v / f.n)))
  }
  // Near alike groups are one color.
  const out: { v: number[]; c: number[]; n: number }[] = []
  for (const f of found.filter((f) => f.n).sort((a, b) => b.n - a.n)) {
    const same = out.find((o) => far(o.v.map((v) => v / o.n), f.v.map((v) => v / f.n)) < 0.11)
    if (!same) out.push(f)
    else {
      same.n += f.n
      for (let k = 0; k < 3; k++) (same.v[k] += f.v[k]), (same.c[k] += f.c[k])
    }
  }
  return out.map((o) => ({ hex: hexFrom(o.c.map((v) => v / o.n)), share: o.n / px.length })).sort((a, b) => b.share - a.share)
}

const vivid = (hex: string) => Math.hypot(...lab(hex).slice(1)) > 0.08

// Where in the blend the brightest `part` of the picture begins and ends. How
// far up its colors a composition gets depends on its height and lean, so the
// Whether two colors are of one family. A gray is of none.
function kin(a: string, b: string): boolean {
  const [x, y] = [lab(a), lab(b)]
  if (Math.hypot(x[1], x[2]) < 0.05 || Math.hypot(y[1], y[2]) < 0.05) return false
  const turn = ((Math.atan2(x[2], x[1]) - Math.atan2(y[2], y[1])) * 180) / Math.PI
  return Math.abs(((turn + 540) % 360) - 180) < 55
}

// Two colors that share a cover about evenly, far apart on the wheel. Anything
// else is left to the palette: more colors than that make a mess.
function hues(d: Uint8ClampedArray): string[] {
  type Pixel = { h: number; y: number; c: number[] }
  const strong: Pixel[] = []
  for (let p = 0; p < d.length; p += 4) {
    const c = [d[p], d[p + 1], d[p + 2]]
    const [L, a, b] = lab('#' + c.map((v) => v.toString(16).padStart(2, '0')).join(''))
    if (L > 0.4 && Math.hypot(a, b) > 0.1) strong.push({ h: (Math.atan2(b, a) * 180) / Math.PI, y: Math.floor(p / 240), c })
  }
  const apart = (a: number, b: number) => Math.abs(((a - b + 540) % 360) - 180)
  const groups: Pixel[][] = []
  let left = strong
  while (left.length && groups.length < 2) {
    const bins = new Array(36).fill(0)
    for (const x of left) bins[Math.floor((x.h + 180) / 10) % 36]++
    const top = bins.indexOf(Math.max(...bins)) * 10 - 175
    groups.push(left.filter((x) => apart(x.h, top) <= 28))
    left = left.filter((x) => apart(x.h, top) > 28)
  }
  const share = (g: Pixel[]) => (g.length * 4) / d.length
  const [first, second] = groups
  if (!second || share(second) < 0.25 || share(second) < share(first) / 2) return []
  const height = (g: Pixel[]) => g.reduce((n, x) => n + x.y, 0) / g.length
  return groups
    .sort((a, b) => height(a) - height(b))
    .map((g) => '#' + [0, 1, 2].map((i) => Math.round(g.reduce((n, x) => n + x.c[i], 0) / g.length).toString(16).padStart(2, '0')).join(''))
}
