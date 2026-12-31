<script lang="ts">
  import { coverURL } from '../lib/app.svelte'
  // A cover's colors as light. It drifts on a 16 s loop; `setup` also warms toward rose.
  import { compose, lead, readCover } from '../lib/compose'
  import { measure, words } from '../lib/legible'
  import { light, mix, seen, type Light } from '../lib/light'
  import type { Book } from '../lib/types'

  let { pal, seed = 1, book, setup = false, shp, dim, fall, onpale, tall, legible = false }: { pal: string[]; seed?: number; book?: Pick<Book, 'id' | 'cover'>; setup?: boolean; shp?: Light['shp']; dim?: number
    /** Where the light starts to fall away and where it is gone, in pixels from the top. */
    fall?: [number, number]
    onpale?: (pale: boolean) => void
    /** Keeps this height, in pixels, whatever its parent's is. */
    tall?: number
    /** Keeps whatever the parent writes over the light readable. */
    legible?: boolean } = $props()

  // What the cover's picture says, once it has been read.
  let read = $state<{ at: [number, number]; hues: string[]; colors: { hex: string; share: number }[] }>({ at: [0.5, 0.5], hues: [], colors: [] })
  $effect(() => {
    if (book?.cover) readCover(coverURL(book.id), lead(pal)).then((r) => (read = r))
  })

  const MOBY = ['#032234', '#163c53', '#fe8a60', '#ffbe9e']
  const ROSE = ['#1b1036', '#46245f', '#d9628f', '#ffb3b0']

  let canvas: HTMLCanvasElement
  let box: HTMLDivElement
  let size = $state({ w: 0, h: 0 })
  let failed = $state(false)
  let pale = $state(false)
  // Counts changes to what is written, so that it is measured again.
  let written = $state(0)
  $effect(() => {
    const host = box.parentElement
    if (!legible || !host) return
    const again = () => written++
    const watch = new MutationObserver((changes) => changes.some((c) => !box.contains(c.target)) && again())
    watch.observe(host, { childList: true, subtree: true, characterData: true })
    document.fonts.ready.then(again)
    return () => watch.disconnect()
  })

  // The screen is told, so that what it writes over a pale light turns dark.
  $effect(() => {
    const host = box.parentElement
    host?.toggleAttribute('data-pale', pale)
    onpale?.(pale)
    return () => host?.removeAttribute('data-pale')
  })

  $effect(() => {
    const watch = new ResizeObserver(() => (size = { w: box.clientWidth, h: box.clientHeight }))
    watch.observe(box)
    return () => watch.disconnect()
  })

  $effect(() => {
    const { w, h } = size
    if (!w || !h) return
    // The setup light is a wide picture, cropped on tall screens, never squeezed.
    const wide = setup ? Math.max(w, h * 1.6) : w
    // As sharp as the screen, or its fine grain shows as blocks. A very large
    // one is drawn a little under that, to be kind to the machine.
    const r = Math.max(1, Math.min(devicePixelRatio, 2, Math.sqrt(3e6 / (wide * h))))
    const made = compose(pal, seed, read.at, read.hues, read.colors)
    if (!legible) pale = made.pale && !setup
    void written
    canvas.width = Math.round(wide * r)
    canvas.height = Math.round(h * r)
    canvas.style.width = wide + 'px'
    canvas.style.left = setup ? Math.min(0, (w - wide) * 0.58) + 'px' : '0px'
    const still = matchMedia('(prefers-reduced-motion: reduce)').matches
    const falls: Light['shp'] | undefined = fall && [fall[0] / h + 0.06, fall[1] / h, 1, 0.4]
    // How far the light is held back for the words: toward black, or toward white when negative.
    let shade = 0
    const draw = (seconds: number) => {
      const turn = (2 * Math.PI * seconds) / 16
      if (!setup)
        return light(canvas, { ...made, seed, cov: 1, shade, shp: falls ?? ((!made.pale && shp) || [1.4, 1.6, 1, 0.4]), dim: dim ?? 0.94, t: 2 + 4.5 * Math.sin(turn), mv: [1.3 * Math.cos(turn), 1.3 * Math.sin(turn)] })
      const m = 0.85 * (0.5 - 0.5 * Math.cos(turn))
      return light(canvas, {
        pal: MOBY.map((c, i) => mix(c, ROSE[i], m)),
        seed: 1,
        t: 2 + 4.5 * Math.sin(turn),
        live: still ? 0 : 1,
        mv: [1.3 * Math.cos(turn), 1.3 * Math.sin(turn)],
        shp: shp ?? [-0.05, 0.9, 1, 0.26],
        dim: dim ?? 0.66,
      })
    }
    failed = !draw(0)
    if (legible && !failed) {
      const host = box.parentElement!
      const rects = words(host, box)
      const from = box.getBoundingClientRect()
      const ink = measure()
      const scale = canvas.width / wide
      // Four moments around the drift.
      for (const at of still ? [0] : [12, 8, 4, 0]) {
        draw(at)
        for (const r of rects) ink.add(seen(canvas, (r.left - from.left) * scale, (r.top - from.top) * scale, r.width * scale, r.height * scale))
      }
      const out = ink.result()
      shade = out.dark ? -out.veil : out.veil
      pale = out.dark
      draw(0)
    }
    if (still || failed) return
    let frame = 0
    let last = 0
    const start = performance.now()
    const loop = (now: number) => {
      frame = requestAnimationFrame(loop)
      if (now - last < 40) return
      last = now
      draw((now - start) / 1000)
    }
    frame = requestAnimationFrame(loop)
    return () => cancelAnimationFrame(frame)
  })
</script>

<div bind:this={box} aria-hidden="true" style="{tall ? `bottom:auto;height:${tall}px;` : ''}{failed ? `background:linear-gradient(160deg,${pal[2]},${pal[0]} 60%,#000)` : ''}">
  <canvas bind:this={canvas}></canvas>
</div>

<style>
  div {
    position: absolute;
    inset: 0;
    overflow: hidden;
    pointer-events: none;
  }
  canvas {
    position: absolute;
    top: 0;
    height: 100%;
  }
</style>
