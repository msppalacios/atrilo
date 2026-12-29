<script lang="ts">
  // The soundscape picture: lines like water, in the light of the book.
  let { pal, moving = true }: { pal: string[]; moving?: boolean } = $props()
  let canvas: HTMLCanvasElement

  $effect(() => {
    const x = canvas.getContext('2d')!
    const TAU = Math.PI * 2
    const rgb = (c: string) => [1, 3, 5].map((i) => parseInt(c.slice(i, i + 2), 16))
    const [a0, a1, a2] = [rgb(pal[1]), rgb(pal[2]), rgb(pal[3])]
    const rgba = (c: number[], a: number) => `rgba(${c.join(',')},${a})`
    const clamp = (v: number) => Math.max(0, Math.min(1, v))
    const still = !moving || matchMedia('(prefers-reduced-motion: reduce)').matches
    const draw = (seconds: number) => {
      const W = (canvas.width = canvas.clientWidth * 1.5)
      const H = (canvas.height = canvas.clientHeight * 1.5)
      const t = seconds / 18
      const rows = 74
      x.lineJoin = 'round'
      for (let r = 0; r < rows; r++) {
        const q = r / (rows - 1)
        const y0 = H * (0.17 + 0.62 * Math.pow(q, 1.35))
        const am = (14 + 106 * q) * (H / 2556)
        x.beginPath()
        for (let i = 0; i <= 120; i++) {
          const u = i / 120
          const wave =
            Math.sin(TAU * (u * 1.5 + q * 2.1 - t)) * 0.5 +
            Math.sin(TAU * (u * 2.7 - q * 3.4 + t)) * 0.28 +
            Math.sin(TAU * (u * 0.7 + q * 1.3 - t)) * 0.5
          const y = y0 - am * Math.pow((wave + 1.28) / 2.56, 3.2) * 2.3 + am * 0.2 * wave
          if (i) x.lineTo(u * W, y)
          else x.moveTo(0, y)
        }
        x.lineTo(W, y0 + 200)
        x.lineTo(0, y0 + 200)
        x.closePath()
        x.fillStyle = '#000'
        x.fill()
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
        x.stroke()
      }
    }
    draw(0)
    if (still) return
    let frame = 0
    let last = 0
    const loop = (now: number) => {
      frame = requestAnimationFrame(loop)
      if (now - last < 50) return
      last = now
      draw(now / 1000)
    }
    frame = requestAnimationFrame(loop)
    return () => cancelAnimationFrame(frame)
  })
</script>

<canvas bind:this={canvas} aria-hidden="true"></canvas>

<style>
  canvas {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }
</style>
