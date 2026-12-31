<script lang="ts">
  // A page of the book being read, drawn as the settings beside it say. A new color
  // spreads over it from where it was chosen.
  import { get } from '../lib/api'
  import { app, loadBooks } from '../lib/app.svelte'
  import { spacing } from '../lib/looks'
  import { calm, move } from '../lib/motion'
  import type { Block, FullBook } from '../lib/types'
  import Passage from './Passage.svelte'

  let { from }: { /** The button a color was chosen with. */ from?: HTMLElement } = $props()

  let title = $state('Moby-Dick')
  let chapter = $state('Loomings')
  let text = $state([
    'Call me Ishmael. Some years ago, never mind how long precisely, having little or no money in my purse, and nothing particular to interest me on shore, I thought I would sail about a little and see the watery part of the world.',
    'It is a way I have of driving off the spleen and regulating the circulation.',
  ])
  async function mine() {
    if (!app.books) await loadBooks()
    const b = (app.books ?? []).filter((b) => b.format !== 'audio' && b.words && b.opened).toSorted((a, b) => b.opened - a.opened)[0]
    if (!b) return
    const full = await get<FullBook>(`/books/${b.id}`)
    const c = full.chapters.findLast((c) => c.first <= b.position) ?? full.chapters[0]
    const blocks = (await get<Block[]>(`/books/${b.id}/chapters/${c.n}`)).filter((x) => x.kind === 'p' && x.text.length > 60)
    const at = Math.max(0, blocks.findIndex((x) => x.n >= b.position))
    const some = blocks.slice(at, at + 4)
    if (some.length) (title = b.title), (chapter = c.title), (text = some.map((x) => x.text))
  }
  mine().catch(() => {})

  let look = $derived(app.settings.theme ?? 'night')
  let size = $derived(Number(app.settings.size ?? 20))
  let height = $derived(spacing(app.settings.spacing).height)
  let talking = $derived(app.settings.talking ?? 'both')
  let speaks = $derived(talking === 'both' || talking === 'voice')
  let answers = $derived(talking === 'both' || talking === 'chat')

  // The voice's place on the page, a little slower than it reads.
  let word = $state(0)
  let first = $derived(text[0].split(/\s+/))
  $effect(() => {
    if (!speaks || calm()) return
    const all = first
    let wait: ReturnType<typeof setTimeout>
    const next = () => {
      word = (word + 1) % all.length
      const w = all[word]
      wait = setTimeout(next, 130 + w.length * 34 + (/[.,;:]$/.test(w) ? 260 : 0))
    }
    wait = setTimeout(next, 500)
    return () => clearTimeout(wait)
  })

  let box = $state<HTMLElement>()
  let started = false
  function spread(node: HTMLElement) {
    if (!box) return (started = true), { duration: 0 }
    const r = box.getBoundingClientRect()
    const b = from?.getBoundingClientRect()
    if (!started || calm() || !b) return (started = true), { duration: 0 }
    const x = Math.max(0, Math.min(r.width, b.left + b.width / 2 - r.left))
    const y = Math.max(0, Math.min(r.height, b.top + b.height / 2 - r.top))
    const far = Math.hypot(Math.max(x, r.width - x), Math.max(y, r.height - y))
    void node
    return { duration: 780, css: (t: number) => `clip-path:circle(${far * move(t)}px at ${x}px ${y}px)` }
  }
  const under = (_node: Element) => ({ duration: calm() ? 0 : 780, css: () => '' })
</script>

<div class="page-now" bind:this={box} aria-hidden="true">
  {#key look}
    <div class="sheet look look-{look}" in:spread|global out:under style:--h={height}>
      <p class="top"><strong>{title}</strong></p>
      <h3 class="disp">{chapter}</h3>
      <div class="lit words" style:font-size="{size}px">
        {#each text as t, i (i)}
          <p data-line={i}><Passage text={t} underlines={[]} spoken={i === 0 && speaks && !calm() ? { from: word, to: word + 1 } : null} /></p>
        {/each}
      </div>
    </div>
  {/key}
  <div class="ask" class:up={answers}><span>Ask {title}</span></div>
</div>

<style>
  .page-now {
    position: relative;
    height: 100%;
    border-radius: 26px;
    overflow: hidden;
    box-shadow: 0 0 0 1px var(--line);
    isolation: isolate;
  }
  .sheet {
    position: absolute;
    inset: 0;
    padding: 24px clamp(22px, 7%, 60px);
    overflow: hidden;
    background: var(--page);
    color: var(--ink);
    isolation: isolate;
  }
  .sheet:after {
    content: '';
    position: absolute;
    inset: auto 0 0;
    height: 130px;
    background: linear-gradient(transparent, var(--page) 62%);
  }
  .top {
    font-size: 14px;
    opacity: 0.6;
  }
  .top strong {
    font-weight: 500;
  }
  h3 {
    font-size: 30px;
    margin: 26px 0 14px;
  }
  .words {
    position: relative;
    line-height: var(--h);
    transition: line-height 0.45s var(--ease-out);
  }
  .words p {
    margin-bottom: 0.8em;
  }
  .look-night { --page: #000; --ink: #f1efeb; }
  .look-paper { --page: #f7f5f1; --ink: #181715; }
  .look-sand { --page: #ece0c6; --ink: #33291c; }
  .look-dusk { --page: #25262b; --ink: #c9c9cf; }
  .look-clear { --page: #fff; --ink: #000; }
  .look-strong { --page: #fff; --ink: #000; font-weight: 600; }
  .ask {
    position: absolute;
    left: 20px;
    right: 20px;
    bottom: 20px;
    height: 54px;
    display: flex;
    align-items: center;
    padding: 0 22px;
    border-radius: 27px;
    background: rgba(30, 30, 32, 0.94);
    color: #bdbab4;
    transform: translateY(90px);
    transition: transform 0.5s var(--ease-drawer);
  }
  .ask.up {
    transform: none;
  }
  @media (max-width: 1179px) {
    .sheet {
      padding: 18px 22px;
    }
    .top {
      display: none;
    }
    h3 {
      font-size: 22px;
      margin: 0 0 8px;
    }
    .ask {
      bottom: 12px;
      left: 12px;
      right: 12px;
      height: 44px;
    }
  }
</style>
