<script lang="ts">
  import { strings } from '../lib/strings'
  // The soundscape picture: lines like water, in the light of the book.
  let { pal, moving = true }: { pal: string[]; moving?: boolean } = $props()
  let canvas: HTMLCanvasElement

  $effect(() => {
    const still = !moving || matchMedia('(prefers-reduced-motion: reduce)').matches
    const draw = (seconds: number) => strings(canvas, pal, seconds)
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
