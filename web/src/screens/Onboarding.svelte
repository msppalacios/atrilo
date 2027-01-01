<script lang="ts">
  import { duration, paletteOf, WPM } from '../lib/format'
  import { play, prepare } from '../lib/player.svelte'
  import { go } from '../lib/router.svelte'
  import type { Book, FullBook } from '../lib/types'
  import Cover from '../ui/Cover.svelte'
  // First visit of an account: what Atrilo does, what to do with books, then the
  // voice, a model for chat, a book, and the phone.
  import { ArrowRight, BookOpen, Check, ChevronDown, ChevronLeft, ChevronRight, Headphones, MessageCircle, MessagesSquare } from '@lucide/svelte'
  import { cubicInOut } from 'svelte/easing'
  import { fade, slide } from 'svelte/transition'
  import { get, put } from '../lib/api'
  import { app, loadBooks, set, wants } from '../lib/app.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Provider, Service, Storage, Voices } from '../lib/types'
  import Fit from '../ui/Fit.svelte'
  import LocalModels from '../ui/LocalModels.svelte'
  import ProviderIcon from '../ui/ProviderIcon.svelte'
  import ServiceSheet from '../ui/ServiceSheet.svelte'
  import Story from '../ui/Story.svelte'
  import { GOALS } from '../lib/days'
  import { downloadVoice, type Amount } from '../lib/download'
  import Progress from '../ui/Progress.svelte'
  import { computer, place } from '../lib/place'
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
  // The computer keeping the library is where a phone is added.
  const keeper = computer() && !!app.user?.owner

  type Step = 'story' | 'ways' | 'goal' | 'voice' | 'model' | 'book' | 'phone'
  // The owner saw the story before making the account.
  let step = $state<Step | 'ready'>(app.user?.owner ? 'ways' : 'story')
  let providers = $state<Provider[]>([])
  let services = $state<{ chat?: Service; voice?: Service }>({})
  let adding = $state<{ id: string; kind: 'chat' | 'voice' } | null>(null)
  // Programs listed above their provider rows, which then drop out.
  let found = $state<string[]>([])
  let host = $state<Storage>()
  let voices = $state<Voices | null>(null)
  let downloading = $state(false)
  let amount = $state<Amount>({ done: 0, total: 0 })
  // Reads with a service of theirs in place of the built-in voice.
  let elsewhere = $state(false)
  // A server that has its voice and its models already has nothing to ask about.
  let had = $state({ voice: false, chat: false })

  let installed = $derived(!!voices?.installed.af_heart)
  const refresh = () =>
    Promise.all([
      get<Voices>('/voices').then((v) => (voices = v)),
      get<Storage>('/voices/storage').then((s) => (host = s)),
      get<{ providers: Provider[]; services: { chat?: Service; voice?: Service } }>('/services').then((s) => ((providers = s.providers), (services = s.services))),
    ])
  const known = refresh().then(() => (had = { voice: installed || !!services.voice, chat: !!services.chat })).catch(oops)

  // The steps this person will pass through, and how far they have come. Any of
  // those can be gone back to; none ahead of them can be jumped to.
  let order = $derived<Step[]>([
    'ways',
    'goal',
    ...(wants.voice && !had.voice ? (['voice'] as const) : []),
    ...((wants.chat && !had.chat) || elsewhere ? (['model'] as const) : []),
    'book',
    ...(keeper ? (['phone'] as const) : []),
  ])
  let reached = $state<Step[]>(['ways'])
  let at = $derived(order.indexOf(step as Step))
  let ahead = $derived(at < 0 ? undefined : order[at + 1])
  function open(to: Step) {
    if (!reached.includes(to)) reached.push(to)
    step = to
    // Everything Atrilo needs is set by now, so a phone that signs in while this
    // step is open goes to the library. This screen stays until it is done here.
    if (to === 'phone') put('/settings', { onboarded: 'yes' }).catch(oops)
  }
  const next = (from: Step) => {
    const to = order[order.indexOf(from) + 1]
    if (to) open(to)
    else ready()
  }

  let picked = $state('')
  async function pick(way: string) {
    await known
    await set({ talking: way }).then(() => {
      // Another way has other steps, and those are still to be taken.
      if (way !== picked) reached = ['ways']
      picked = way
      elsewhere = false
      next('ways')
    }, oops)
  }

  let notch = $state(Math.max(0, GOALS.indexOf(Number(app.settings.goal ?? 15))))
  let goal = $derived(GOALS[notch])
  // How soon a book of ordinary length is finished, at the speed of a voice.
  function pace(minutes: number) {
    const days = Math.round((300 * 275) / WPM / minutes)
    return days < 14 ? `${days} days` : days < 60 ? `${Math.round(days / 7)} weeks` : `${Math.round(days / 30)} months`
  }
  async function aim(minutes: number) {
    await set({ goal: String(minutes) }).then(() => next('goal'), oops)
  }

  async function download() {
    downloading = true
    try {
      amount = { done: 0, total: 0 }
      await downloadVoice('af_heart', (a) => (amount = a))
      await refresh()
      if (step === 'voice') next('voice')
    } catch (e) {
      oops(e)
    } finally {
      downloading = false
    }
  }
  function useService() {
    elsewhere = true
    next('voice')
  }

  const uses = (p: Provider) => (['chat', 'voice'] as const).filter((k) => services[k]?.provider === p.id)
  let offered = $derived(providers.filter((p) => !found.includes(p.id) && ((wants.chat && p.chat) || (wants.voice && p.voice))))
  // The free ones first, and the rest once asked for. One in use is always shown.
  let all = $state(false)
  let shown = $derived(all ? offered : offered.filter((p, i) => i < 3 || uses(p).length))
  const PLANS = { free: 'Free', paid: 'Paid', here: computer() ? `On this ${place()}` : 'On your server', '': '' }
  const jobs = (p: Provider) => (uses(p).length ? `In use for ${uses(p).join(' and ')}` : p.chat && p.voice ? 'Chat and voices' : p.chat ? 'Chat' : 'Voices')
  // Opened for the job that is still missing.
  const add = (p: Provider) => (adding = { id: p.id, kind: uses(p)[0] ?? (p.chat && wants.chat && (!services.chat || !p.voice) ? 'chat' : p.voice && wants.voice ? 'voice' : 'chat') })
  const named = (s?: Service) => s && `${providers.find((p) => p.id === s.provider)?.name ?? s.provider}${s.model ? ', ' + s.model.split('/').at(-1) : ''}`

  // The book just added, to start from once setup is done.
  let first = $state<FullBook | null>(null)
  async function added(b: Book) {
    // Of many, the first is the one to start with. The rest come in meanwhile.
    if (first && step !== 'book') return
    await loadBooks().catch(oops)
    first = await get<FullBook>(`/books/${b.id}`).catch(() => null)
    if (first && wants.voice) prepare(first, first.position)
    if (step === 'book') next('book')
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

  const length = (b: FullBook) => duration(b.format === 'audio' ? (b.blocks / 60) * WPM : b.words)

  async function finish() {
    await set({ onboarded: 'yes' }).catch(oops)
    await loadBooks().catch(oops)
  }
</script>

{#if step === 'story'}
  <Story done={() => (step = 'ways')} />
{/if}
<div class="on" hidden={step === 'story'}>
  <div class="glow"><Gradient pal={MOBY} setup /></div>
  <!-- Once there is a book to start on, the light turns into that book's own. -->
  {#if step === 'ready' && first}<div class="glow" transition:fade={{ duration: 1200, easing: cubicInOut }}><Gradient pal={paletteOf(first)} seed={first.id} book={first} dim={0.6} /></div>{/if}
  <div class="body">
    {#if step !== 'story'}
      <nav aria-label="Setup">
        <button aria-label="Back" disabled={step !== 'ready' && at < 1} onclick={() => (step = step === 'ready' ? order[order.length - 1] : order[at - 1])}><ChevronLeft size={22} /></button>
        <div class="steps">{#each order as id, i (id)}<button aria-label="Step {i + 1} of {order.length}" aria-current={id === step ? 'step' : undefined} disabled={!reached.includes(id)} onclick={() => (step = id)}><i class:done={step === 'ready' || i <= at}></i></button>{/each}</div>
        <button aria-label="Forward" disabled={!ahead || !reached.includes(ahead)} onclick={() => ahead && (step = ahead)}><ChevronRight size={22} /></button>
      </nav>
    {/if}
    {#if step === 'ways'}
      <section class="in halves">
        <header>
          <h1 class="disp">How do you want your books?</h1>
          <p class="sub">You can change this later in Settings.</p>
        </header>
        <div class="stack">
          {#each ways as [id, title, line, Icon] (id)}
            <button class="row" onclick={() => pick(id)}>
              <Icon size={22} />
              <span class="grow"><strong>{title}</strong><span class="sub">{line}</span></span>
              {#if picked === id}<Check size={20} />{:else}<ArrowRight size={20} />{/if}
            </button>
          {/each}
        </div>
      </section>
    {:else if step === 'goal'}
      <section class="in halves">
        <header>
          <h1 class="disp">Set a daily goal</h1>
          <p class="sub">Reach it and the day counts in your reading days. Keep going for as long as you like. You can change it later in Settings.</p>
        </header>
        <div class="stack">
          <div class="goal">
            <p class="disp"><strong>{goal}</strong> <span>minutes a day</span></p>
            <input type="range" min="0" max={GOALS.length - 1} step="1" bind:value={notch} aria-label="Daily goal" aria-valuetext="{goal} minutes a day" style="--at:{(notch / (GOALS.length - 1)) * 100}%" />
            <p class="sub">A 300-page book in about {pace(goal)}</p>
          </div>
          <button class="btn" onclick={() => aim(goal)}>Set my goal</button>
          <button class="btn g" onclick={() => next('goal')}>Not now</button>
        </div>
      </section>
    {:else if step === 'voice'}
      <section class="in halves">
        <header>
          <h1 class="disp">Get the voice</h1>
          {#if installed}<p class="sub">The voice is downloaded and ready to read.</p>{:else if voices?.builtinProblem}<p class="sub">{voices.builtinProblem}</p>{:else}<p class="sub">A voice that runs on {computer() ? `this ${place()}` : 'your server'}, free and private. It is a download of {host?.needed ? `about ${host.needed} MB` : 'about 130 MB'}, once. You can remove it in Settings.</p>{#if host}<Fit on={host} what="voice" />{/if}{/if}
        </header>
        <div class="stack">
        {#if installed}
          <button class="btn" onclick={() => next('voice')}>Continue</button>
        {:else if voices?.builtinProblem}
          <button class="btn" onclick={useService}>Use a voice service</button>
          <button class="btn g" onclick={() => next('voice')}>Not now</button>
        {:else}
          {#if downloading}
            <Progress {amount} label="Downloading" />
            <button class="btn g" onclick={() => next('voice')}>Continue while it downloads</button>
          {:else if host?.voice === 'not'}
            <button class="btn" onclick={useService}>Use a voice service</button>
            <button class="btn g" onclick={download}>Download anyway</button>
            <button class="btn g" onclick={() => next('voice')}>Not now</button>
          {:else}
            <button class="btn" onclick={download}>Download</button>
            <button class="btn g" onclick={useService}>Use a voice service instead</button>
            <button class="btn g" onclick={() => next('voice')}>Not now</button>
          {/if}
        {/if}
        </div>
      </section>
    {:else if step === 'model'}
      <section class="in halves">
        <header>
        <h1 class="disp">{#if !wants.chat}Add a service for the voice{:else if wants.voice}Choose your models{:else}Add a model for chat{/if}</h1>
        <p class="sub">Pick a service and paste its key. Free ones may train on what you send.</p>
        <div class="now">
          {#if wants.chat}<p><span>Chat</span><strong class:none={!services.chat}>{named(services.chat) ?? 'Not set up'}</strong></p>{/if}
          {#if wants.voice}<p><span>Voice</span><strong class:none={!services.voice && !installed}>{named(services.voice) ?? (installed ? 'Built-in, free' : downloading ? 'Built-in, downloading' : 'Not set up')}</strong></p>{/if}
        </div>
        </header>
        <div class="stack">
        {#if wants.chat && !services.chat}<LocalModels quiet bind:found used={() => refresh().catch(oops)} />{/if}
        <div class="providers">
          {#each shown as p (p.id)}
            <button class="row" transition:slide={{ duration: 220 }} onclick={() => add(p)}>
              <ProviderIcon id={p.id} />
              <span class="grow"><strong>{p.name}</strong><span class="sub">{jobs(p)}</span></span>
              {#if PLANS[p.plan]}<span class="tag">{PLANS[p.plan]}</span>{/if}
              {#if uses(p).length}<Check size={18} />{:else}<ArrowRight size={18} />{/if}
            </button>
          {/each}
          {#if offered.length > shown.length || all}<button class="row more" aria-expanded={all} onclick={() => (all = !all)}><span class="grow">{all ? 'Fewer services' : 'More services'}</span><span class="turned" class:all><ChevronDown size={18} /></span></button>{/if}
        </div>
        {#if (!wants.chat || services.chat) && (!elsewhere || services.voice || installed)}
          <button class="btn" onclick={() => next('model')}>Continue</button>
        {:else}
          <button class="btn g" onclick={() => next('model')}>Not now</button>
        {/if}
        </div>
      </section>
    {:else if step === 'book'}
      <section class="in halves">
        <header>
          <h1 class="disp">Add your first book</h1>
          <p class="sub">{first ? `${first.title} is in your library.` : 'EPUB, PDF or an audiobook.'}</p>
        </header>
        <div class="stack">
          {#if first}<button class="btn" onclick={() => next('book')}>Continue</button>{/if}
          <AddBook done={added}>{#snippet children(pick, busy, status)}<button class="btn" class:g={!!first} onclick={pick} disabled={busy}>{busy ? status : first ? 'Add another' : 'Choose a file'}</button>{/snippet}</AddBook>
          {#if !first}<button class="btn g" onclick={() => next('book')}>Later</button>{/if}
        </div>
      </section>
    {:else if step === 'ready' && first}
      <section class="in halves">
        <header>
          <h1 class="disp">Where do you want to start?</h1>
          <p class="sub">{first.title} is ready. {first.chapters.length} {first.chapters.length === 1 ? 'chapter' : 'chapters'}, about {length(first)}.</p>
        </header>
        <div class="stack">
          <div class="cover"><Cover book={first} width={130} /></div>
          {#if wants.voice || first.format === 'audio'}<button class="btn" onclick={() => start('listen')}>{first.format === 'audio' ? 'Listen' : 'Read to me'}</button>{:else}<button class="btn" onclick={() => start('read')}>Start reading</button>{/if}
          {#if wants.chat && first.format !== 'audio'}<button class="btn g" onclick={() => start('ask')}>Ask a question</button>{/if}
        </div>
      </section>
    {:else if step === 'phone'}
      <section class="in"><PhoneAccess done={ready} /></section>
    {/if}
  </div>
</div>
{#if adding}
  <ServiceSheet quiet {providers} {services} kind={adding.kind} start={adding.id} close={() => (adding = null)} saved={() => refresh().catch(oops)} />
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
  .on[hidden] {
    display: none;
  }
  nav {
    display: flex;
    align-items: center;
    gap: 6px;
    margin: 4px -12px 0;
    width: calc(100% + 24px);
    max-width: 424px;
    align-self: center;
  }
  nav > button {
    width: 44px;
    height: 44px;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: opacity 0.2s;
  }
  nav > button:disabled {
    opacity: 0.22;
  }
  .steps {
    display: flex;
    flex: 1;
  }
  .steps button {
    flex: 1;
    padding: 20px 2.5px;
  }
  .steps button:disabled {
    opacity: 1;
  }
  .steps i {
    display: block;
    height: 2px;
    background: rgba(255, 255, 255, 0.22);
    transition: background 0.3s;
  }
  .steps i.done {
    background: #fff;
  }
  .now p {
    display: flex;
    gap: 14px;
    padding: 5px 0;
    font-size: var(--t-label);
  }
  .now span {
    width: 48px;
    color: rgba(255, 255, 255, 0.66);
  }
  .now strong {
    font-weight: 500;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .now .none {
    font-weight: 400;
    color: rgba(255, 255, 255, 0.66);
  }
  .goal {
    text-align: center;
  }
  .goal .disp {
    display: flex;
    flex-direction: column;
    align-items: center;
  }
  .goal strong {
    font-size: var(--t-number);
    line-height: 0.95;
    letter-spacing: -0.06em;
    font-variant-numeric: tabular-nums;
  }
  .goal .disp span {
    font-size: var(--t-large);
    font-weight: 600;
    letter-spacing: -0.01em;
  }
  .goal input {
    width: 100%;
    margin: 18px 0 6px;
    appearance: none;
    height: 44px;
    background: linear-gradient(90deg, #fe8a60, #ffbe9e var(--at), rgba(255, 255, 255, 0.18) var(--at)) center / 100% 6px no-repeat;
  }
  .goal input::-webkit-slider-thumb {
    appearance: none;
    width: 28px;
    height: 28px;
    border-radius: 14px;
    background: #fff;
  }
  .goal input::-moz-range-thumb {
    width: 28px;
    height: 28px;
    border: 0;
    border-radius: 14px;
    background: #fff;
  }
  section {
    margin-top: auto;
    padding-bottom: 8px;
  }
  /* In a window the questions sit in its middle; on a phone, under the thumb. */
  @media (min-width: 700px) {
    .body {
      max-width: 480px;
    }
    section {
      margin-bottom: auto;
    }
  }
  @media (min-width: 900px) {
    .body {
      max-width: 1120px;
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
  .providers .row {
    min-height: 56px;
    padding: 6px 0;
  }
  .more {
    color: rgba(255, 255, 255, 0.66);
  }
  .turned {
    transition: transform 0.22s var(--ease-out);
  }
  .turned.all {
    transform: rotate(180deg);
  }
  .cover {
    display: flex;
    justify-content: center;
    margin-bottom: 8px;
  }
</style>
