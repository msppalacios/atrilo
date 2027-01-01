<script lang="ts">
  // A kept line as a card, always with the book's title and author. The words come
  // off the page they were on and land on the card; its light keeps moving. The
  // picture that is shared is drawn only when it is asked for.
  import { place } from '../lib/place'
  import { X } from '@lucide/svelte'
  import { tick, untrack } from 'svelte'
  import { fade } from 'svelte/transition'
  import { get, post } from '../lib/api'
  import { coverURL } from '../lib/app.svelte'
  import { compose, lead, readCover } from '../lib/compose'
  import { paletteOf } from '../lib/format'
  import { light, pixels } from '../lib/light'
  import { calm, DRAWER, fly, MOVE, OUT, wordsIn, type Word } from '../lib/motion'
  import { oops, say } from '../lib/toast.svelte'
  import type { Book, Kept } from '../lib/types'
  import Gradient from './Gradient.svelte'

  let { kept, book, close, from = [] }: { kept: Kept; book?: Book; close: () => void; /** Where the words are now. */ from?: HTMLElement[] } = $props()

  const sizes = { Portrait: [1080, 1350], Square: [1080, 1080], Story: [1080, 1920] } as const
  type Shape = keyof typeof sizes
  const SHAPES = Object.keys(sizes) as Shape[]
  let shape = $state<Shape>('Portrait')

  let others = $state<{ id: number; name: string }[]>([])
  let choosing = $state(false)
  $effect(() => {
    if (kept.id) get<typeof others>('/others').then((o) => (others = o)).catch(() => {})
  })

  const pal = $derived(paletteOf(book))
  const meter = document.createElement('canvas').getContext('2d')!
  let fonts = $state(false)
  Promise.all([document.fonts.load("400 40px 'Literata Variable'"), document.fonts.load("500 40px 'Inter Variable'")]).then(() => (fonts = true))

  // The words of the card, laid out in the picture's own pixels.
  function lay(s: Shape) {
    const [w, h] = sizes[s]
    const room = h - 420
    let size = 96
    let lines: string[][] = []
    for (; size >= 40; size -= 4) {
      meter.font = `400 ${size}px 'Literata Variable'`
      lines = [[]]
      for (const word of kept.text.split(/\s+/)) {
        const line = lines[lines.length - 1]
        if (line.length && meter.measureText([...line, word].join(' ')).width > w - 168) lines.push([word])
        else line.push(word)
      }
      if (lines.length * size * 1.32 <= room) break
    }
    size = Math.max(size, 40)
    const fits = Math.floor(room / (size * 1.32))
    const cut = lines.length > fits
    if (cut) (lines = lines.slice(0, fits))[fits - 1].push('…')
    meter.font = `400 ${size}px 'Literata Variable'`
    const words = lines.flatMap((line, i) => line.map((text, j) => ({ text, x: 84 + (j ? meter.measureText(line.slice(0, j).join(' ') + ' ').width : 0), y: 96 + i * size * 1.32 })))
    return { w, h, size, words, cut }
  }
  const card = $derived((void fonts, lay(shape)))

  let room = $state({ w: 0, h: 0 })
  const fit = (s: Shape) => Math.min(room.w / sizes[s][0], room.h / sizes[s][1])
  const k = $derived(fit(shape))

  let stage = $state<HTMLElement>()
  let face = $state<HTMLElement>()
  let shade = $state<HTMLElement>()
  let rest = $state<HTMLElement>()
  let ready = $state(false)
  const spans = () => [...face!.querySelectorAll<HTMLElement>('.word')]
  const small = () => face!.querySelector<HTMLElement>('.book')!

  const visible = untrack(() => from.filter((e) => e.isConnected))
  const lift = (off: boolean) => visible.forEach((e) => (e.style.opacity = off ? '0' : ''))
  $effect(() => () => lift(false))
  // In.
  $effect(() => {
    if (!fonts || !face || !k || ready) return
    untrack(() => {
      ready = true
      if (calm() || !visible.length) {
        face!.animate({ opacity: [0, 1], transform: calm() ? [] : ['translateY(40px) scale(.94)', 'none'] }, { duration: 460, easing: OUT })
        return
      }
      const words = wordsIn(visible)
      // They leave the page: nothing is left under the card, or under them on the way back.
      lift(true)
      const own = face!.getBoundingClientRect()
      const b = { l: Math.min(...words.map((w) => w.box.left)), t: Math.min(...words.map((w) => w.box.top)), r: Math.max(...words.map((w) => w.box.left + w.box.width)), b: Math.max(...words.map((w) => w.box.top + w.box.height)) }
      // The light opens out from under the line to the whole card.
      const inset = `inset(${Math.max(0, b.t - own.top)}px ${Math.max(0, own.right - b.r)}px ${Math.max(0, own.bottom - b.b)}px ${Math.max(0, b.l - own.left)}px round 12px)`
      face!.querySelector('.light')!.animate({ clipPath: [inset, 'inset(0 round 24px)'], opacity: [0, 1] }, { duration: 760, easing: MOVE, fill: 'backwards' })
      fly(spans(), words, { duration: 760 })
      small().animate({ opacity: [0, 1], transform: ['translateY(18px)', 'none'] }, { duration: 520, delay: 520, easing: OUT, fill: 'backwards' })
    })
  })

  // Another shape: the card is reshaped and its words find their new places.
  async function reshape(to: Shape) {
    if (to === shape || !face) return
    const words = wordsIn(spans())
    const was = face.getBoundingClientRect()
    const foot = small().getBoundingClientRect()
    shape = to
    await tick()
    if (calm()) return
    const now = face.getBoundingClientRect()
    face.animate({ width: [was.width + 'px', now.width + 'px'], height: [was.height + 'px', now.height + 'px'] }, { duration: 560, easing: MOVE })
    // Measured with the card back at its old size, which is where the words start from.
    fly(spans(), words, { duration: 560, still: true })
    const f = small().getBoundingClientRect()
    small().animate({ transform: [`translate(${foot.left - f.left}px,${foot.top - f.top}px)`, 'none'] }, { duration: 560, easing: MOVE })
  }

  // Out: the words go back to where they came from.
  let leaving = false
  async function shut(away = false) {
    if (leaving || !face) return close()
    leaving = true
    shade?.animate({ opacity: [1, 0] }, { duration: 420, easing: 'ease-in-out', fill: 'forwards' })
    rest?.animate({ opacity: [1, 0], transform: ['none', 'translateY(16px)'] }, { duration: 200, easing: OUT, fill: 'forwards' })
    if (away) await face.animate({ transform: ['none', 'translateY(12px) scale(.97)', `translateY(-${innerHeight}px) scale(.8)`], easing: ['ease-out', 'cubic-bezier(.5,0,.75,0)', 'linear'] }, { duration: 620, fill: 'forwards' }).finished
    else {
      const here = visible.filter((e) => e.isConnected)
      face.querySelector('.light')!.animate({ opacity: [1, 0], transform: ['none', 'scale(.97)'] }, { duration: 320, easing: OUT, fill: 'forwards' })
      small().animate({ opacity: [1, 0] }, { duration: 160, fill: 'forwards' })
      if (here.length && !calm()) await fly(spans(), wordsIn(here), { duration: 620, back: true })
      else await face.animate({ opacity: [1, 0], transform: ['none', 'translateY(24px) scale(.97)'] }, { duration: 240, easing: OUT, fill: 'forwards' }).finished
    }
    lift(false)
    close()
  }

  async function send(to: { id: number; name: string }) {
    choosing = false
    await post('/sent', { to: to.id, kind: kept.kind, id: kept.id }).then(() => (say(`Sent to ${to.name}.`), shut(true)), oops)
  }

  // The card leans toward whoever holds it: a pointer over it, or a finger on it.
  function lean(e: PointerEvent) {
    if (calm() || !face || !stage) return
    const r = face.getBoundingClientRect()
    const x = (e.clientX - r.left) / r.width - 0.5
    const y = (e.clientY - r.top) / r.height - 0.5
    stage.style.transform = `perspective(1100px) rotateX(${-y * 7}deg) rotateY(${x * 9}deg)`
  }
  const level = () => stage && (stage.style.transform = 'perspective(1100px)')

  const image = (src: string) =>
    new Promise<HTMLImageElement | null>((done) => {
      const i = new Image()
      i.onload = () => done(i)
      i.onerror = () => done(null)
      i.src = src
    })

  async function picture() {
    const { w, h, size, words } = card
    const canvas = document.createElement('canvas')
    const back = document.createElement('canvas')
    canvas.width = back.width = w
    canvas.height = back.height = h
    const c = canvas.getContext('2d')!
    c.beginPath()
    c.roundRect(0, 0, w, h, 24 / k)
    c.clip()
    c.fillStyle = pal[0]
    c.fillRect(0, 0, w, h)
    const read = book?.cover ? await readCover(coverURL(book.id), lead(pal)) : undefined
    const made = compose(pal, kept.book, read?.at ?? [0.5, 0.5], read?.hues, read?.colors)
    if (light(back, { ...made, seed: kept.book, cov: 1, shp: [1.3, 1.5, 1, 0.22], dim: 0.94, t: 2 })) c.drawImage(pixels(back), 0, 0, w, h)
    c.fillStyle = made.pale ? '#1c1710' : '#f7f4ee'
    c.textBaseline = 'top'
    c.font = `400 ${size}px 'Literata Variable'`
    for (const o of words) c.fillText(o.text, o.x, o.y)
    const cover = book?.cover ? await image(coverURL(book.id)) : null
    let x = 84
    if (cover) {
      const ch = (130 * cover.height) / cover.width
      c.drawImage(cover, x, h - 84 - ch, 130, ch)
      x += 172
    }
    c.textBaseline = 'alphabetic'
    c.font = "500 40px 'Inter Variable'"
    c.fillText(kept.title, x, h - 150, w - x - 84)
    c.font = "400 34px 'Inter Variable'"
    c.globalAlpha = 0.86
    c.fillText(by, x, h - 100, w - x - 84)
    return canvas
  }
  const by = $derived(kept.kind === 'echo' && kept.id ? `${kept.author}, answered by AI` : kept.short ? `${kept.author}, shortened by AI` : kept.author)

  async function share() {
    // Picked up, then let go.
    if (!calm()) face?.animate({ transform: ['none', 'scale(.965)', 'scale(1.012)', 'none'] }, { duration: 620, easing: 'ease-in-out' })
    try {
      const canvas = await picture()
      const blob = await new Promise<Blob | null>((done) => canvas.toBlob(done, 'image/png'))
      if (!blob) throw new Error('The picture could not be made.')
      const file = new File([blob], 'atrilo.png', { type: 'image/png' })
      if (navigator.canShare?.({ files: [file] })) return void (await navigator.share({ files: [file] }).catch(() => {}))
      const a = document.createElement('a')
      a.href = URL.createObjectURL(blob)
      a.download = file.name
      a.click()
      setTimeout(() => URL.revokeObjectURL(a.href), 1000)
    } catch (e) {
      oops(e)
    }
  }

  function open(node: HTMLDialogElement) {
    node.showModal()
    if (calm()) return
    rest?.animate({ opacity: [0, 1], transform: ['translateY(36px)', 'none'] }, { duration: 560, delay: 380, easing: DRAWER, fill: 'backwards' })
  }
</script>

<dialog use:open oncancel={(e) => (e.preventDefault(), shut())} aria-label="Share">
  <div class="shade" bind:this={shade} in:fade={{ duration: 420 }}><div><Gradient {pal} seed={kept.book} {book} /></div></div>
  <button class="rnd gl close" aria-label="Close" onclick={() => shut()} in:fade={{ duration: 260, delay: 380 }}><X size={22} /></button>
  <div class="room" bind:clientWidth={room.w} bind:clientHeight={room.h}>
    <div class="stage" bind:this={stage}>
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <div class="card" bind:this={face} style="width:{card.w * k}px;height:{card.h * k}px" onpointermove={lean} onpointerleave={level} onpointerup={level}>
        <div class="light">
          <!-- Always the tallest card's size, so that a new shape only crops it. -->
          <div class="wash" style="width:{room.w}px;height:{room.h}px"><Gradient {pal} seed={kept.book} {book} shp={[1.3, 1.5, 1, 0.22]} /></div>
        </div>
        <p aria-label={kept.text}>
          {#each card.words as w, i (i)}<span class="word lit" style="left:{w.x * k}px;top:{w.y * k}px;font-size:{card.size * k}px">{w.text}</span>{/each}
        </p>
        <div class="book" style="left:{84 * k}px;bottom:{84 * k}px;gap:{42 * k}px;right:{84 * k}px">
          {#if book?.cover}<img src={coverURL(book.id)} alt="" style="width:{130 * k}px" />{/if}
          <div><strong style="font-size:{40 * k}px">{kept.title}</strong><span style="font-size:{34 * k}px">{by}</span></div>
        </div>
      </div>
    </div>
  </div>
  <div class="rest" bind:this={rest}>
    <div class="shapes gl">
      <i style="transform:translateX({SHAPES.indexOf(shape) * 100}%)"></i>
      {#each SHAPES as s (s)}<button class:on={shape === s} aria-pressed={shape === s} onclick={() => reshape(s)}>{s}</button>{/each}
    </div>
    {#if card.cut}<p class="mut">The line is longer than the card holds.</p>{/if}
    {#if choosing}
      <div class="people">
        {#each others as p (p.id)}<button class="btn g" onclick={() => send(p)}>{p.name}</button>{/each}
        <button class="mut" onclick={() => (choosing = false)}>Back</button>
      </div>
    {:else}
      <button class="btn" onclick={share}>Share image</button>
      {#if others.length}<button class="btn g" onclick={() => (choosing = true)}>Send to someone on this {place()}</button>{/if}
    {/if}
  </div>
</dialog>

<style>
  dialog {
    position: fixed;
    inset: 0;
    width: 100%;
    height: 100%;
    max-width: none;
    max-height: none;
    border: 0;
    background: none;
    color: var(--fg);
    padding: var(--top) 24px var(--bot);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 18px;
  }
  dialog::backdrop {
    background: none;
  }
  .shade {
    position: absolute;
    inset: 0;
    background: #000;
  }
  /* The room takes on a little of the card's light. */
  .shade > div {
    position: absolute;
    inset: 0;
    opacity: 0.3;
  }
  .close {
    position: relative;
    align-self: flex-start;
  }
  .room {
    position: relative;
    flex: 1;
    min-height: 0;
    width: 100%;
    display: grid;
    place-items: center;
  }
  .stage {
    transform: perspective(1100px);
    transition: transform 0.5s var(--ease-out);
  }
  .card {
    position: relative;
    touch-action: none;
  }
  .light {
    position: absolute;
    inset: 0;
    border-radius: 24px;
    overflow: hidden;
  }
  .wash {
    position: absolute;
    left: 50%;
    top: 50%;
    transform: translate(-50%, -50%);
  }
  .word {
    position: absolute;
    white-space: pre;
    line-height: 1.32;
    transform-origin: 0 0;
    color: #f7f4ee;
    will-change: transform;
  }
  .book {
    position: absolute;
    display: flex;
    align-items: flex-end;
    color: #f7f4ee;
  }
  .book img {
    animation: none;
    border-radius: 4px;
  }
  .book strong,
  .book span {
    display: block;
    font-weight: 500;
    line-height: 1.25;
  }
  .book span {
    font-weight: 400;
    opacity: 0.86;
  }
  .light:has(:global([data-pale])) ~ :is(p, .book),
  .light:has(:global([data-pale])) ~ p .word {
    color: #1c1710;
  }
  .rest {
    position: relative;
    display: grid;
    gap: 16px;
    width: 100%;
    max-width: 380px;
    justify-items: center;
  }
  .shapes {
    position: relative;
    display: grid;
    grid-template-columns: repeat(3, 104px);
    padding: 4px;
    border-radius: 24px;
  }
  .shapes i {
    position: absolute;
    left: 4px;
    top: 4px;
    bottom: 4px;
    width: 104px;
    border-radius: 20px;
    background: var(--sel);
    transition: transform 0.42s cubic-bezier(0.3, 1.25, 0.4, 1);
  }
  .shapes button {
    position: relative;
    height: 40px;
    font-size: 15px;
    font-weight: 600;
    color: var(--mut);
    transition: color 0.25s;
  }
  .shapes button.on {
    color: var(--fg);
  }
  .btn {
    width: 100%;
    flex: none;
  }
  .people {
    width: 100%;
    max-height: 40vh;
    overflow-y: auto;
    display: grid;
    gap: 10px;
  }
</style>
