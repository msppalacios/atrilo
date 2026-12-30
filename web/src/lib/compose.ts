// Each book gets its own composition of light, taken from its cover: where the
// cover's accent color sits decides where the light falls.

export type Composition = { pal: string[]; lay: [number, number, number, number]; side: 1 | -1 }

// Gray and white covers have no color to give, so they get a cool to warm range.
const PALE = ['#090a12', '#272b47', '#8f7d85', '#ecd8c6']
const DIM = ['#05100f', '#1c3336', '#7d8c84', '#d9d3b8']

const rgb = (hex: string) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16))
const spread = (hex: string) => Math.max(...rgb(hex)) - Math.min(...rgb(hex))
const luma = (hex: string) => (rgb(hex)[0] * 0.21 + rgb(hex)[1] * 0.72 + rgb(hex)[2] * 0.07) / 255

export function compose(pal: string[], seed: number, at: [number, number]): Composition {
  const gray = spread(pal[2]) < 40 && spread(pal[1]) < 40
  const colors = gray ? (luma(pal[2]) > 0.6 ? PALE : DIM) : pal.slice(0, 4)
  const [x, y] = at
  const turn = seed % 2 ? 1 : -1
  let lay: Composition['lay']
  // A strong light on a near black cover needs room, or it reads as a stripe.
  if (luma(colors[2]) - luma(colors[0]) > 0.6) lay = [0.16, 0.34, 0.3 * turn, -0.2]
  else if (y < 0.4) lay = [-0.05, 0.5, (x - 0.5) * 0.5 + 0.16 * turn, 0.22 * turn]
  else if (y < 0.62) lay = [0.3, 0.2, 0.3 * turn, seed % 3 ? -0.12 : 0.18]
  else lay = [0.56, 0.24, -0.22 * turn, 0.25 * turn]
  return { pal: colors, lay, side: seed % 3 === 2 ? -1 : 1 }
}

const found = new Map<string, Promise<[number, number]>>()

/** Where the accent color sits on a cover, each way from 0 to 1. */
export function accentAt(url: string, accent: string): Promise<[number, number]> {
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
      return n ? ([sx / n, sy / n] as [number, number]) : ([0.5, 0.5] as [number, number])
    })().catch(() => [0.5, 0.5] as [number, number])
    found.set(url, have)
  }
  return have
}
