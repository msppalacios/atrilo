<script lang="ts">
  import { duration, WPM } from '../lib/format'
  import { play } from '../lib/player.svelte'
  import { go } from '../lib/router.svelte'
  import type { Book, FullBook } from '../lib/types'
  import Cover from '../ui/Cover.svelte'
  import { fade } from 'svelte/transition'
  // First visit of an account: what Atrilo does, what to do with books, then the
  // voice, a model for chat, a book, and the phone.
  import { ArrowRight, BookOpen, Headphones, MessageCircle, MessagesSquare } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app, loadBooks, set, wants } from '../lib/app.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Provider, Voices } from '../lib/types'
  import LocalModels from '../ui/LocalModels.svelte'
  import ProviderIcon from '../ui/ProviderIcon.svelte'
  import ServiceSheet from '../ui/ServiceSheet.svelte'
  import Tour from '../ui/Tour.svelte'
  import { downloadVoice, type Amount } from '../lib/download'
  import Progress from '../ui/Progress.svelte'
  import { hosting } from '../lib/shell'
  import PhoneAccess from '../ui/PhoneAccess.svelte'
  import AddBook from '../ui/AddBook.svelte'
  import Gradient from '../ui/Gradient.svelte'

  const MOBY = ['#032234', '#163c53', '#fe8a60', '#ffbe9e']
  const ways = [
    ['both', 'Listen and ask', 'Books read aloud, and a chat about them.', MessagesSquare],
    ['voice', 'Listen', 'Books read aloud.', Headphones],
    ['chat', 'Ask', 'Read yourself, and chat about the book.', MessageCircle],
    ['neither', 'Just read', 'No voices or chat. Nothing to set up.', BookOpen],
  ] as const
  // The owner saw the tour before making the account.
  let step = $state<'tour' | 'ways' | 'voice' | 'model' | 'book' | 'phone' | 'ready'>(app.user?.owner ? 'ways' : 'tour')
  let providers = $state<Provider[]>([])
  let adding = $state('')
  // Programs listed above their provider rows, which then drop out.
  let found = $state<string[]>([])
  let needed = $state(0)
  let voices = $state<Voices | null>(null)
  let downloading = $state(false)
  let amount = $state<Amount>({ done: 0, total: 0 })

  async function pick(way: string) {
    await set({ talking: way }).catch(oops)
    if (wants.voice) {
      voices = await get<Voices>('/voices').catch(() => null)
      const v = voices
      if (v && !v.builtinProblem && !v.installed.af_heart) {
        needed = await get<{ needed: number }>('/voices/storage').then((s) => s.needed, () => 0)
        return void (step = 'voice')
      }
    }
    await model()
  }

  // A chat needs a model, unless one is already set up.
  async function model() {
    if (wants.chat) {
      const s = await get<{ providers: Provider[]; services: { chat?: unknown } }>('/services').catch(() => null)
      if (s && !s.services.chat) {
        providers = s.providers.filter((p) => p.chat)
        return void (step = 'model')
      }
    }
    step = 'book'
  }

  async function download() {
    downloading = true
    try {
      amount = { done: 0, total: 0 }
      await downloadVoice('af_heart', (a) => (amount = a))
      await model()
    } catch (e) {
      oops(e)
    } finally {
      downloading = false
    }
  }

  // The computer keeping the library is where a phone is added.
  const keeper = hosting && !!app.user?.owner

  // The book just added, to start from once setup is done.
  let first = $state<FullBook | null>(null)
  async function added(b: Book) {
    await loadBooks().catch(oops)
    first = await get<FullBook>(`/books/${b.id}`).catch(() => null)
    if (keeper) step = 'phone'
    else await ready()
  }
  async function ready() {
    if (first && (wants.voice || wants.chat || first.format === 'audio')) step = 'ready'
    else await finish()
  }
  async function start(how: 'listen' | 'ask' | 'read') {
    const b = first!
    go(how === 'ask' ? `/book/${b.id}/chat` : `/book/${b.id}`, true)
    if (how === 'listen') play(b, b.position)
    await finish()
  }

  // The steps this person will pass through, for the marks at the top.
  let order = $derived(['ways', 'voice', 'model', 'book', ...(keeper ? ['phone'] : [])])

  const length = (b: FullBook) => duration(b.format === 'audio' ? (b.blocks / 60) * WPM : b.words)

  async function finish() {
    await set({ onboarded: 'yes' }).catch(oops)
    await loadBooks().catch(oops)
  }
</script>

<div class="on">
  <!-- The tour is on black, as drawn; the light comes up with the first question. -->
  {#if step !== 'tour'}<div class="glow" transition:fade={{ duration: 500 }}><Gradient pal={MOBY} setup /></div>{/if}
  <div class="body" class:wide={step === 'model'}>
    {#if step === 'tour'}
      <Tour done={() => (step = 'ways')} />
    {:else}
      <div class="steps">{#each order as id, i (id)}<i class:done={step === 'ready' || i <= order.indexOf(step)}></i>{/each}</div>
    {/if}
    {#if step === 'ways'}
      <section class="in">
        <h1 class="disp">How do you want<br />your books?</h1>
        {#each ways as [id, title, line, Icon] (id)}
          <button class="row" onclick={() => pick(id)}>
            <Icon size={22} />
            <span class="grow"><strong>{title}</strong><span class="sub">{line}</span></span>
            <ArrowRight size={20} />
          </button>
        {/each}
        <p class="sub note">You can change this later in Settings.</p>
      </section>
    {:else if step === 'voice'}
      <section class="in">
        <h1 class="disp">Get the voice</h1>
        <p class="sub">A voice that runs on {keeper ? 'this computer' : 'your server'}, free and private. It is a download of {needed ? `about ${needed} MB` : 'about 130 MB'}, once. You can remove it in Settings.</p>
        {#if downloading}
          <Progress {amount} label="Downloading" />
        {:else}
          <button class="btn" onclick={download}>Download</button>
        {/if}
        <button class="btn g" onclick={model} disabled={downloading}>Not now</button>
      </section>
    {:else if step === 'model'}
      <section class="in">
        <h1 class="disp">Add a model<br />for chat</h1>
        <p class="sub">Pick a service, get its key from the page it opens, then paste and check. Free ones may train on what you send.</p>
        <LocalModels bind:found used={() => (step = 'book')} />
        <div class="providers">
          {#each providers.filter((p) => !found.includes(p.id)) as p (p.id)}
            <button class="row" onclick={() => (adding = p.id)}>
              <ProviderIcon id={p.id} />
              <span class="grow"><strong>{p.name}</strong><span class="sub">{p.note}</span></span>
              <ArrowRight size={18} />
            </button>
          {/each}
        </div>
        <button class="btn g" onclick={() => (step = 'book')}>Not now</button>
      </section>
    {:else if step === 'book'}
      <section class="in">
        <h1 class="disp">Add your<br />first book</h1>
        <p class="sub">EPUB, PDF or an audiobook.</p>
        <AddBook done={added}>{#snippet children(pick, busy, status)}<button class="btn" onclick={pick} disabled={busy}>{busy ? status : 'Choose a file'}</button>{/snippet}</AddBook>
        <button class="btn g" onclick={() => (keeper ? (step = 'phone') : finish())}>Later</button>
      </section>
    {:else if step === 'ready' && first}
      <section class="in">
        <div class="cover"><Cover book={first} width={130} /></div>
        <h1 class="disp">Where do you<br />want to start?</h1>
        <p class="sub">{first.title} is ready. {first.chapters.length} {first.chapters.length === 1 ? 'chapter' : 'chapters'}, about {length(first)}.</p>
        {#if wants.voice || first.format === 'audio'}<button class="btn" onclick={() => start('listen')}>{first.format === 'audio' ? 'Listen' : 'Read to me'}</button>{:else}<button class="btn" onclick={() => start('read')}>Start reading</button>{/if}
        {#if wants.chat && first.format !== 'audio'}<button class="btn g" onclick={() => start('ask')}>Ask a question</button>{/if}
      </section>
    {:else if step === 'phone'}
      <section class="in"><PhoneAccess done={ready} /></section>
    {/if}
  </div>
</div>
{#if adding}
  <ServiceSheet {providers} services={{}} kind="chat" start={adding} close={() => (adding = '')} saved={() => (step = 'book')} />
{/if}

<style>
  .on {
    min-height: 100dvh;
    position: relative;
    padding: var(--top) 24px var(--bot);
    display: flex;
    flex-direction: column;
  }
  .body {
    position: relative;
    flex: 1;
    display: flex;
    flex-direction: column;
    width: 100%;
    max-width: 400px;
    margin: 0 auto;
  }
  .steps {
    display: flex;
    gap: 5px;
    margin-top: 14px;
  }
  .steps i {
    flex: 1;
    height: 2px;
    background: rgba(255, 255, 255, 0.22);
    transition: background 0.3s;
  }
  .steps i.done {
    background: #fff;
  }
  section {
    margin-top: auto;
    display: grid;
    gap: 10px;
    padding-bottom: 8px;
  }
  /* In a window the questions sit in its middle; on a phone, under the thumb. */
  @media (min-width: 700px) {
    section {
      margin-bottom: auto;
    }
  }
  .body.wide {
    max-width: 460px;
  }
  /* In a window the services sit two across, so the page does not run past it. */
  @media (min-width: 900px) {
    .body.wide {
      max-width: 820px;
    }
    .providers {
      display: grid;
      grid-template-columns: 1fr 1fr;
      column-gap: 34px;
    }
  }
  .glow {
    position: absolute;
    inset: 0;
    pointer-events: none;
  }
  .providers strong {
    font-weight: 500;
  }
  h1 {
    font-size: 36px;
    margin-bottom: 8px;
  }
  .sub {
    display: block;
    color: rgba(255, 255, 255, 0.66);
    font-size: 15px;
  }
  .cover {
    display: flex;
    justify-content: center;
    margin-bottom: 8px;
  }
  .note {
    margin-top: 8px;
  }
</style>
