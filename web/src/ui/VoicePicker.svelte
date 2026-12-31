<script lang="ts">
  // Every voice there is, in one list: hear it, choose it, or download it. The
  // player and Settings both show this one.
  import { ArrowDownToLine, Check, Pause, Play, Search } from '@lucide/svelte'
  import { fade } from 'svelte/transition'
  import { untrack } from 'svelte'
  import { percent } from '../lib/download'
  import { oops } from '../lib/toast.svelte'
  import type { Voices } from '../lib/types'
  import { fetchVoice, hear, hush, title, voices } from '../lib/voices.svelte'

  // service says whether current is one of the service's voices.
  let { data, current, service, use, reload, held = false }: { held?: boolean; data: Voices; current: string; service: boolean; use: (id: string, built: boolean) => unknown; reload: () => Promise<unknown> } = $props()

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
  let found = $derived(all.filter((v) => `${v.name} ${v.about}`.toLowerCase().includes(query.trim().toLowerCase())))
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
      {#if all.length > 9}
        <label class="find"><Search size={17} /><input type="search" bind:value={query} placeholder="Search {all.length} voices" aria-label="Search voices" /></label>
      {/if}
      {#if theirs && !all.length}
        <label class="field"><span>Voice name, as your service writes it</span><input value={service ? current : ''} onchange={(e) => e.currentTarget.value.trim() && use(e.currentTarget.value.trim(), false)} /></label>
      {/if}
      <div class="scroll">
      <div class="list">
        {#each found.slice(0, room) as v (v.id)}
          {@const on = mine(v)}
          <div class="voice" class:on>
            <button class="rnd hear" aria-label={voices.heard === v.id ? `Stop ${v.name}` : `Hear ${v.name}`} class:wait={voices.waiting === v.id} onclick={() => (voices.heard === v.id ? hush() : hear(v.id, theirs))}>
              {#if voices.heard === v.id}<Pause size={15} fill="currentColor" />{:else}<Play size={15} fill="currentColor" />{/if}
            </button>
            <button class="pick" aria-pressed={on} onclick={() => choose(v)}>
              <b>{v.name}</b>{#if v.about}<small>{v.about}</small>{/if}
            </button>
            {#if on}
              <span class="end"><Check size={18} aria-label="In use" /></span>
            {:else if voices.getting === v.id}
              <small class="end" role="status">{percent(voices.amount) || 'Starting'}</small>
            {:else if !have(v)}
              <button class="get" disabled={!!voices.getting} aria-label="Download {v.name}" title={any ? 'Under 1 MB' : 'About 130 MB'} onclick={() => download(v)}><ArrowDownToLine size={15} />Download</button>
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
    background: rgba(255, 255, 255, 0.06);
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
    font-size: 14.5px;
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
    background: rgba(255, 255, 255, 0.06);
    color: var(--mut);
  }
  .find input {
    flex: 1;
    min-width: 0;
    font-size: 16px;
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
  .hear {
    width: 36px;
    height: 36px;
    background: rgba(255, 255, 255, 0.08);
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
    font-size: 16.5px;
    font-weight: 600;
  }
  small {
    font-size: 13px;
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
    font-size: 13px;
    font-weight: 500;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.2);
  }
  p {
    padding: 8px;
    font-size: 14.5px;
  }
  .warn {
    color: #ffb4a0;
  }
  .more {
    height: 1px;
  }
  @media (hover: hover) {
    .voice:hover:not(.on) {
      background: rgba(255, 255, 255, 0.045);
    }
    .hear:hover {
      background: rgba(255, 255, 255, 0.16);
    }
  }
</style>
