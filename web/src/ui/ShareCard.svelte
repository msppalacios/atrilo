<script lang="ts">
  // A kept line as a picture, always with the book's title and author.
  import { get, post } from '../lib/api'
  import { coverURL } from '../lib/app.svelte'
  import { X } from '@lucide/svelte'
  import { paletteOf } from '../lib/format'
  import { compose, lead, readCover } from '../lib/compose'
  import { light, pixels } from '../lib/light'
  import { oops, say } from '../lib/toast.svelte'
  import type { Book, Kept } from '../lib/types'

  let { kept, book, close }: { kept: Kept; book?: Book; close: () => void } = $props()

  const sizes = { Portrait: [1080, 1350], Square: [1080, 1080], Story: [1080, 1920] } as const
  let shape = $state<keyof typeof sizes>('Portrait')
  let canvas: HTMLCanvasElement
  let cut = $state(false)

  // Other people here, for a line that is kept and so can be sent.
  let others = $state<{ id: number; name: string }[]>([])
  let choosing = $state(false)
  $effect(() => {
    if (kept.id) get<typeof others>('/others').then((o) => (others = o)).catch(() => {})
  })
  async function send(to: { id: number; name: string }) {
    choosing = false
    await post('/sent', { to: to.id, kind: kept.kind, id: kept.id }).then(() => say(`Sent to ${to.name}.`), oops)
  }
  // One drawing surface for every shape: browsers allow only a few.
  const back = document.createElement('canvas')

  function wrap(c: CanvasRenderingContext2D, text: string, width: number) {
    const lines: string[] = []
    let line = ''
    for (const word of text.split(/\s+/)) {
      const next = line ? line + ' ' + word : word
      if (c.measureText(next).width > width && line) {
        lines.push(line)
        line = word
      } else line = next
    }
    return [...lines, line]
  }

  const image = (src: string) =>
    new Promise<HTMLImageElement | null>((done) => {
      const i = new Image()
      i.onload = () => done(i)
      i.onerror = () => done(null)
      i.src = src
    })

  $effect(() => {
    const [w, h] = sizes[shape]
    const text = kept.text
    const run = async () => {
      await Promise.all([document.fonts.load("400 40px 'Literata Variable'"), document.fonts.load("500 40px 'Inter Variable'")])
      const cover = book?.cover ? await image(coverURL(book.id)) : null
      canvas.width = w
      canvas.height = h
      const c = canvas.getContext('2d', { willReadFrequently: true })!
      // Round in the picture itself, so every shape is, here and once shared.
      c.beginPath()
      c.roundRect(0, 0, w, h, 64)
      c.clip()
      back.width = w
      back.height = h
      const pal = paletteOf(book)
      c.fillStyle = pal[0]
      c.fillRect(0, 0, w, h)
      // The same light the book has everywhere else.
      const read = book?.cover ? await readCover(coverURL(book.id), lead(pal)) : undefined
      const made = compose(pal, kept.book, read?.at ?? [0.5, 0.5], read?.hues, read?.colors)
      if (light(back, { ...made, seed: kept.book, cov: 1, shp: [1.3, 1.5, 1, 0.22], dim: 0.94, t: 2 })) c.drawImage(pixels(back), 0, 0)
      const room = h - 420
      let size = 92
      let lines: string[] = []
      for (; size >= 40; size -= 4) {
        c.font = `400 ${size}px 'Literata Variable'`
        lines = wrap(c, text, w - 168)
        if (lines.length * size * 1.32 <= room) break
      }
      size = Math.max(size, 40)
      const fits = Math.floor(room / (size * 1.32))
      cut = lines.length > fits
      if (cut) {
        lines = lines.slice(0, fits)
        lines[fits - 1] += '…'
      }
      c.fillStyle = made.pale ? '#1c1710' : '#f7f4ee'
      c.textBaseline = 'top'
      lines.forEach((l, i) => c.fillText(l, 84, 96 + i * size * 1.32))
      let x = 84
      if (cover) {
        const ch = (130 * cover.height) / cover.width
        c.drawImage(cover, x, h - 84 - ch, 130, ch)
        x += 172
      }
      c.textBaseline = 'alphabetic'
      c.font = "500 40px 'Inter Variable'"
      c.fillText(wrap(c, kept.title, w - x - 84)[0], x, h - 150, w - x - 84)
      c.font = "400 34px 'Inter Variable'"
      c.globalAlpha = 0.86
      c.fillText(kept.kind === 'echo' && kept.id ? `${kept.author}, answered by AI` : kept.short ? `${kept.author}, shortened by AI` : kept.author, x, h - 100, w - x - 84)
      c.globalAlpha = 1
    }
    run().catch(oops)
  })

  async function share() {
    const blob = await new Promise<Blob | null>((done) => canvas.toBlob(done, 'image/png'))
    if (!blob) return oops(new Error('The picture could not be made.'))
    const file = new File([blob], 'atrilo.png', { type: 'image/png' })
    if (navigator.canShare?.({ files: [file] })) {
      await navigator.share({ files: [file] }).catch(() => {})
      return
    }
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = file.name
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 1000)
  }

  function open(node: HTMLDialogElement) {
    node.showModal()
  }
</script>

<dialog use:open oncancel={(e) => (e.preventDefault(), close())} aria-label="Share">
  <button class="rnd gl close" aria-label="Close" onclick={close}><X size={22} /></button>
  <canvas bind:this={canvas}></canvas>
  <div class="shapes">
    {#each Object.keys(sizes) as s (s)}<button class:on={shape === s} onclick={() => (shape = s as keyof typeof sizes)}>{s}</button>{/each}
  </div>
  {#if cut}<p class="mut">The line is longer than the card holds.</p>{/if}
  {#if choosing}
    <div class="people">
      {#each others as p (p.id)}<button class="btn g" onclick={() => send(p)}>{p.name}</button>{/each}
      <button class="mut" onclick={() => (choosing = false)}>Back</button>
    </div>
  {:else}
    <button class="btn" onclick={share}>Share image</button>
    {#if others.length}<button class="btn g" onclick={() => (choosing = true)}>Send to someone on this server</button>{/if}
  {/if}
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
    background: #000;
    color: var(--fg);
    padding: var(--top) 24px var(--bot);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 16px;
  }
  .close {
    align-self: flex-start;
  }
  canvas {
    flex: 1;
    min-height: 0;
    max-width: 100%;
    object-fit: contain;
  }
  .shapes {
    display: flex;
    gap: 24px;
  }
  .shapes button {
    color: var(--mut);
  }
  .shapes button.on {
    color: var(--fg);
  }
  .btn {
    width: 100%;
    max-width: 380px;
    flex: none;
  }
  .people {
    width: 100%;
    max-width: 380px;
    max-height: 40vh;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 10px;
    flex: none;
  }
  .people button {
    flex: none;
  }
</style>
