<script lang="ts">
  import { LOOKS, strings } from '../lib/strings'
  // The soundscape picture: each sound moves its own way; with none, the light of the book.
  let { pal, sound = '', playing = false }: { pal: string[]; sound?: string; playing?: boolean } = $props()
  let canvas: HTMLCanvasElement
  let drawn: { pal: number[][]; freq: number; swell: number; speed: number } | undefined
  let phase = 0

  const rgb = (c: string) => [1, 3, 5].map((i) => parseInt(c.slice(i, i + 2), 16))
  const hex = (c: number[]) => '#' + c.map((v) => Math.round(v).toString(16).padStart(2, '0')).join('')

  $effect(() => {
    const look = LOOKS[sound] ?? { pal, freq: 1, swell: 1, speed: 0.5 }
    const to = { ...look, pal: look.pal.slice(1, 4).map(rgb), swell: look.swell * (playing ? 1.15 : 0.9) }
    const still = matchMedia('(prefers-reduced-motion: reduce)').matches
    const near = (a: number, b: number, k: number) => a + (b - a) * k
    // One sound's lines turn into the next one's over a second or so.
    function draw(dt: number) {
      const k = still || !drawn ? 1 : 1 - Math.exp(-dt * 2)
      const from = drawn ?? to
      drawn = {
        pal: from.pal.map((c, i) => c.map((v, j) => near(v, to.pal[i][j], k))),
        freq: near(from.freq, to.freq, k),
        swell: near(from.swell, to.swell, k),
        speed: near(from.speed, to.speed, k),
      }
      phase += dt * drawn.speed * (playing ? 1.6 : 0.6)
      strings(canvas, ['', ...drawn.pal.map(hex)], phase, { swell: drawn.swell, freq: drawn.freq, reach: 0.76 })
    }
    draw(0)
    const resize = new ResizeObserver(() => draw(0))
    resize.observe(canvas)
    if (still) return () => resize.disconnect()
    let frame = 0
    let last = performance.now()
    const loop = (now: number) => {
      frame = requestAnimationFrame(loop)
      if (now - last < 50) return
      draw(Math.min(0.1, (now - last) / 1000))
      last = now
    }
    frame = requestAnimationFrame(loop)
    return () => {
      cancelAnimationFrame(frame)
      resize.disconnect()
    }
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
