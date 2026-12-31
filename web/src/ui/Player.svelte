<script lang="ts">
  // The bar under the page. It looks the same whether or not anything plays, and
  // opens upward to hold what it offers: the voice, the speed, or the sleep timer.
  import { Moon, Pause, Play, RotateCcw, RotateCw, Speech } from '@lucide/svelte'
  import { untrack } from 'svelte'
  import { cubicOut } from 'svelte/easing'
  import { slide } from 'svelte/transition'
  import { get } from '../lib/api'
  import { alone } from '../lib/ambient.svelte'
  import { app, set } from '../lib/app.svelte'
  import { clock, WPM } from '../lib/format'
  import { play, player, setSpeed, skip, sleepFor, sleepLeft, toggle, type Spot } from '../lib/player.svelte'
  import { go } from '../lib/router.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Chapter, FullBook, Voices } from '../lib/types'
  import { chosenVoice } from '../lib/voices.svelte'
  import { sentence, words } from '../lib/words'
  import Listening from './Listening.svelte'
  import Peek from './Peek.svelte'
  import WavesIcon from './WavesIcon.svelte'

  // texts are the paragraphs of the chapter as shown: at is their place in the
  // book, line how the page numbers them.
  let { book, chapter, block, texts = [], turn }: { book: FullBook; chapter: Chapter; block: number; texts?: { at: number; line: number; text: string }[]; turn: (block: number, spot?: Spot) => void } = $props()

  let mine = $derived(player.book?.id === book.id && (player.playing || player.loading || player.block >= 0))
  let aim = $derived(player.aim?.book === book.id ? player.aim : null)
  let at = $derived(aim ? aim.block : mine && player.block >= 0 ? player.block : block)
  let inside = $derived(Math.max(0, Math.min(chapter.count - 1, at - chapter.first)))
  let recording = $derived(book.format === 'audio')
  // The bar of a recording counts seconds, and a book's its words.
  let parts = $derived.by(() => {
    let start = 0
    return texts.map((t) => {
      const list = words(t.text)
      const part = { ...t, list, start }
      start += list.length
      return part
    })
  })
  let length = $derived(recording ? chapter.count : parts.reduce((n, p) => n + p.list.length, 0))
  let place = $derived.by(() => {
    if (recording) return inside
    const line = aim ? aim.line : mine ? player.line : -1
    const p = parts.find((p) => p.line === line) ?? parts.findLast((p) => p.at <= at)
    if (!p) return 0
    return p.start + (p.line === line ? Math.max(0, aim ? aim.from : player.from) : 0)
  })
  // Where a finger holds the bar, until it is let go.
  let held = $state<number | null>(null)
  let shown = $derived(held ?? place)
  let seconds = (n: number) => (recording ? n : (n / WPM) * 60)
  let total = $derived(length ? seconds(length) : (chapter.words / WPM) * 60)
  let spot = $derived.by(() => {
    if (held === null || recording) return null
    const i = parts.findLastIndex((p) => p.start <= held!)
    const p = parts[i]
    return p ? { p, i, ...sentence(p.list, held - p.start) } : null
  })
  // What was held stays in the drop while it sinks back into the dot.
  let seen = $state<{ spot: typeof spot; time: string }>({ spot: null, time: '' })
  $effect.pre(() => {
    if (held !== null) seen = { spot, time: clock(seconds(held)) }
  })
  let long = $state(0)
  // The minutes shown count down while it plays.
  let minutes = $derived((player.block, sleepLeft()))

  // This book's own narrator, where it has one, is the one that is heard.
  let own = $state<Record<string, string>>({})
  let data = $state<Voices | null>(null)
  const load = async () => void ([own, data] = await Promise.all([get<Record<string, string>>(`/books/${book.id}/reading`), get<Voices>('/voices')]))
  untrack(() => load().catch(() => {}))
  let voice = $derived(chosenVoice({ ...app.settings, ...own }, data).name)
  let speed = $derived(app.settings.speed ?? '1')

  const SPEEDS = ['0.8', '1', '1.2', '1.5', '1.8', '2']
  function faster(v: string) {
    set({ speed: v }).catch(oops)
    setSpeed(Number(v))
  }

  let open = $state<'' | 'voice' | 'speed' | 'sleep'>('')
  const show = (what: 'voice' | 'speed' | 'sleep') => (open = open === what ? '' : what)
  const SLEEP = [[0, 'Off'], [15, '15 min'], [30, '30 min'], [45, '45 min'], [60, '1 hour'], ['chapter', 'Chapter end']] as const
  let asleep = $derived(player.until ? 'chapter' : player.sleep ? 60 : 0)
  let picked = $state<number | 'chapter'>(0)
  function sleep(choice: number | 'chapter') {
    picked = choice
    sleepFor(choice, chapter)
    open = ''
  }

  function seek(n: number) {
    if (mine && recording) play(book, n)
    else turn(n)
  }
  function drop() {
    if (held === null || gliding) return
    if (recording) seek(chapter.first + held)
    else if (spot) {
      turn(spot.p.at, { line: spot.p.line, from: spot.from, to: spot.to })
      return glide(held, spot.p.start + spot.from)
    }
    held = null
  }
  // Let go inside a sentence, the dot runs back to where that begins.
  let gliding = $state(0)
  function glide(from: number, to: number) {
    const began = performance.now()
    const step = (now: number) => {
      const t = Math.min(1, Math.max(0, now - began) / 200)
      held = t < 1 ? from + (to - from) * cubicOut(t) : null
      gliding = t < 1 ? requestAnimationFrame(step) : 0
    }
    gliding = requestAnimationFrame(step)
  }
  function hold(at: number) {
    cancelAnimationFrame(gliding)
    gliding = 0
    held = at
  }
  // The arrows go from paragraph to paragraph: a word at a time leads nowhere.
  function arrows(e: KeyboardEvent) {
    const by = ['ArrowRight', 'ArrowUp'].includes(e.key) ? 1 : ['ArrowLeft', 'ArrowDown'].includes(e.key) ? -1 : 0
    if (recording || !by) return
    e.preventDefault()
    const p = parts[parts.findLastIndex((p) => p.start <= place) + by]
    if (p) turn(p.at, { line: p.line, ...sentence(p.list, 0) })
  }
  const step = (by: 1 | -1) => (mine ? skip(by * 15) : seek(Math.max(0, Math.min(book.blocks - 1, at + by))))
  const press = () => (mine ? toggle() : play(book, at))
</script>

<svelte:window onkeydown={(e) => open && e.key === 'Escape' && (open = '')} />

{#if open}<button class="away" aria-label="Close" tabindex="-1" onclick={() => (open = '')}></button>{/if}
<div class="gl dock" class:open={!!open}>
  {#if open === 'voice'}
    <div class="drawer" role="group" aria-label="Voice" transition:slide={{ duration: 260, easing: cubicOut }}>
      <Listening {book} {own} {data} changed={load} />
    </div>
  {:else if open === 'speed'}
    <div class="drawer" role="group" aria-label="Speed" transition:slide={{ duration: 220, easing: cubicOut }}>
      <div class="sleeps">
        {#each SPEEDS as v (v)}<button class:on={speed === v} aria-pressed={speed === v} onclick={() => faster(v)}>{v}×</button>{/each}
      </div>
    </div>
  {:else if open === 'sleep'}
    <div class="drawer" role="group" aria-label="Sleep timer" transition:slide={{ duration: 220, easing: cubicOut }}>
      <div class="sleeps">
        {#each SLEEP as [choice, label] (label)}
          {@const on = choice === 0 ? !asleep : choice === 'chapter' ? asleep === 'chapter' : asleep === 60 && picked === choice}
          <button class:on aria-pressed={on} onclick={() => sleep(choice)}>{label}</button>
        {/each}
      </div>
    </div>
  {/if}
  <div class="track">
    <span>{clock(seconds(shown))}</span>
    <div class="bar" bind:clientWidth={long} style="--at:{(shown / Math.max(1, length - 1)) * 100}%">
      <Peek on={held !== null && !gliding} part={shown / Math.max(1, length - 1)} bar={long}>
        {#if seen.spot}
          <p class="lit">{seen.spot.p.list.slice(seen.spot.from, seen.spot.to).join(' ')}</p>
          <small>Paragraph {seen.spot.i + 1} of {parts.length}</small>
        {:else}
          <b>{seen.time}</b>
        {/if}
      </Peek>
      <input
        type="range"
        class:held={held !== null && !gliding}
        min="0"
        max={Math.max(0, length - 1)}
        value={shown}
        oninput={(e) => hold(Number(e.currentTarget.value))}
        onchange={drop}
        onpointerup={() => setTimeout(drop)}
        onpointercancel={() => (held = null)}
        onkeydown={arrows}
        aria-label="Place in the chapter"
        aria-valuetext="{clock(seconds(shown))} of {clock(total)}"
      />
    </div>
    <span>{clock(total)}</span>
  </div>
  <div class="keys">
    <div class="side left">
      {#if !recording}
        <button class="voice" aria-label="Voice, {voice}" title="Voice" aria-expanded={open === 'voice'} onclick={() => show('voice')}><Speech size={20} /><span>{voice}</span></button>
      {/if}
      <button class="speed" aria-label="Speed, {speed}" title="Speed" aria-expanded={open === 'speed'} onclick={() => show('speed')}>{speed}×</button>
    </div>
    <div class="mid">
      <button aria-label="Back 15 seconds" onclick={() => step(-1)}><RotateCcw size={24} /></button>
      <button class="rnd main" aria-label={player.playing && mine ? 'Pause' : player.loading && mine ? 'Cancel' : 'Listen'} onclick={press} class:loading={mine && player.loading}>
        {#if mine && (player.playing || player.loading)}<Pause size={22} fill="currentColor" />{:else}<Play size={22} fill="currentColor" />{/if}
      </button>
      <button aria-label="Forward 15 seconds" onclick={() => step(1)}><RotateCw size={24} /></button>
    </div>
    <div class="side">
      <button class="sleep" aria-label={player.until ? 'Sleep timer: end of chapter' : minutes ? `Sleep timer, ${minutes} minutes left` : 'Sleep timer'} title="Sleep timer" aria-expanded={open === 'sleep'} onclick={() => show('sleep')}>
        <Moon size={20} />{#if minutes}<small>{minutes}</small>{:else if player.until}<small>End</small>{/if}
      </button>
      {#if !recording}
        <button class="sounds" aria-label={app.settings.sound ? `Soundscape: ${app.settings.sound}` : 'Soundscapes'} title="Soundscapes" onclick={() => go('/sounds#book')}>
          <WavesIcon moving={!!alone.id || player.playing} />
        </button>
      {/if}
    </div>
  </div>
</div>

<style>
  .dock {
    position: relative;
    border-radius: 34px;
    display: flex;
    flex-direction: column;
    padding: 14px 18px 10px;
    /* Dark enough that its small print can be read over a light page. */
    background: rgba(24, 24, 26, 0.8);
    transition: background 0.26s;
  }
  /* Open, it is solid enough to read on, whatever the page behind. */
  .dock.open {
    background: rgba(24, 24, 26, 0.94);
  }
  .away {
    position: fixed;
    inset: 0;
    cursor: default;
  }
  .drawer {
    margin: 0 -6px;
    border-bottom: 1px solid var(--line);
    margin-bottom: 12px;
  }
  .sleeps {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 4px;
    padding-bottom: 12px;
  }
  .sleeps button {
    height: 42px;
    border-radius: 21px;
    font-size: 14.5px;
    color: var(--mut);
    transition: background 0.2s, color 0.2s;
  }
  .sleeps button.on,
  .sleeps button:hover {
    background: var(--sel);
    color: var(--fg);
  }
  @media (min-width: 560px) {
    .sleeps {
      grid-template-columns: repeat(6, auto);
    }
    .sleeps button {
      white-space: nowrap;
      padding: 0 12px;
    }
  }
  .track {
    display: flex;
    align-items: center;
    gap: 12px;
    font-size: 13px;
    font-variant-numeric: tabular-nums;
    color: var(--mut);
    white-space: nowrap;
  }
  .bar {
    position: relative;
    flex: 1;
    min-width: 0;
    display: flex;
  }
  .bar p {
    font-size: 17px;
    line-height: 1.35;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    overflow: hidden;
  }
  .bar small {
    display: block;
    margin-top: 6px;
    font-size: 12.5px;
    color: #6b6862;
  }
  .bar b {
    font-size: 17px;
  }
  input {
    flex: 1;
    min-width: 0;
    appearance: none;
    height: 22px;
    background: linear-gradient(90deg, var(--fg) var(--at), var(--line) var(--at)) center / 100% 3px no-repeat;
  }
  input::-webkit-slider-thumb {
    appearance: none;
    width: 12px;
    height: 12px;
    border-radius: 6px;
    background: var(--fg);
    transition: transform 0.16s var(--ease-out);
  }
  input.held::-webkit-slider-thumb {
    transform: scale(1.5);
  }
  input::-moz-range-thumb {
    width: 12px;
    height: 12px;
    border: 0;
    border-radius: 6px;
    background: var(--fg);
  }
  .keys {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
    align-items: center;
    gap: 8px;
    margin-top: 4px;
  }
  .voice,
  .speed {
    display: flex;
    gap: 8px;
    min-width: 0;
    min-height: 44px;
    padding: 0 8px;
    align-items: center;
    font-size: 15.5px;
    font-variant-numeric: tabular-nums;
  }
  .voice :global(svg) {
    flex: none;
  }
  .voice span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  /* A phone has no room for the name beside everything else. */
  @media (max-width: 559px) {
    .voice span {
      display: none;
    }
  }
  .mid {
    display: flex;
    align-items: center;
    gap: 24px;
  }
  @media (max-width: 559px) {
    .mid {
      gap: 14px;
    }
  }
  .side {
    justify-self: end;
    display: flex;
    align-items: center;
    margin-right: -8px;
  }
  .left {
    justify-self: start;
    margin: 0 0 0 -8px;
    max-width: 100%;
  }
  .sounds,
  .sleep {
    display: flex;
    align-items: center;
    gap: 3px;
    padding: 11px 8px;
  }
  .sleep small {
    font-size: 13px;
    font-variant-numeric: tabular-nums;
  }
  .main {
    width: 56px;
    height: 56px;
    border-radius: 28px;
    background: var(--btn);
    color: var(--btnfg);
  }
  .loading {
    animation: breathe 1.2s ease-in-out infinite;
  }
  @keyframes breathe {
    50% {
      opacity: 0.55;
    }
  }
</style>
