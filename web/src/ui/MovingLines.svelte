<script lang="ts">
  // Words as light: text smeared along the line, for the welcome and the voices.
  import { light } from '../lib/light'

  let { lines, pal, size = 66, amp = 0.55, weight = 400, family = 'Literata Variable', height = 300, centered = false }: {
    lines: string[]; pal: string[]; size?: number; amp?: number; weight?: number; family?: string; height?: number; centered?: boolean
  } = $props()

  let out: HTMLCanvasElement
  let sharp: HTMLCanvasElement
  let width = $state(0)

  $effect(() => {
    const w = width
    if (!w) return
    const h = height
    const mask = document.createElement('canvas')
    for (const c of [out, sharp, mask]) {
      c.width = w * 2
      c.height = h * 2
    }
    const m = mask.getContext('2d')!
    const s = sharp.getContext('2d')!
    const still = matchMedia('(prefers-reduced-motion: reduce)').matches
    const step = size * 1.14
    let born = performance.now()
    let shown = lines.join('\n')
    const draw = (now: number) => {
      const age = still ? 9 : (now - born) / 1000
      for (const c of [m, s]) c.setTransform(2, 0, 0, 2, 0, 0)
      m.fillStyle = '#000'
      m.fillRect(0, 0, w, h)
      s.clearRect(0, 0, w, h)
      lines.forEach((text, i) => {
        const a = 1 - Math.pow(1 - Math.max(0, Math.min(1, (age - i * 0.5) / 0.9)), 4)
        const old = (lines.length - 1 - i) * 0.34
        const y = h - size * 0.3 - (lines.length - 1 - i) * step + (1 - a) * 26
        for (const [c, alpha, color] of [[m, a, '#fff'], [s, a * Math.max(0, 1 - old * 2), '#f4f1ec']] as const) {
          c.font = `${weight} ${size}px '${family}'`
          const fit = Math.min(1, (w - 40) / c.measureText(text).width)
          c.font = `${weight} ${size * fit}px '${family}'`
          c.globalAlpha = alpha
          c.fillStyle = color
          c.fillText(text, centered ? (w - c.measureText(text).width) / 2 : 24, y)
          c.globalAlpha = 1
        }
      })
      light(out, { mode: 1, mask, pal, seed: 1, t: 2 + (now / 1000) * 0.8, amp: still ? 0.4 : amp + 0.12 * Math.sin(now / 700), ech: [0.72, 1.9], dim: 1.15 })
    }
    let frame = 0
    let last = 0
    const loop = (now: number) => {
      frame = requestAnimationFrame(loop)
      if (now - last < 40) return
      last = now
      if (lines.join('\n') !== shown) {
        shown = lines.join('\n')
        born = now
      }
      draw(now)
    }
    document.fonts.load(`${weight} ${size}px '${family}'`).then(() => {
      born = performance.now()
      draw(born)
      if (!still) frame = requestAnimationFrame(loop)
    })
    return () => cancelAnimationFrame(frame)
  })
</script>

<div bind:clientWidth={width} style="height:{height}px" role="img" aria-label={lines.join(' ')}>
  <canvas bind:this={out}></canvas>
  <canvas bind:this={sharp} class="sharp"></canvas>
</div>

<style>
  div {
    position: relative;
    width: 100%;
    /* The light runs out softly, never at an edge. */
    mask-image: linear-gradient(90deg, transparent, #000 24px, #000 62%, transparent), linear-gradient(transparent, #000 18%, #000 92%, transparent);
    mask-composite: intersect;
  }
  canvas {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }
  .sharp {
    mix-blend-mode: screen;
  }
</style>
