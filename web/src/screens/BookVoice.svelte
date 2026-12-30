<script lang="ts">
  import { downloadVoice, percent, type Amount } from '../lib/download'
  // How one book is read. Anything left alone follows the person's own choices.
  import { ChevronRight } from '@lucide/svelte'
  import { get, post, put } from '../lib/api'
  import { app, set, wants } from '../lib/app.svelte'
  import { paletteOf, WPM } from '../lib/format'
  import { canSave, remove, save as saveChapters, saved } from '../lib/offline.svelte'
  import { restart, setSpeed } from '../lib/player.svelte'
  import { go } from '../lib/router.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import type { Chapter, FullBook, Voices } from '../lib/types'
  import Cover from '../ui/Cover.svelte'
  import Gradient from '../ui/Gradient.svelte'
  import Head from '../ui/Head.svelte'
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
  let pale = $state(false)
</script>

<main class="page">
  {#if book}<div class="wash"><Gradient pal={paletteOf(book)} seed={book.id} {book} fall={pale ? [180, 440] : undefined} onpale={(p) => (pale = p)} /></div>{/if}
  <div class="over">
    <Head fallback="/book/{id}" />
    {#if book && data}
      <div class="what">
        <Cover {book} width={62} />
        <h1 class="disp">How this book is read</h1>
      </div>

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
    {/if}
  </div>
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
  /* The light is the window's, not the column's. */
  .wash {
    position: absolute;
    top: 0;
    left: calc(50% - 50vw);
    right: calc(50% - 50vw);
    height: 340px;
    mask-image: linear-gradient(#000 45%, transparent);
  }
  /* A pale light holds only the title, then falls away before the list, which
     is written light. */
  .wash:global([data-pale]) {
    height: 510px;
    mask-image: none;
  }
  .wash:global([data-pale]) + .over .what {
    margin-bottom: 170px;
  }
  .page {
    position: relative;
  }
  .over {
    position: relative;
  }
  .what {
    display: flex;
    gap: 18px;
    align-items: center;
    margin: 8px 0 28px;
  }
  .what h1 {
    font-size: 30px;
    line-height: 1.05;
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
</style>
