<script lang="ts">
  // Who reads this book: opens out of the bar. The voices, and under them what
  // else can be done with the reading.
  import { ArrowDownToLine, AudioLines, Check, ChevronLeft, ChevronRight, Undo2 } from '@lucide/svelte'
  import { fade } from 'svelte/transition'
  import { get, patch, put } from '../lib/api'
  import { app, wants } from '../lib/app.svelte'
  import { WPM } from '../lib/format'
  import { canSave, remove, save as saveChapters, saved } from '../lib/offline.svelte'
  import { restart } from '../lib/player.svelte'
  import { go } from '../lib/router.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import type { Chapter, FullBook, Named, Person, Voices } from '../lib/types'
  import { chosenVoice, hear, hush } from '../lib/voices.svelte'
  import Toggle from './Toggle.svelte'
  import VoicePicker from './VoicePicker.svelte'

  let { book, own, data, changed }: { book: FullBook; own: Record<string, string>; data: Voices | null; changed: () => Promise<void> } = $props()

  let view = $state<'' | 'cast' | 'person' | 'offline'>('')
  let people = $state<Person[]>([])
  let theirs = $state<Named[]>([]) // voices a character can have
  let person = $state<Person | null>(null)
  let saving = $state('')

  let chosen = $derived({ ...app.settings, ...own } as Record<string, string | undefined>)
  let now = $derived(chosenVoice(chosen, data))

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
  const use = (id: string, built: boolean) => save(built ? { useService: 'no', voice: id, serviceVoice: '' } : { useService: 'yes', serviceVoice: id, voice: '' })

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

<div class="panel">
  {#key view}
    <div class="view" class:main={!view} in:fade={{ duration: 160 }}>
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
            <button class="voice" class:on={person.voice === v.id} onclick={() => (hear(v.id, false, true), give(v.id))}>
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
        {#if data}<VoicePicker held {data} current={now.id} service={now.service} {use} reload={changed} />{/if}
        {#if now.service && data?.expressive}
          <h3>Expressiveness</h3>
          <div class="speeds">
            {#each [['subtle', 'Subtle'], ['balanced', 'Balanced'], ['expressive', 'Expressive']] as [v, label] (v)}
              <button class:on={(chosen.expressiveness ?? 'balanced') === v} onclick={() => save({ expressiveness: v })}>{label}</button>
            {/each}
          </div>
        {/if}
        <div class="more">
          {#if own.useService}
            <button class="line" onclick={() => save({ useService: '', voice: '', serviceVoice: '' })}><Undo2 size={19} /><span class="grow">Same voice as my other books</span></button>
          {/if}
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
    </div>
  {/key}
</div>

<style>
  .panel {
    max-height: min(58dvh, 520px);
    display: flex;
    flex-direction: column;
    padding: 4px 2px 10px;
  }
  .view {
    min-height: 0;
    overflow: auto;
    overscroll-behavior: contain;
    scrollbar-width: none;
  }
  .main {
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }
  .main > :global(:not(.held)) {
    flex: none;
  }
  h3 {
    font-size: var(--t-note);
    font-weight: 500;
    color: var(--mut);
    margin: 14px 8px 4px;
  }
  small {
    display: block;
    font-size: var(--t-note);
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
    background: color-mix(in srgb, var(--fg) 6%, transparent);
    border-radius: 20px;
    padding: 3px;
    margin-bottom: 8px;
  }
  .speeds button {
    flex: 1;
    height: 36px;
    border-radius: 17px;
    font-size: var(--t-small);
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
    font-size: var(--t-large);
    line-height: 1.2;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .voice.on {
    background: var(--sel);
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
    font-size: var(--t-label);
  }
  .gap {
    width: 19px;
  }
  .val {
    font-size: var(--t-small);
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
  p {
    padding: 4px 8px;
    font-size: var(--t-small);
  }
  .hint {
    margin-top: 6px;
  }
  @media (hover: hover) {
    button.voice:not(.on):hover,
    button.line:hover {
      background: color-mix(in srgb, var(--fg) 5%, transparent);
    }
  }
</style>
