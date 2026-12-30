<script lang="ts">
  // How the book is read aloud: opens out of the bar. The narrator first, then
  // the speed, the characters, and keeping it on this device.
  import { ArrowDownToLine, AudioLines, Check, ChevronLeft, ChevronRight, Search } from '@lucide/svelte'
  import { fade } from 'svelte/transition'
  import { get, patch, put } from '../lib/api'
  import { app, set, wants } from '../lib/app.svelte'
  import { percent } from '../lib/download'
  import { WPM } from '../lib/format'
  import { canSave, remove, save as saveChapters, saved } from '../lib/offline.svelte'
  import { restart, setSpeed } from '../lib/player.svelte'
  import { go } from '../lib/router.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import type { Chapter, FullBook, Named, Person, Voices } from '../lib/types'
  import { fetchVoice, hear, hush, voices } from '../lib/voices.svelte'
  import Toggle from './Toggle.svelte'

  let { book, own, data, changed }: { book: FullBook; own: Record<string, string>; data: Voices | null; changed: () => Promise<void> } = $props()

  let view = $state<'' | 'cast' | 'person' | 'offline'>('')
  let people = $state<Person[]>([])
  let theirs = $state<Named[]>([]) // voices a character can have
  let person = $state<Person | null>(null)
  let query = $state('')
  let saving = $state('')

  const recording = $derived(book.format === 'audio')
  let chosen = $derived({ ...app.settings, ...own } as Record<string, string | undefined>)
  let service = $derived(chosen.useService === 'yes' && !!data?.service)
  let current = $derived(service ? chosen.serviceVoice : (chosen.voice ?? 'af_heart'))
  let here = $derived((data?.builtin ?? []).filter((v) => data!.installed[v.id]))
  let away = $derived((data?.builtin ?? []).filter((v) => !data!.installed[v.id]))
  let remote = $derived((data?.serviceVoices ?? []).filter((v) => v.name.toLowerCase().includes(query.toLowerCase())))
  let any = $derived(Object.values(data?.installed ?? {}).some(Boolean))

  $effect(() => hush)

  const loadCast = () =>
    get<{ people: Person[]; voices: Named[] }>(`/books/${book.id}/cast`).then((c) => ((people = c.people), (theirs = c.voices)), oops)
  $effect(() => {
    if (own.cast === 'on') loadCast()
  })

  async function save(values: Record<string, string>) {
    try {
      await put(`/books/${book.id}/reading`, values)
      await changed()
      restart()
    } catch (e) {
      oops(e)
    }
  }
  const use = (id: string, built: boolean) => {
    if (built) hear(id)
    return save(built ? { useService: 'no', voice: id, serviceVoice: '' } : { useService: 'yes', serviceVoice: id, voice: '' })
  }
  async function download(id: string) {
    try {
      await fetchVoice(id)
      await use(id, true)
    } catch (e) {
      oops(e)
    }
  }

  const speeds = ['0.8', '1', '1.2', '1.5', '2']
  function speed(v: string) {
    set({ speed: v }).catch(oops)
    setSpeed(Number(v))
  }

  async function give(voice: string) {
    await patch(`/books/${book.id}/cast/${person!.id}`, { voice }).catch(oops)
    view = 'cast'
    await loadCast()
    restart()
  }

  // About 8 kB a second, 14 with a soundscape under the voice.
  const size = (list: Chapter[]) => `${Math.max(1, Math.round((list.reduce((n, c) => n + c.words, 0) / WPM) * 60 * (app.settings.sound ? 14 : 8) / 1000))} MB`
  let next = $derived(book.chapters.filter((c) => c.first + c.count > book.position).slice(0, 3))
  let onDevice = $derived(saved.list.filter((s) => s.book === book.id))
  async function keep(list: Chapter[]) {
    view = ''
    saving = 'Saving…'
    try {
      await saveChapters(book, list, chosen, (n) => (saving = `Saving ${n + 1} of ${list.length}…`))
      say('Saved to this device')
    } catch (e) {
      oops(e)
    }
    saving = ''
  }
</script>

{#snippet back(title: string, to: typeof view)}
  <button class="back" onclick={() => (view = to)}><ChevronLeft size={18} />{title}</button>
{/snippet}

{#snippet voice(id: string, name: string, about: string, pick: () => void)}
  <button class="voice" class:on={current === id} aria-pressed={current === id} onclick={pick}>
    <span class="grow"><b class="disp">{name}</b>{#if about}<small>{about}</small>{/if}</span>
    {#if current === id}<Check size={18} />{/if}
  </button>
{/snippet}

<div class="panel">
  {#key view}
    <div in:fade={{ duration: 160 }}>
      {#if view === 'cast'}
        {@render back('Characters', '')}
        {#each people as p (p.id)}
          <button class="line" onclick={() => ((person = p), (view = 'person'))}>
            <span class="grow">{p.name}<small>{p.about}</small></span>
            <span class="val">{theirs.find((v) => v.id === p.voice)?.name ?? ''}<ChevronRight size={16} /></span>
          </button>
        {:else}
          <p class="mut">People appear here as you reach them.</p>
        {/each}
        {#if people.length}<p class="mut hint">Wrong voice on a line? Select the line and choose Voice.</p>{/if}
      {:else if view === 'person' && person}
        {@render back(person.name, 'cast')}
        <div class="grid">
          {#each theirs as v (v.id)}
            <button class="voice" class:on={person.voice === v.id} onclick={() => (hear(v.id), give(v.id))}>
              <span class="grow"><b class="disp">{v.name}</b></span>{#if person.voice === v.id}<Check size={18} />{/if}
            </button>
          {/each}
        </div>
      {:else if view === 'offline'}
        {@render back('Listen offline', '')}
        <button class="line" onclick={() => keep(next)}><span class="grow">Next {next.length === 1 ? 'chapter' : `${next.length} chapters`}</span><span class="val">{size(next)}</span></button>
        <button class="line" onclick={() => keep(book.chapters)}><span class="grow">Whole book</span><span class="val">{size(book.chapters)}</span></button>
        {#if onDevice.length}
          <button class="line" onclick={() => remove(book.id).then(() => (view = ''), oops)}>
            <span class="grow">Remove from this device</span><span class="val">{Math.max(1, Math.round(onDevice.reduce((n, s) => n + s.bytes, 0) / 1e6))} MB</span>
          </button>
        {/if}
      {:else}
        <div class="speeds" role="group" aria-label="Speed">
          {#each speeds as s (s)}<button class:on={(app.settings.speed ?? '1') === s} aria-pressed={(app.settings.speed ?? '1') === s} onclick={() => speed(s)}>{s}×</button>{/each}
        </div>
        {#if !recording}
          {#if data}
            {#if data.serviceVoices?.length}
              <h3>Your service</h3>
              {#if data.serviceVoices.length > 12}
                <label class="find"><Search size={16} /><input bind:value={query} placeholder="Search voices" aria-label="Search voices" /></label>
              {/if}
              <div class="grid">{#each remote as v (v.id)}{@render voice(v.id, v.name, '', () => use(v.id, false))}{/each}</div>
              {#if here.length}<h3>Built in</h3>{/if}
            {/if}
            {#if !data.builtinProblem}
              {#if here.length}
                <div class="grid">{#each here as v (v.id)}{@render voice(v.id, v.name, v.about, () => use(v.id, true))}{/each}</div>
              {/if}
              {#if away.length}
                <h3>Not downloaded. Tap one to hear it.</h3>
                <div class="grid">
                  {#each away as v (v.id)}
                    <div class="voice off">
                      <button class="grow" aria-label="Hear {v.name}" onclick={() => hear(v.id)}><b class="disp">{v.name}</b><small>{voices.heard === v.id ? 'Playing' : v.about}</small></button>
                      {#if voices.getting === v.id}
                        <small class="now" role="status">{percent(voices.amount) || 'Starting'}</small>
                      {:else}
                        <button class="get" aria-label="Download {v.name}" title={any ? 'Download, under 1 MB' : 'Download, about 130 MB'} disabled={!!voices.getting} onclick={() => download(v.id)}><ArrowDownToLine size={17} /></button>
                      {/if}
                    </div>
                  {/each}
                </div>
              {/if}
            {:else if !data.service}
              <p class="mut">{data.builtinProblem}</p>
            {/if}
          {/if}
          {#if own.useService}
            <button class="line" onclick={() => save({ useService: '', voice: '', serviceVoice: '' })}><span class="grow">Use the same voice as my other books</span></button>
          {/if}
          {#if service && data?.expressive}
            <h3>Expressiveness</h3>
            <div class="speeds">
              {#each [['subtle', 'Subtle'], ['balanced', 'Balanced'], ['expressive', 'Expressive']] as [v, label] (v)}
                <button class:on={(chosen.expressiveness ?? 'balanced') === v} onclick={() => save({ expressiveness: v })}>{label}</button>
              {/each}
            </div>
          {/if}
          <div class="more">
            {#if book.fiction && wants.chat}
              <div class="line">
                <AudioLines size={19} />
                <span class="grow">Character voices<small>Each speaker gets a voice. Uses your chat model.</small></span>
                <Toggle on={own.cast === 'on'} label="Character voices" change={(on) => save({ cast: on ? 'on' : '' })} />
              </div>
              {#if own.cast === 'on'}
                <button class="line in" onclick={() => (view = 'cast')}>
                  <span class="gap"></span><span class="grow">Characters</span><span class="val">{people.length ? `${people.length} so far` : ''}<ChevronRight size={16} /></span>
                </button>
              {/if}
            {/if}
            {#if canSave}
              <button class="line" disabled={!!saving} onclick={() => (view = 'offline')}>
                <ArrowDownToLine size={19} /><span class="grow">Listen offline</span>
                <span class="val">{saving || (onDevice.length ? `${onDevice.length} saved` : '')}<ChevronRight size={16} /></span>
              </button>
            {/if}
            {#if book.recording}
              <button class="line" onclick={() => go(`/book/${book.recording}`)}>
                <AudioLines size={19} /><span class="grow">Your recording<small>Keeps its own place.</small></span><ChevronRight size={16} />
              </button>
            {/if}
          </div>
        {/if}
      {/if}
    </div>
  {/key}
</div>

<style>
  .panel {
    max-height: min(58dvh, 520px);
    overflow: auto;
    overscroll-behavior: contain;
    padding: 4px 2px 10px;
    scrollbar-width: none;
  }
  .panel::-webkit-scrollbar {
    display: none;
  }
  h3 {
    font-size: 13px;
    font-weight: 500;
    color: var(--mut);
    margin: 14px 8px 4px;
  }
  small {
    display: block;
    font-size: 13px;
    color: var(--mut);
    line-height: 1.35;
  }
  .grow {
    flex: 1;
    min-width: 0;
    text-align: left;
  }
  .speeds {
    display: flex;
    background: rgba(255, 255, 255, 0.06);
    border-radius: 20px;
    padding: 3px;
    margin-bottom: 8px;
  }
  .speeds button {
    flex: 1;
    height: 36px;
    border-radius: 17px;
    font-size: 14.5px;
    font-variant-numeric: tabular-nums;
    color: var(--mut);
    transition: background 0.2s, color 0.2s;
  }
  .speeds button.on {
    background: var(--sel);
    color: var(--fg);
  }
  .grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 2px 6px;
  }
  .voice {
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: 58px;
    padding: 7px 10px;
    border-radius: 16px;
    min-width: 0;
    transition: background 0.2s;
  }
  .voice b {
    display: block;
    font-size: 19px;
    line-height: 1.2;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .voice.on {
    background: var(--sel);
  }
  .voice.off b {
    opacity: 0.62;
  }
  .get {
    width: 38px;
    height: 38px;
    border-radius: 19px;
    display: grid;
    place-items: center;
    flex: none;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.2);
  }
  .now {
    font-variant-numeric: tabular-nums;
  }
  .more {
    margin-top: 8px;
    border-top: 1px solid var(--line);
    padding-top: 4px;
  }
  .line {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    min-height: 50px;
    padding: 6px 10px;
    border-radius: 14px;
    font-size: 15.5px;
  }
  .gap {
    width: 19px;
  }
  .val {
    font-size: 14.5px;
    white-space: nowrap;
  }
  .back {
    display: flex;
    align-items: center;
    gap: 6px;
    min-height: 44px;
    padding: 0 4px;
    font-weight: 600;
  }
  .find {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 40px;
    padding: 0 12px;
    margin-bottom: 4px;
    border-radius: 20px;
    background: rgba(255, 255, 255, 0.06);
  }
  .find input {
    flex: 1;
    min-width: 0;
    font-size: 16px;
  }
  p {
    padding: 4px 8px;
    font-size: 14.5px;
  }
  .hint {
    margin-top: 6px;
  }
  @media (hover: hover) {
    button.voice:not(.on):hover,
    .voice.off:hover,
    button.line:hover {
      background: rgba(255, 255, 255, 0.05);
    }
  }
</style>
