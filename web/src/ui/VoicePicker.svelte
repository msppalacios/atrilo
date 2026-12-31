<script lang="ts">
  // Every voice there is, in one list: hear it, choose it, or download it. The
  // player and Settings both show this one.
  import { ArrowDownToLine, Check, Eye, EyeOff, Pause, Play, Search } from '@lucide/svelte'
  import { fade } from 'svelte/transition'
  import { untrack } from 'svelte'
  import { percent } from '../lib/download'
  import { app, set } from '../lib/app.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Voices } from '../lib/types'
  import { fetchVoice, hear, hidden, hush, title, voices } from '../lib/voices.svelte'

  // service says whether current is one of the service's voices.
  let { data, current, service, use, reload, held = false, manage = false }: { held?: boolean; /** Voices can be hidden here. */ manage?: boolean; data: Voices; current: string; service: boolean; use: (id: string, built: boolean) => unknown; reload: () => Promise<unknown> } = $props()

  let theirs = $state(untrack(() => service)) // the service's list is shown
  let query = $state('')
  let room = $state(60) // how many are drawn; more as the end comes near
  $effect(() => hush)
  $effect(() => {
    void [query, theirs]
    room = 60
  })

  // The one in use comes first, as it stood when this opened: a long list hides it.
  const first = untrack(() => current)
  type Row = { id: string; name: string; about: string }
  let all = $derived<Row[]>(
    theirs
      ? (data.serviceVoices ?? []).map((v) => ({ id: v.id, name: title(v.name), about: '' })).sort((a, b) => Number(b.id === first) - Number(a.id === first))
      : data.builtinProblem ? [] : [...data.builtin].sort((a, b) => Number(b.id === first) - Number(a.id === first) || Number(!!data.installed[b.id]) - Number(!!data.installed[a.id])),
  )
  // A hidden voice is out of every list, except while choosing which to hide.
  let away = $derived(hidden(app.settings))
  let choosing = $state(false)
  const gone = (v: Row) => away.includes(v.id) && !mine(v)
  const flip = (v: Row) => set({ hiddenVoices: JSON.stringify(away.includes(v.id) ? away.filter((x) => x !== v.id) : [...away, v.id]) }).catch(oops)
  let shown = $derived(choosing ? all : all.filter((v) => !gone(v)))
  let count = $derived(all.filter(gone).length)
  let found = $derived(shown.filter((v) => `${v.name} ${v.about}`.toLowerCase().includes(query.trim().toLowerCase())))
  let any = $derived(Object.values(data.installed).some(Boolean))
  const mine = (v: Row) => theirs === service && v.id === current
  const have = (v: Row) => theirs || data.installed[v.id]

  function choose(v: Row) {
    if (!have(v)) return hear(v.id)
    if (!theirs) hear(v.id, false, true)
    use(v.id, !theirs)
  }
  async function download(v: Row) {
    try {
      await fetchVoice(v.id)
      await reload()
      await use(v.id, true)
    } catch (e) {
      oops(e)
    }
  }
  function near(node: HTMLElement) {
    const seen = new IntersectionObserver((e) => e[0].isIntersecting && (room += 60), { rootMargin: '400px' })
    seen.observe(node)
    return { destroy: () => seen.disconnect() }
  }
</script>

<div class="picker" class:held>
  {#if data.service}
    <div class="which" role="group" aria-label="Voices from" style="--at:{theirs ? 1 : 0}">
      <button class:on={!theirs} aria-pressed={!theirs} onclick={() => ((theirs = false), (query = ''))}>Built in</button>
      <button class:on={theirs} aria-pressed={theirs} onclick={() => ((theirs = true), (query = ''))}>Your service</button>
    </div>
  {/if}
  {#key theirs}
    <div class="shown" in:fade={{ duration: 180 }}>
      {#if theirs && data.serviceProblem}<p class="warn">{data.serviceProblem}</p>{/if}
      {#if !theirs && data.builtinProblem}<p class="mut">{data.builtinProblem}</p>{/if}
      {#if shown.length > 9}
        <label class="find"><Search size={17} /><input type="search" bind:value={query} placeholder="Search {shown.length} voices" aria-label="Search voices" /></label>
      {/if}
      {#if manage && all.length > 1}
        <div class="tools mut"><span>{choosing ? 'Tap the ones you never use' : count ? `${count} hidden` : ''}</span><button class="tap" onclick={() => (choosing = !choosing)}>{choosing ? 'Done' : 'Hide voices'}</button></div>
      {/if}
      {#if theirs && !all.length}
        <label class="field"><span>Voice name, as your service writes it</span><input value={service ? current : ''} onchange={(e) => e.currentTarget.value.trim() && use(e.currentTarget.value.trim(), false)} /></label>
      {/if}
      <div class="scroll">
      <div class="list">
        {#each found.slice(0, room) as v (v.id)}
          {@const on = mine(v)}
          <div class="voice" class:on class:gone={gone(v)}>
            <button class="rnd hear" aria-label={voices.heard === v.id ? `Stop ${v.name}` : `Hear ${v.name}`} class:wait={voices.waiting === v.id} onclick={() => (voices.heard === v.id || voices.waiting === v.id ? hush() : hear(v.id, theirs))}>
              {#if voices.heard === v.id || voices.waiting === v.id}<Pause size={15} fill="currentColor" />{:else}<Play size={15} fill="currentColor" />{/if}
            </button>
            <button class="pick" aria-pressed={on} onclick={() => (choosing ? on || flip(v) : choose(v))}>
              <b>{v.name}</b>{#if v.about}<small>{v.about}</small>{/if}
            </button>
            {#if on}
              <span class="end"><Check size={18} aria-label="In use" /></span>
            {:else if choosing}
              <button class="rnd eye" aria-pressed={gone(v)} aria-label={gone(v) ? `Show ${v.name}` : `Hide ${v.name}`} title={gone(v) ? 'Show' : 'Hide'} onclick={() => flip(v)}>{#if gone(v)}<EyeOff size={17} />{:else}<Eye size={17} />{/if}</button>
            {:else if voices.getting === v.id}
              <small class="end" role="status">{percent(voices.amount) || 'Starting'}</small>
            {:else if !have(v)}
              <button class="get tap" disabled={!!voices.getting} aria-label="Download {v.name}" title={any ? 'Under 1 MB' : 'About 130 MB'} onclick={() => download(v)}><ArrowDownToLine size={15} />Download</button>
            {/if}
          </div>
        {/each}
      </div>
      {#if found.length > room}<div use:near class="more"></div>{/if}
      {#if query && !found.length}<p class="mut">No voice has that name.</p>{/if}
      </div>
    </div>
  {/key}
</div>

<style>
  /* Inside the bar only the list moves: what is above and below it stays in reach. */
  .held,
  .held > .shown {
    display: flex;
    flex-direction: column;
    min-height: 0;
  }
  .held .scroll {
    min-height: 0;
    overflow: auto;
    overscroll-behavior: contain;
    scrollbar-width: none;
  }
  .which,
  .find {
    flex: none;
  }
  .which {
    position: relative;
    display: grid;
    grid-template-columns: 1fr 1fr;
    padding: 3px;
    border-radius: 21px;
    background: color-mix(in srgb, var(--fg) 6%, transparent);
    margin-bottom: 10px;
  }
  .which::before {
    content: '';
    position: absolute;
    inset: 3px 50% 3px 3px;
    border-radius: 18px;
    background: var(--sel);
    transform: translateX(calc(var(--at) * 100%));
    transition: transform 0.28s var(--ease-drawer);
  }
  .which button {
    position: relative;
    height: 36px;
    font-size: var(--t-small);
    font-weight: 500;
    color: var(--mut);
    transition: color 0.2s;
  }
  .which .on {
    color: var(--fg);
  }
  .find {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 42px;
    padding: 0 14px;
    margin-bottom: 8px;
    border-radius: 21px;
    background: color-mix(in srgb, var(--fg) 6%, transparent);
    color: var(--mut);
  }
  .find input {
    flex: 1;
    min-width: 0;
    font-size: var(--t-text);
    color: var(--fg);
    appearance: none;
  }
  .list {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 250px), 1fr));
    gap: 2px 8px;
  }
  .voice {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
    min-height: 56px;
    padding: 0 12px 0 8px;
    border-radius: 16px;
    transition: background 0.2s;
  }
  .voice.on {
    background: var(--sel);
  }
  .gone > :not(.eye) {
    opacity: 0.4;
  }
  .eye {
    width: 36px;
    height: 36px;
    color: var(--mut);
  }
  .tools {
    display: flex;
    justify-content: space-between;
    align-items: center;
    min-height: 36px;
    padding: 0 8px;
    font-size: var(--t-small);
  }
  .tools button {
    min-height: 36px;
    color: var(--fg);
  }
  .hear {
    width: 36px;
    height: 36px;
    background: color-mix(in srgb, var(--fg) 8%, transparent);
  }
  .wait {
    animation: wait 1.2s ease-in-out infinite;
  }
  @keyframes wait {
    50% {
      opacity: 0.45;
    }
  }
  .pick {
    flex: 1;
    min-width: 0;
    align-self: stretch;
    text-align: left;
  }
  b,
  small {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  b {
    font-size: var(--t-text);
    font-weight: 600;
  }
  small {
    font-size: var(--t-note);
    color: var(--mut);
    font-variant-numeric: tabular-nums;
  }
  .end {
    flex: none;
  }
  .get {
    display: flex;
    align-items: center;
    gap: 6px;
    flex: none;
    height: 32px;
    padding: 0 12px;
    border-radius: 16px;
    font-size: var(--t-note);
    font-weight: 500;
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--fg) 20%, transparent);
  }
  p {
    padding: 8px;
    font-size: var(--t-small);
  }
  .warn {
    color: #ffb4a0;
  }
  .more {
    height: 1px;
  }
  @media (hover: hover) {
    .voice:hover:not(.on) {
      background: color-mix(in srgb, var(--fg) 4.5%, transparent);
    }
    .hear:hover {
      background: color-mix(in srgb, var(--fg) 16%, transparent);
    }
  }
</style>
