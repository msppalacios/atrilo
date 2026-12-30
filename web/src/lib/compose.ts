import { lab, shade, calm } from './light'

// Each book gets its own composition of light, taken from its cover: where the
// cover's accent color sits decides where the light falls.

export type Composition = {
  pal: string[]
  lay: [number, number, number, number]
  side: 1 | -1
  /** The approved Moby-Dick wash, for warm light under a dark cool cover. */
  wash: boolean
  plain: 0 | 1
}

// Gray and white covers have no color to give, so they get a cool to warm range.
const PALE = ['#090a12', '#272b47', '#8f7d85', '#ecd8c6']
const DIM = ['#05100f', '#1c3336', '#7d8c84', '#d9d3b8']

const rgb = (hex: string) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16))
const spread = (hex: string) => Math.max(...rgb(hex)) - Math.min(...rgb(hex))
const luma = (hex: string) => (rgb(hex)[0] * 0.21 + rgb(hex)[1] * 0.72 + rgb(hex)[2] * 0.07) / 255

/** The color that leads: a cover's one loud color counts, even when a pale one covers more of it. */
export const lead = (pal: string[]) => (pal[4] && spread(pal[2]) < 60 && spread(pal[4]) > 90 ? pal[4] : pal[2])

export function compose(pal: string[], seed: number, at: [number, number], two: string[] = [], one = false): Composition {
  let [dark, mid, main, light] = pal
  if (lead(pal) !== main) [main, light] = [lead(pal), lead(pal)]
  // A near black ground with one strong color keeps it. A gray picture does not.
  const gray = spread(mid) < 40 && (spread(main) < 40 || luma(mid) > 0.15)
  let colors = [dark, mid, main, light]
  if (gray) colors = luma(main) > 0.6 && spread(main) < 40 ? PALE : DIM
  // Two colors sharing a cover: the deeper one is the ground, the other the light.
  if (two.length === 2) {
    const [deep, bright] = [...two].sort((a, b) => lab(a)[0] - lab(b)[0])
    colors = [shade(deep, 0.2), shade(deep, 0.42), bright, bright]
  }
  const [x, y] = at
  const turn = seed % 2 ? 1 : -1
  const wash = !gray && !two.length && y > 0.63 && luma(mid) < 0.35
  let lay: Composition['lay']
  // A strong light on a near black cover needs room, or it reads as a stripe.
  if (luma(colors[2]) - luma(colors[0]) > 0.6) lay = [0.16, 0.34, 0.3 * turn, -0.2]
  else if (y < 0.4) lay = [-0.05, 0.5, (x - 0.5) * 0.5 + 0.16 * turn, 0.22 * turn]
  else if (y < 0.62) lay = [0.3, 0.2, 0.3 * turn, seed % 3 ? -0.12 : 0.18]
  else lay = [0.56, 0.24, -0.22 * turn, 0.25 * turn]
  const light4 = calm(colors).map(lab)
  const [, ground, glow] = light4
  // One hue all through, and not much between its deep and its light: a second
  // hue in the light (a red mark on yellow) already gives it something to show.
  const hueOf = (c: number[]) => (Math.atan2(c[2], c[1]) * 180) / Math.PI
  const mixed = light4.some((c) => Math.hypot(c[1], c[2]) > 0.06 && Math.abs(((hueOf(c) - hueOf(ground) + 540) % 360) - 180) > 45)
  const plain = one && !two.length && !mixed && Math.hypot(...ground.map((v, i) => v - glow[i])) < 0.3 ? 1 : 0
  return { pal: colors, lay, side: seed % 3 === 2 && !wash ? -1 : 1, wash, plain }
}

type Read = { at: [number, number]; hues: string[]; one: boolean }
const found = new Map<string, Promise<Read>>()

/**
 * What a cover's picture says: where its accent sits, each way from 0 to 1, and
 * the strong colors that share it, from the top down.
 */
export function readCover(url: string, accent: string): Promise<Read> {
  let have = found.get(url)
  if (!have) {
    have = (async () => {
      const image = new Image()
      image.src = url
      await image.decode()
      const canvas = document.createElement('canvas')
      canvas.width = 60
      canvas.height = 90
      const g = canvas.getContext('2d')!
      g.drawImage(image, 0, 0, 60, 90)
      const d = g.getImageData(0, 0, 60, 90).data
      return { at: spot(d, accent), hues: hues(d), one: oneHue(d) }
    })().catch(() => ({ at: [0.5, 0.5] as [number, number], hues: [], one: false }))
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

// Whether all the color on a cover is one hue, whites, grays and blacks aside.
function oneHue(d: Uint8ClampedArray): boolean {
  const bins = new Array(36).fill(0)
  let strong = 0
  for (let p = 0; p < d.length; p += 4) {
    const [L, a, b] = lab('#' + [d[p], d[p + 1], d[p + 2]].map((v) => v.toString(16).padStart(2, '0')).join(''))
    if (L > 0.25 && Math.hypot(a, b) > 0.06) {
      bins[Math.floor(((Math.atan2(b, a) * 180) / Math.PI + 180) / 10) % 36]++
      strong++
    }
  }
  if (strong < d.length / 4 / 50) return true
  const near = bins.map((_, i) => [-4, -3, -2, -1, 0, 1, 2, 3, 4].reduce((n, o) => n + bins[(i + o + 36) % 36], 0))
  return Math.max(...near) >= strong * 0.9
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
