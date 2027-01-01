<script lang="ts">
  import { Pause, Play, Volume1, Volume2, X } from '@lucide/svelte'
  import { alone, ambient, level, quiet } from '../lib/ambient.svelte'
  import { get } from '../lib/api'
  import { app, loadBooks, set } from '../lib/app.svelte'
  import { paletteOf } from '../lib/format'
  import { player, restart } from '../lib/player.svelte'
  import { back, route } from '../lib/router.svelte'
  import { keep, last } from '../lib/seen'
  import { calm, enter, leave } from '../lib/motion'
  import { oops } from '../lib/toast.svelte'
  import type { Sound, Voices } from '../lib/types'
  import Me from '../ui/Me.svelte'
  import Strings from '../ui/Strings.svelte'
  import TabBar from '../ui/TabBar.svelte'

  let sounds = $state(last<Sound[]>('/sounds') ?? [])
  get<Voices>('/voices').then((v) => (sounds = keep('/sounds', v.sounds))).catch(oops)
  if (!app.books) loadBooks().catch(() => {})

  let chosen = $derived(app.settings.sound ?? '')
  let sound = $derived(sounds.find((s) => s.id === chosen))
  let pal = $derived(paletteOf(player.book ?? app.books?.[0]))
  // Under a book that is playing, the choice goes into the voice. Otherwise it plays by itself.
  // One still on its way to playing is not heard yet.
  let underVoice = $derived(player.playing && player.book?.format !== 'audio')
  let heard = $derived(chosen !== '' && (alone.id === chosen || (underVoice && !alone.off)))

  let loud = $derived(Number(app.settings.soundLevel ?? 70))
  let held = $state(false)
  $effect(() => level(loud, !held))
  const louder = (v: string) => set({ soundLevel: v }).then(restart).catch(oops)

  // Opened from a book, it is a window over that book, without the tabs.
  const over = route.hash === '#book'
  let act = $derived(
    chosen && !heard
      ? { name: `Play ${sound?.name ?? 'the soundscape'}`, Icon: Play, run: () => pick(chosen) }
      : heard
        ? { name: 'Stop the soundscape', Icon: Pause, run: () => hush() }
        : { name: 'Play a soundscape', Icon: Play, run: () => sounds[0] && pick(sounds[0].id) },
  )

  // Stopped by itself, the choice stays; under a voice, it leaves the voice alone.
  const hush = () => (underVoice ? pick('') : ((alone.off = true), quiet(0.6)))

  // One name dissolves into the next, in the same place.
  const name = (_node: Element, _p: unknown, { direction }: { direction?: string } = {}) => ({
    duration: calm() ? 160 : direction === 'out' ? 260 : 620,
    delay: direction === 'out' ? 0 : 90,
    easing: (t: number) => 1 - (1 - t) ** 3,
    css: (t: number, u: number) => `opacity:${t};` + (calm() ? '' : `filter:blur(${u * 12}px);transform:translateY(${(direction === 'out' ? -14 : 18) * u}px)`),
  })

  function pick(id: string) {
    // Before anything is awaited: phones only allow sound that began with a tap.
    alone.off = false
    if (underVoice || !id) quiet(id ? 0 : 0.6)
    else ambient(id).catch(oops)
    set({ sound: id }).then(restart).catch(oops)
  }
</script>

<main class:over in:enter|global out:leave|global>
  <div class="art in"><Strings {pal} sound={chosen} playing={heard} /></div>
  <div class="corner">{#if over}<button class="rnd gl" aria-label={act.name} onclick={act.run}><act.Icon size={20} /></button><button class="rnd gl" aria-label="Back to the book" onclick={() => back('/')}><X size={22} /></button>{:else}<Me />{/if}</div>
  <div class="foot" class:gone={!sounds.length}>
    <div class="named">
      {#key chosen}
        <div in:name out:name><h1 class="disp">{sound?.name ?? 'Off'}</h1><p>{sound?.line ?? 'Only the voice.'}</p></div>
      {/key}
    </div>
    <div class="fit">
      <div class="picks">
        <button class="tap" class:on={!chosen} aria-pressed={!chosen} onclick={() => pick('')}>Off</button>
        {#each sounds as s (s.id)}<button class="tap" class:on={chosen === s.id} aria-pressed={chosen === s.id} onclick={() => pick(s.id)}>{s.name}</button>{/each}
      </div>
      <!-- Off, it fades where it stands, so nothing above it moves. -->
      <div class="volume" class:gone={!chosen} inert={!chosen}>
        <Volume1 size={18} />
        <input type="range" min="0" max="100" value={loud} aria-label="Soundscape volume" style="--at:{loud}%"
          oninput={(e) => ((held = true), (app.settings.soundLevel = e.currentTarget.value))} onchange={(e) => ((held = false), louder(e.currentTarget.value))} />
        <Volume2 size={18} />
      </div>
    </div>
  </div>
</main>
{#if !over}<TabBar on="/sounds" {act} />{/if}

<style>
  main {
    height: 100dvh;
    display: flex;
    flex-direction: column;
  }
  /* The lines end above the words, never behind them. */
  .art {
    position: relative;
    flex: 1;
    min-height: 0;
    -webkit-mask-image: linear-gradient(#000 92%, transparent);
    mask-image: linear-gradient(#000 92%, transparent);
  }
  .corner {
    position: fixed;
    top: var(--top);
    right: 16px;
    z-index: 2;
    display: flex;
    gap: 8px;
  }
  @media (min-width: 900px) {
    .corner {
      top: calc(var(--row) + 2px);
      right: 56px;
    }
    /* The picture starts under the tabs, with air between them. */
    .art {
      margin-top: calc(var(--row) + 48px);
    }
  }
  .foot {
    width: 100%;
    max-width: 560px;
    margin: 0 auto;
    padding: clamp(12px, 3vh, 32px) 20px calc(var(--bot) + 84px);
    text-align: center;
    transition: opacity 0.35s var(--ease-out);
  }
  .over .foot {
    padding-bottom: calc(var(--bot) + 24px);
  }
  @media (min-width: 900px) {
    .foot,
    .over .foot {
      padding-bottom: clamp(16px, 4vh, 40px);
    }
  }
  .named {
    display: grid;
  }
  .named > div {
    grid-area: 1 / 1;
  }
  /* As wide as the row of names, so the volume below it is too. */
  .fit {
    display: grid;
    width: fit-content;
    max-width: 100%;
    margin: 0 auto;
  }
  h1 {
    font-size: var(--t-hero);
    line-height: 1.1;
  }
  p {
    color: #bdbab4;
    margin: 6px 0 clamp(8px, 3.5vh, 36px);
  }
  .picks {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 2px clamp(11px, 3.4vw, 21px);
    font-size: var(--t-text);
    color: var(--mut);
    padding: 6px 0 18px;
    white-space: nowrap;
  }
  .picks button {
    padding: 6px 0;
    transition: color 0.35s, transform 0.16s var(--ease-out);
  }
  .picks button:active {
    transform: scale(0.94);
  }
  .picks button.on {
    color: #fff;
  }
  .volume {
    display: flex;
    align-items: center;
    gap: 14px;
    color: #bdbab4;
    transition: opacity 0.35s var(--ease-out);
  }
  .volume input {
    flex: 1;
    min-width: 0;
    appearance: none;
    height: 28px;
    background: linear-gradient(90deg, #f1efeb var(--at), rgba(255, 255, 255, 0.2) var(--at)) center / 100% 3px no-repeat;
  }
  @media (pointer: coarse) {
    .volume input {
      height: 44px;
      margin: -8px 0;
    }
  }
  .volume input::-webkit-slider-thumb {
    appearance: none;
    width: 16px;
    height: 16px;
    border-radius: 8px;
    background: #fff;
  }
  .volume input::-moz-range-thumb {
    width: 16px;
    height: 16px;
    border: 0;
    border-radius: 8px;
    background: #fff;
  }
  .gone {
    opacity: 0;
  }
</style>
