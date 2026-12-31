// The light of a person: the colors of their photo, or of their letter.
import { at } from './base'
import { lab, shade, toned } from './light'

const COLORS = ['#ff8a63', '#7fc4b4', '#d4ee69', '#a9d5f4', '#feb2c4', '#ffcf6b']
export const colorOf = (name: string) => COLORS[[...name].reduce((a, c) => a + c.codePointAt(0)!, 0) % COLORS.length]
export const photoOf = (p: { id: number; photo?: number }) => at(`/api/people/${p.id}/photo?v=${p.photo}`)

const from = (main: string, second = main) => [shade(main, 0.2), shade(second, 0.42), main, toned(main, 0.8), main]

const known = new Map<string, Promise<string[]>>()
/** Five colors, as a cover's are given. */
export function lightOf(p: { id: number; name: string; photo?: number }): Promise<string[]> {
  if (!p.photo) return Promise.resolve(from(colorOf(p.name)))
  const src = photoOf(p)
  if (!known.has(src)) known.set(src, read(src).catch(() => from(colorOf(p.name))))
  return known.get(src)!
}

async function read(src: string) {
  const i = new Image()
  i.src = src
  await i.decode()
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 28
  const c = canvas.getContext('2d', { willReadFrequently: true })!
  c.drawImage(i, 0, 0, 28, 28)
  const { data } = c.getImageData(0, 0, 28, 28)
  // Twelve families of color, each counted by how much there is of it and how strong it is.
  const all = Array.from({ length: 12 }, () => ({ weight: 0, r: 0, g: 0, b: 0 }))
  let strong = 0
  for (let k = 0; k < data.length; k += 4) {
    const [r, g, b] = [data[k], data[k + 1], data[k + 2]]
    const [L, x, y] = lab(hex(r, g, b))
    const chroma = Math.hypot(x, y)
    strong += chroma
    // Neither the dark nor the glare says much about the picture's color.
    const w = chroma ** 1.5 * Math.max(0.05, 1 - Math.abs(L - 0.6) * 1.8)
    const f = all[Math.floor((((Math.atan2(y, x) / Math.PI + 1) / 2) * 12) % 12)]
    f.weight += w
    f.r += r * w
    f.g += g * w
    f.b += b * w
  }
  // A photo in black and white gives a quiet, warm gray.
  if (strong / (data.length / 4) < 0.02) return from('#b9b1a6')
  const order = all.map((f, n) => ({ n, weight: f.weight, color: f.weight ? hex(f.r / f.weight, f.g / f.weight, f.b / f.weight) : '#000' })).sort((a, b) => b.weight - a.weight)
  const far = (a: number, b: number) => Math.min(Math.abs(a - b), 12 - Math.abs(a - b))
  const second = order.find((f) => far(f.n, order[0].n) > 1 && f.weight > order[0].weight * 0.2)
  return from(order[0].color, second?.color)
}
const hex = (...c: number[]) => '#' + c.map((v) => Math.round(v).toString(16).padStart(2, '0')).join('')
