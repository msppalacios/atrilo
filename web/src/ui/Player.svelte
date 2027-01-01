<script lang="ts">
  // What plays the book, straight on the page: its place, the keys, and under them
  // who reads and what is heard behind. It opens upward to hold what it offers: the voice, the speed, or the sleep timer.
  import { ALargeSmall, Moon, Pause, Play, RotateCcw, RotateCw, Speech } from '@lucide/svelte'
  import { untrack } from 'svelte'
  import { cubicOut } from 'svelte/easing'
  import { slide } from 'svelte/transition'
  import { get } from '../lib/api'
  import { alone } from '../lib/ambient.svelte'
  import { app, set } from '../lib/app.svelte'
  import { clock, WPM } from '../lib/format'
  import { play, player, setSpeed, noisy, skip, sleepFor, sleepLeft, sounding, toggle, toggleSound, type Spot } from '../lib/player.svelte'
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
  let { book, chapter, block, texts = [], taken = 0, look, turn }: { book: FullBook; chapter: Chapter; block: number; texts?: { at: number; line: number; text: string }[]; /** Width of the window that something else takes. */ taken?: number; /** Opens how the page looks, where its button stands in this row. */ look?: () => void; turn: (block: number, spot?: Spot) => void } = $props()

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
  // The soundscape by its name, on its own or under the voice.
  let heard = $derived((alone.id || app.settings.sound || '').replace(/^./, (c) => c.toUpperCase()))
  let speed = $derived(app.settings.speed ?? '1')
  let across = $state(innerWidth)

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

<svelte:window bind:innerWidth={across} onkeydown={(e) => open && e.key === 'Escape' && (open = '')} />

{#if open}<button class="away" aria-label="Close" tabindex="-1" onclick={() => (open = '')}></button>{/if}
<div class="dock" class:roomy={across - taken >= 740}>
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
  <div class="times">
    <span>{clock(seconds(shown))}</span>
    <span class="where">{chapter.title || (recording ? '' : book.title)}</span>
    <span>{clock(total)}</span>
  </div>
  <div class="lower">
    <div class="keys">
      <button class="sleep" aria-label={player.until ? 'Sleep timer: end of chapter' : minutes ? `Sleep timer, ${minutes} minutes left` : 'Sleep timer'} title="Sleep timer" aria-expanded={open === 'sleep'} onclick={() => show('sleep')}>
        <Moon size={22} />{#if minutes}<small>{minutes}</small>{:else if player.until}<small>End</small>{/if}
      </button>
      <button class="hop" aria-label="Back 15 seconds" onclick={() => step(-1)}><RotateCcw size={32} strokeWidth={1.6} /><i>15</i></button>
      <button class="main" aria-label={player.playing && mine ? 'Pause' : player.loading && mine ? 'Cancel' : 'Listen'} onclick={press} class:loading={mine && player.loading}>
        {#if mine && (player.playing || player.loading)}<Pause size={40} fill="currentColor" strokeWidth={1} />{:else}<Play size={40} fill="currentColor" />{/if}
      </button>
      <button class="hop" aria-label="Forward 15 seconds" onclick={() => step(1)}><RotateCw size={32} strokeWidth={1.6} /><i>15</i></button>
      <button class="speed" aria-label="Speed, {speed}" title="Speed" aria-expanded={open === 'speed'} onclick={() => show('speed')}>{speed}×</button>
    </div>
    {#if !recording}
      <div class="with">
        <button class="voice tap" aria-label="Voice, {voice}" title="Voice" aria-expanded={open === 'voice'} onclick={() => show('voice')}><Speech size={18} /><span>{voice}</span></button>
        <div class="sounds" class:one={!heard}>
          <button class="tap" aria-label={heard ? `Soundscape: ${heard}` : 'Soundscapes'} title="Soundscapes" onclick={() => go('/sounds#book')}>
            <WavesIcon size={20} moving={noisy()} /><span>{heard || 'Soundscape'}</span>
          </button>
          {#if heard}
            <button class="hold tap" aria-label={sounding() ? 'Pause the soundscape' : 'Play the soundscape'} onclick={toggleSound}>
              {#if sounding()}<Pause size={14} fill="currentColor" strokeWidth={1} />{:else}<Play size={14} fill="currentColor" />{/if}
            </button>
          {/if}
        </div>
        {#if look}<button class="aa tap" aria-label="How the page looks" onclick={look}><ALargeSmall size={20} /></button>{/if}
      </div>
    {/if}
  </div>
</div>

<style>
  .dock {
    position: relative;
    display: flex;
    flex-direction: column;
  }
  .away {
    position: fixed;
    inset: 0;
    cursor: default;
  }
  .drawer {
    border-bottom: 1px solid var(--line);
    margin-bottom: 14px;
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
    font-size: var(--t-small);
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
  .bar {
    position: relative;
    display: flex;
  }
  .bar p {
    font-size: var(--t-text);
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
    font-size: var(--t-note);
    opacity: 0.62;
  }
  .bar b {
    font-size: var(--t-text);
  }
  input {
    flex: 1;
    min-width: 0;
    appearance: none;
    height: 22px;
    background: linear-gradient(90deg, var(--fg) var(--at), var(--line) var(--at)) center / 100% 4px no-repeat;
    border-radius: 2px;
  }
  @media (pointer: coarse) {
    input {
      height: 44px;
      margin: -11px 0;
    }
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
  .times {
    display: grid;
    grid-template-columns: 1fr minmax(0, auto) 1fr;
    gap: 14px;
    font-size: var(--t-note);
    font-variant-numeric: tabular-nums;
    color: var(--mut);
    white-space: nowrap;
  }
  .times > :last-child {
    text-align: right;
  }
  .where {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .keys {
    display: flex;
    align-items: center;
    justify-content: space-between;
    max-width: 380px;
    margin: 4px auto 0;
  }
  .keys button {
    display: grid;
    place-items: center;
    width: 52px;
    height: 56px;
    transition: transform 0.2s var(--ease-out);
  }
  .keys button:active {
    transform: scale(0.9);
  }
  .sleep,
  .speed {
    font-size: var(--t-text);
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  .keys .sleep {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 3px;
  }
  .sleep small {
    font-size: var(--t-note);
  }
  .hop {
    position: relative;
  }
  .hop i {
    position: absolute;
    inset: 1px 0 0;
    display: grid;
    place-items: center;
    font-size: 10px;
    font-style: normal;
    font-weight: 700;
    letter-spacing: 0;
  }
  .with {
    display: flex;
    justify-content: center;
    gap: 8px;
    margin-top: 6px;
  }
  .with button,
  .sounds {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 40px;
    padding: 0 16px 0 13px;
    border-radius: 20px;
    font-size: var(--t-small);
    font-weight: 500;
    min-width: 0;
    background: var(--gl);
    transition: background 0.2s, transform 0.2s var(--ease-out);
  }
  .sounds {
    padding: 0 5px 0 0;
    gap: 2px;
  }
  .sounds.one {
    padding: 0;
  }
  .with .sounds button {
    background: none;
    padding: 0 8px 0 13px;
  }
  .with .sounds.one button {
    padding-right: 16px;
  }
  .with .sounds .hold {
    justify-content: center;
    width: 30px;
    height: 30px;
    padding: 0;
    border-radius: 15px;
    background: var(--sel);
  }
  .with .aa {
    justify-content: center;
    width: 40px;
    padding: 0;
  }
  .with button:active {
    transform: scale(0.97);
  }
  .with button[aria-expanded='true'] {
    background: var(--sel);
  }
  .with :global(svg) {
    flex: none;
  }
  .with span {
    max-width: 130px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  /* With room to spare, voice and soundscape stand beside the keys. The bar and the
     keys stay as they are. */
  @media (min-height: 561px) {
    .roomy .lower {
      display: grid;
      grid-template-columns: minmax(0, 1fr) 360px minmax(0, 1fr);
      grid-template-areas: 'voice keys sounds';
      align-items: center;
      column-gap: 16px;
      margin: 4px calc(50% - 350px) 0;
    }
    .roomy .keys {
      grid-area: keys;
      width: 100%;
      margin: 0;
    }
    .roomy .with {
      display: contents;
    }
    .roomy .voice {
      grid-area: voice;
      justify-self: end;
    }
    .roomy .sounds {
      grid-area: sounds;
      justify-self: start;
    }
  }
  /* A low window: everything under the bar shares one row. */
  @media (max-height: 560px) and (min-width: 640px) {
    .lower {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 20px;
    }
    .keys {
      flex: 1;
      margin: 0;
    }
    .with {
      margin: 0;
    }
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
