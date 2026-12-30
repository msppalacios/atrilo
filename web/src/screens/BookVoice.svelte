<script lang="ts">
  import { downloadVoice, percent, type Amount } from '../lib/download'
  // How one book is read. Anything left alone follows the person's own choices.
  import { ChevronLeft, ChevronRight } from '@lucide/svelte'
  import { get, post, put } from '../lib/api'
  import { app, set, wants } from '../lib/app.svelte'
  import { paletteOf, WPM } from '../lib/format'
  import { canSave, remove, save as saveChapters, saved } from '../lib/offline.svelte'
  import { restart, setSpeed } from '../lib/player.svelte'
  import { back, go } from '../lib/router.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import type { Chapter, FullBook, Voices } from '../lib/types'
  import Cover from '../ui/Cover.svelte'
  import Gradient from '../ui/Gradient.svelte'
  import Sheet from '../ui/Sheet.svelte'
  import Toggle from '../ui/Toggle.svelte'

  let { id }: { id: number } = $props()

  let book = $state<FullBook | null>(null)
  let data = $state<Voices | null>(null)
  let own = $state<Record<string, string>>({})
  let people = $state(0)
  let picking = $state(false)
  let busy = $state('')
  let amount = $state<Amount>({ done: 0, total: 0 })
  let saving = $state<'' | 'choose' | 'working'>('')
  let step = $state('')

  // About 8 kB a second, 14 with a soundscape under the voice.
  const size = (list: Chapter[]) => `${Math.max(1, Math.round((list.reduce((n, c) => n + c.words, 0) / WPM) * 60 * (app.settings.sound ? 14 : 8) / 1000))} MB`
  let next = $derived(book ? book.chapters.filter((c) => c.first + c.count > book!.position).slice(0, 3) : [])
  let onDevice = $derived(saved.list.filter((s) => s.book === id))

  async function keep(list: Chapter[]) {
    saving = 'working'
    try {
      await saveChapters(book!, list, chosen, (n) => (step = `Saving ${n + 1} of ${list.length}…`))
      say('Saved to this device')
    } catch (e) {
      oops(e)
    }
    saving = ''
  }

  const load = async () => {
    book = await get<FullBook>(`/books/${id}`)
    data = await get<Voices>('/voices')
    own = await get<Record<string, string>>(`/books/${id}/reading`)
    if (own.cast === 'on') people = (await get<{ people: unknown[] }>(`/books/${id}/cast`)).people.length
  }
  load().catch(oops)

  let chosen = $derived({ ...app.settings, ...own } as Record<string, string>)
  let service = $derived(chosen.useService === 'yes' && !!data?.service)
  let narrator = $derived(
    service
      ? (data?.serviceVoices?.find((v) => v.id === chosen.serviceVoice)?.name ?? chosen.serviceVoice ?? '')
      : (data?.builtin.find((v) => v.id === (chosen.voice ?? 'af_heart'))?.name ?? ''),
  )
  let sound = $derived(data?.sounds.find((s) => s.id === app.settings.sound)?.name ?? 'Off')

  async function save(values: Record<string, string>) {
    await put(`/books/${id}/reading`, values)
    own = await get<Record<string, string>>(`/books/${id}/reading`)
    restart()
  }

  async function pick(voice: string, remote: boolean) {
    try {
      if (!remote && data && !data.installed[voice]) {
        busy = voice
        amount = { done: 0, total: 0 }
        await downloadVoice(voice, (a) => (amount = a))
        data = await get<Voices>('/voices')
      }
      await save(remote ? { useService: 'yes', serviceVoice: voice, voice: '' } : { useService: 'no', voice, serviceVoice: '' })
      picking = false
    } catch (e) {
      oops(e)
    } finally {
      busy = ''
    }
  }

  function speed(v: string) {
    set({ speed: v }).catch(oops)
    setSpeed(Number(v))
  }
</script>

<main class="page">
  {#if book}<Gradient pal={paletteOf(book)} seed={book.id} {book} legible />{/if}
  <div class="top"><button class="rnd gl" aria-label="Back" onclick={() => back(`/book/${id}`)}><ChevronLeft size={22} /></button></div>
  {#if book && data}
    <div class="body">
      <div class="who">
        <Cover {book} width={240} />
        <div>
          <h1 class="disp">{book.title}</h1>
          <p>{book.author}</p>
        </div>
      </div>
      <div class="list">
        <h2 class="disp">How this book is read</h2>

      {#if book.recording}
        <button class="row" onclick={() => go(`/book/${book!.recording}`)}>
          <span class="grow">Your recording<br /><small class="mut">It keeps its own place.</small></span><ChevronRight size={17} />
        </button>
      {/if}
      <button class="row" onclick={() => (picking = true)}>
        <span class="grow">Narrator</span><span class="val">{narrator}<ChevronRight size={17} /></span>
      </button>

      {#if service && data.expressive}
        <div class="block">
          <span>Expressiveness</span>
          <div class="seg wide">
            {#each [['subtle', 'Subtle'], ['balanced', 'Balanced'], ['expressive', 'Expressive']] as [v, label] (v)}
              <button class:on={(chosen.expressiveness ?? 'balanced') === v} onclick={() => save({ expressiveness: v }).catch(oops)}>{label}</button>
            {/each}
          </div>
        </div>
      {/if}

      {#if book.fiction && wants.chat}
        <div class="row">
          <span class="grow">Character voices<br /><small class="mut">Each speaker gets a voice. Uses your chat model.</small></span>
          <Toggle on={own.cast === 'on'} label="Character voices" change={(on) => save({ cast: on ? 'on' : '' }).then(load).catch(oops)} />
        </div>
        {#if own.cast === 'on'}
          <button class="row" onclick={() => go(`/book/${id}/cast`)}>
            <span class="grow">Cast</span><span class="val">{people ? `${people} so far` : ''}<ChevronRight size={17} /></span>
          </button>
        {/if}
      {/if}

      {#if canSave}
        <button class="row" disabled={saving === 'working'} onclick={() => (saving = 'choose')}>
          <span class="grow">Save for offline</span>
          <span class="val">{saving === 'working' ? step : onDevice.length ? `${onDevice.length} saved` : ''}<ChevronRight size={17} /></span>
        </button>
      {/if}

      <div class="row">
        <span class="grow">Speed</span>
        <div class="seg">{#each ['0.8', '1', '1.2', '1.5', '2'] as s (s)}<button class:on={(app.settings.speed ?? '1') === s} onclick={() => speed(s)}>{s}×</button>{/each}</div>
      </div>
      <button class="row" onclick={() => go('/sounds')}>
        <span class="grow">Soundscape</span><span class="val">{sound}<ChevronRight size={17} /></span>
      </button>
      </div>
    </div>
  {/if}
</main>

{#if saving === 'choose' && book}
  <Sheet close={() => (saving = '')} title="Save to this device">
    <p class="mut">Listen without a connection. Chat still needs one.</p>
    <button class="row" onclick={() => keep(next)}><span class="grow">Next {next.length === 1 ? 'chapter' : `${next.length} chapters`}</span><span class="mut">{size(next)}</span></button>
    <button class="row" onclick={() => keep(book!.chapters)}><span class="grow">Whole book</span><span class="mut">{size(book.chapters)}</span></button>
    {#if onDevice.length}
      <button class="row" onclick={() => remove(id).then(() => (saving = '')).catch(oops)}>
        <span class="grow">Remove from this device</span><span class="mut">{Math.max(1, Math.round(onDevice.reduce((n, s) => n + s.bytes, 0) / 1e6))} MB</span>
      </button>
    {/if}
  </Sheet>
{/if}

{#if picking && data}
  <Sheet close={() => (picking = false)} title="Narrator">
    <button class="row" onclick={() => save({ useService: '', voice: '', serviceVoice: '' }).then(() => (picking = false)).catch(oops)}>
      <span class="grow">Same as other books</span>{#if !own.useService}<span class="mut">✓</span>{/if}
    </button>
    {#if data.service}
      {#each data.serviceVoices ?? [] as v (v.id)}
        <button class="row" onclick={() => pick(v.id, true)}><span class="grow">{v.name}</span><span class="mut">{own.serviceVoice === v.id ? '✓' : 'Your service'}</span></button>
      {/each}
    {/if}
    {#if !data.builtinProblem}
      {#each data.builtin as v (v.id)}
        <button class="row" disabled={!!busy} onclick={() => pick(v.id, false)}>
          <span class="grow">{v.name}<br /><small class="mut">{v.about}</small></span><span class="mut">{busy === v.id ? `Downloading ${percent(amount)}` : own.voice === v.id ? '✓' : ''}</span>
        </button>
      {/each}
    {/if}
  </Sheet>
{/if}

<style>
  /* The cover's light is the whole screen. */
  .page {
    position: relative;
    max-width: none;
    padding: calc(var(--top) + 4px) 20px 40px;
  }
  .top,
  .body {
    position: relative;
  }
  .who {
    display: flex;
    gap: 16px;
    align-items: center;
    margin: 14px 0 22px;
  }
  .who :global(img),
  .who :global(.lit) {
    flex: none;
    box-shadow: 0 22px 44px -12px rgba(0, 0, 0, 0.6);
  }
  .who :global(img) {
    width: 76px !important;
  }
  .who h1 {
    font-size: 30px;
    line-height: 1.05;
    overflow-wrap: anywhere;
  }
  .who p {
    margin-top: 6px;
  }
  .list h2 {
    font-size: 19px;
    margin-bottom: 4px;
  }
  /* One ink for every word: the light is only promised to be readable under
     it at full strength. */
  .page :global(.mut),
  .page .val,
  .page :global(.seg > *) {
    color: #f1efeb;
  }
  /* A tint under a word goes away from its ink, so it never costs contrast. */
  .page :global(.seg > .on) {
    background: rgba(0, 0, 0, 0.34);
  }
  .page :global(.row) {
    border-color: rgba(255, 255, 255, 0.2);
  }
  .page:global([data-pale]),
  .page:global([data-pale]) :global(.mut),
  .page:global([data-pale]) .val,
  .page:global([data-pale]) :global(.seg > *) {
    color: #1c1710;
  }
  /* Under dark ink the cover's shadow stays soft, clear of the words below. */
  .page:global([data-pale]) .who :global(img),
  .page:global([data-pale]) .who :global(.lit) {
    box-shadow: 0 10px 22px -12px rgba(0, 0, 0, 0.45);
  }
  .page:global([data-pale]) :global(.row) {
    border-color: rgba(28, 23, 16, 0.18);
  }
  .page:global([data-pale]) :global(.seg > .on) {
    background: rgba(255, 255, 255, 0.55);
  }
  .page:global([data-pale]) :global([role='switch']:not(.on)) {
    background: rgba(28, 23, 16, 0.28);
  }
  .val {
    display: flex;
    align-items: center;
    gap: 4px;
    color: var(--mut);
  }
  .block {
    padding: 16px 0;
    border-bottom: 1px solid var(--line);
  }
  .wide {
    display: flex;
    margin-top: 12px;
    background: var(--s1);
  }
  .wide button {
    flex: 1;
  }
  .row .seg {
    font-size: 13.5px;
  }
  .row .seg button {
    padding: 7px 9px;
  }
  @media (min-width: 900px) {
    .page {
      display: flex;
      flex-direction: column;
      padding: 28px 56px 56px;
    }
    .body {
      flex: 1;
      display: grid;
      grid-template-columns: 1fr minmax(0, 560px);
      gap: 80px;
      align-items: center;
      padding: 0 40px;
    }
    .who {
      flex-direction: column;
      align-items: flex-start;
      gap: 28px;
      margin: 0;
    }
    .who :global(img) {
      width: 240px !important;
    }
    .who h1 {
      font-size: 56px;
    }
    .list h2 {
      font-size: 26px;
      margin-bottom: 10px;
    }
  }
</style>
