// The soundscape picture's drawing: lines like water. The website draws it too.

/** How each soundscape moves: its light, how close its waves are, their height and pace. */
export const LOOKS: Record<string, { pal: string[]; freq: number; swell: number; speed: number }> = {
  shore: { pal: ['', '#146096', '#3caac8', '#ebfff8'], freq: 1, swell: 1, speed: 1 },
  rain: { pal: ['', '#2c3e78', '#708cd6', '#e8eeff'], freq: 2.3, swell: 0.5, speed: 1.5 },
  drift: { pal: ['', '#6e265c', '#e26876', '#ffe8d6'], freq: 0.62, swell: 1.35, speed: 0.6 },
  hush: { pal: ['', '#2e423e', '#769e8e', '#ecf6e8'], freq: 0.42, swell: 0.72, speed: 0.35 },
  lamp: { pal: ['', '#7a3a0c', '#e89838', '#fff4d6'], freq: 1.45, swell: 0.85, speed: 0.7 },
}

export function strings(canvas: HTMLCanvasElement, pal: string[], seconds: number, { rows = 74, swell = 1, freq = 1, ground = '#000', deep = false, reach = 0.62 } = {}) {
  const x = canvas.getContext('2d')!
  const TAU = Math.PI * 2
  const rgb = (c: string) => [1, 3, 5].map((i) => parseInt(c.slice(i, i + 2), 16))
  const [a0, a1, a2] = [rgb(pal[1]), rgb(pal[2]), rgb(pal[3])]
  const rgba = (c: number[], a: number) => `rgba(${c.join(',')},${a})`
  const clamp = (v: number) => Math.max(0, Math.min(1, v))
  const W = (canvas.width = canvas.clientWidth * 1.5)
  const H = (canvas.height = canvas.clientHeight * 1.5)
  const t = seconds / 18
  x.lineJoin = 'round'
  for (let r = 0; r < rows; r++) {
    const q = r / (rows - 1)
    const y0 = H * (0.17 + reach * Math.pow(q, 1.35))
    const am = (14 + 106 * q) * (H / 2556) * swell
    const line = new Path2D()
    for (let i = 0; i <= 120; i++) {
      const u = i / 120
      const w = u * freq
      const wave =
        Math.sin(TAU * (w * 1.5 + q * 2.1 - t)) * 0.5 +
        Math.sin(TAU * (w * 2.7 - q * 3.4 + t)) * 0.28 +
        Math.sin(TAU * (w * 0.7 + q * 1.3 - t)) * 0.5
      const y = y0 - am * Math.pow((wave + 1.28) / 2.56, 3.2) * 2.3 + am * 0.2 * wave
      if (i) line.lineTo(u * W, y)
      else line.moveTo(0, y)
    }
    const floor = deep ? H + 4 : y0 + 200
    // The ground under a line hides the ones behind it; only the line itself is drawn.
    const under = new Path2D(line)
    under.lineTo(W, floor)
    under.lineTo(0, floor)
    under.closePath()
    x.fillStyle = ground
    x.fill(under)
    const g = x.createLinearGradient(0, 0, W, 0)
    const a = 0.55 + 0.45 * q
    const m = 0.5 + 0.32 * Math.sin(TAU * (q * 0.8 - t))
    g.addColorStop(0, rgba(a0, a * 0.8))
    g.addColorStop(clamp(m - 0.24), rgba(a1, a))
    g.addColorStop(clamp(m), rgba(a2, a))
    g.addColorStop(clamp(m + 0.24), rgba(a1, a))
    g.addColorStop(1, rgba(a0, a * 0.8))
    x.strokeStyle = g
    x.lineWidth = 0.9 + q
    x.stroke(line)
  }
}
