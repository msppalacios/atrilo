<script lang="ts">
  // The dock under the page: full while something plays, small while reading.
  import { Pause, Play, RotateCcw, RotateCw, Timer, Waves } from '@lucide/svelte'
  import { app, set } from '../lib/app.svelte'
  import { clock, WPM } from '../lib/format'
  import { play, player, setSpeed, skip, sleeper, sleepLeft, toggle } from '../lib/player.svelte'
  import { go } from '../lib/router.svelte'
  import type { Chapter, FullBook } from '../lib/types'

  let { book, chapter, block }: { book: FullBook; chapter: Chapter; block: number } = $props()

  let mine = $derived(player.book?.id === book.id && (player.playing || player.loading || player.block >= 0))
  let at = $derived(mine && player.block >= 0 ? player.block : block)
  let inside = $derived(Math.max(0, Math.min(chapter.count - 1, at - chapter.first)))
  let recording = $derived(book.format === 'audio')
  let total = $derived(recording ? chapter.count : (chapter.words / WPM) * 60)
  const speeds = ['1', '1.2', '1.5', '2', '0.8']
  function faster() {
    const next = speeds[(speeds.indexOf(app.settings.speed ?? '1') + 1) % speeds.length]
    set({ speed: next }).catch(() => {})
    setSpeed(Number(next))
  }
  let slow = $state(false)
  $effect(() => {
    if (!player.loading) return void (slow = false)
    const later = setTimeout(() => (slow = true), 8000)
    return () => clearTimeout(later)
  })
  // The minutes shown count down while it plays.
  let minutes = $derived((player.block, sleepLeft()))
  let passed = $derived((inside / Math.max(1, chapter.count)) * total)
  let voice = $derived.by(() => {
    if (app.settings.useService === 'yes' && app.settings.serviceVoice) return app.settings.serviceVoice
    const id = app.settings.voice ?? 'af_heart'
    return id.slice(3, 4).toUpperCase() + id.slice(4)
  })

  function seek(e: Event) {
    const n = chapter.first + Number((e.target as HTMLInputElement).value)
    if (mine) play(book, n)
    else document.querySelector(`[data-n="${n}"]`)?.scrollIntoView({ block: 'start', behavior: 'smooth' })
  }

  const start = () => (mine ? toggle() : play(book, at))
</script>

<div class="gl dock" class:big={mine}>
  {#if mine && player.loading}
    <p class="starting" role="status">{slow ? 'Still starting. The first time, the voice takes a little longer.' : 'Starting the voice'}</p>
  {/if}
  <div class="track">
    {#if mine}<span>{clock(passed)}</span>{/if}
    <input type="range" min="0" max={Math.max(0, chapter.count - 1)} value={inside} onchange={seek} aria-label="Place in the chapter" style="--at:{(inside / Math.max(1, chapter.count - 1)) * 100}%" />
    <span>{mine ? clock(total) : `${clock(total - passed)} left`}</span>
  </div>
  <div class="keys">
    {#if mine}
      {#if recording}
        <button class="voice" aria-label="Speed" onclick={faster}>{app.settings.speed ?? '1'}×</button>
      {:else}
        <button class="voice" onclick={() => go(`/book/${book.id}/voice`)}>{voice}</button>
      {/if}
      <div class="mid">
        <button aria-label="Back 15 seconds" onclick={() => skip(-15)}><RotateCcw size={24} /></button>
        <button class="rnd main" aria-label={player.playing ? 'Pause' : 'Play'} onclick={toggle} class:loading={player.loading}>
          {#if player.playing || player.loading}<Pause size={22} fill="currentColor" />{:else}<Play size={22} fill="currentColor" />{/if}
        </button>
        <button aria-label="Forward 15 seconds" onclick={() => skip(15)}><RotateCw size={24} /></button>
      </div>
    {/if}
    <div class="side">
      {#if mine}
        <button class="sleep" aria-label={minutes ? `Sleep timer, ${minutes} minutes left` : 'Sleep timer'} title="Sleep timer" onclick={sleeper}>
          <Timer size={21} />{#if minutes}<small>{minutes}</small>{/if}
        </button>
      {/if}
      {#if !recording}<button class="sounds" aria-label="Soundscapes" title="Soundscapes" onclick={() => go('/sounds')}><Waves size={22} /></button>{/if}
    </div>
    {#if !mine}<button class="rnd main" aria-label="Listen" onclick={start}><Play size={22} fill="currentColor" /></button>{/if}
  </div>
</div>

<style>
  .dock {
    border-radius: 34px;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 6px 6px 20px;
  }
  .dock.big {
    flex-direction: column;
    align-items: stretch;
    padding: 16px 20px 12px;
    gap: 6px;
  }
  .starting {
    text-align: center;
    font-size: 13px;
    color: var(--mut);
    animation: appear 0.3s var(--ease-out) backwards;
  }
  .track {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 12px;
    font-size: 13px;
    font-variant-numeric: tabular-nums;
    color: var(--mut);
    white-space: nowrap;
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
  }
  input::-moz-range-thumb {
    width: 12px;
    height: 12px;
    border: 0;
    border-radius: 6px;
    background: var(--fg);
  }
  .keys {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .big .keys {
    display: grid;
    grid-template-columns: 1fr auto 1fr;
  }
  .voice {
    justify-self: start;
    font-size: 15.5px;
    text-transform: capitalize;
    max-width: 90px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .mid {
    display: flex;
    align-items: center;
    gap: 24px;
  }
  .side {
    justify-self: end;
    display: flex;
    align-items: center;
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
