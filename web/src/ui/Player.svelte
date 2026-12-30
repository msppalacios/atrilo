<script lang="ts">
  // The dock under the page: full while something plays, small while reading.
  import { Check, Moon, Pause, Play, RotateCcw, RotateCw, Waves } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app, set } from '../lib/app.svelte'
  import { clock, WPM } from '../lib/format'
  import { play, player, setSpeed, skip, sleepFor, sleepLeft, toggle } from '../lib/player.svelte'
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
  // This book's own narrator, where it has one, is the one that is heard.
  let own = $state<Record<string, string>>({})
  $effect(() => {
    get<Record<string, string>>(`/books/${book.id}/reading`).then((r) => (own = r), () => {})
  })
  let voice = $derived.by(() => {
    const chosen = { ...app.settings, ...own }
    if (chosen.useService === 'yes' && chosen.serviceVoice) return chosen.serviceVoice
    const id = chosen.voice ?? 'af_heart'
    return id.slice(3, 4).toUpperCase() + id.slice(4)
  })
  let sound = $derived(app.settings.sound ? app.settings.sound[0].toUpperCase() + app.settings.sound.slice(1) : '')
  let sleeping = $state(false)
  const sleepFrom = (choice: number | 'chapter') => ((sleeping = false), sleepFor(choice))

  function seek(e: Event) {
    const n = chapter.first + Number((e.target as HTMLInputElement).value)
    if (mine) play(book, n)
    else document.querySelector(`[data-n="${n}"]`)?.scrollIntoView({ block: 'start', behavior: 'smooth' })
  }

  const start = () => (mine ? toggle() : play(book, at))
</script>

{#if sleeping}
  <button class="away" aria-label="Close" tabindex="-1" onclick={() => (sleeping = false)}></button>
  <div class="gl menu" role="menu" aria-label="Sleep timer">
    {#each [[0, 'Off'], [15, '15 minutes'], [30, '30 minutes'], [45, '45 minutes'], [60, '1 hour'], ['chapter', 'End of chapter']] as const as [choice, label] (label)}
      <button role="menuitem" onclick={() => sleepFrom(choice)}>
        {label}{#if choice === 0 ? !player.sleep && !player.until : choice === 'chapter' && player.until}<Check size={16} />{/if}
      </button>
    {/each}
  </div>
{/if}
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
        <button class="rnd main" aria-label={player.playing ? 'Pause' : player.loading ? 'Cancel' : 'Play'} onclick={toggle} class:loading={player.loading}>
          {#if player.playing || player.loading}<Pause size={22} fill="currentColor" />{:else}<Play size={22} fill="currentColor" />{/if}
        </button>
        <button aria-label="Forward 15 seconds" onclick={() => skip(15)}><RotateCw size={24} /></button>
      </div>
    {/if}
    <div class="side">
      {#if mine}
        <button class="sleep" aria-label={player.until ? 'Sleep timer: end of chapter' : minutes ? `Sleep timer, ${minutes} minutes left` : 'Sleep timer'} title="Sleep timer" aria-expanded={sleeping} onclick={() => (sleeping = !sleeping)}>
          <Moon size={20} />{#if minutes}<small>{minutes}</small>{:else if player.until}<small>End</small>{/if}
        </button>
      {/if}
      {#if !recording}
        <button class="sounds" aria-label={sound ? `Soundscape: ${sound}` : 'Soundscapes'} title="Soundscapes" onclick={() => go('/sounds')}>
          {#if sound}
            <span class="waves" class:moving={player.playing} aria-hidden="true">{#each [0, 1, 2, 3] as i (i)}<i style="animation-delay:{-i * 0.37}s"></i>{/each}</span><small>{sound}</small>
          {:else}
            <Waves size={22} />
          {/if}
        </button>
      {/if}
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
  .away {
    position: fixed;
    inset: 0;
    cursor: default;
  }
  .menu {
    position: absolute;
    right: 24px;
    bottom: calc(100% - 4px);
    display: grid;
    min-width: 190px;
    padding: 6px;
    border-radius: 18px;
    background: rgba(30, 30, 32, 0.96);
    z-index: 2;
    transform-origin: bottom right;
    animation: appear 0.16s var(--ease-out) backwards;
  }
  .menu button {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 16px;
    padding: 10px 12px;
    border-radius: 12px;
    font-size: 14.5px;
    text-align: left;
  }
  .menu button:hover {
    background: var(--sel);
  }
  .waves {
    display: flex;
    align-items: center;
    gap: 2.5px;
    height: 20px;
  }
  .waves i {
    width: 2.5px;
    height: 16px;
    border-radius: 2px;
    background: currentColor;
    transform: scaleY(0.45);
  }
  .waves.moving i {
    animation: wave 1.5s ease-in-out infinite;
  }
  @keyframes wave {
    50% {
      transform: scaleY(1);
    }
  }
  .sounds small {
    font-size: 13px;
    margin-left: 5px;
  }
  @media (prefers-reduced-motion: reduce) {
    .waves.moving i {
      animation: none;
    }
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
