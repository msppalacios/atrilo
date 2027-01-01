<script lang="ts">
  import { ArrowRight, ChevronLeft, Share2, Shuffle, Quote } from '@lucide/svelte'
  import { del, get, post } from '../lib/api'
  import { app, loadBooks } from '../lib/app.svelte'
  import { back, go } from '../lib/router.svelte'
  import { keep, last } from '../lib/seen'
  import { calm, enter, leave } from '../lib/motion'
  import { oops, say } from '../lib/toast.svelte'
  import type { Kept, Sent } from '../lib/types'
  import Cover from '../ui/Cover.svelte'
  import KeptList from '../ui/KeptList.svelte'
  import Me from '../ui/Me.svelte'
  import ShareCard from '../ui/ShareCard.svelte'
  import Shelf from '../ui/Shelf.svelte'
  import Stage from '../ui/Stage.svelte'
  import Words from '../ui/Words.svelte'
  import TabBar from '../ui/TabBar.svelte'

  // Everything kept, by book. With id, what was kept in that one.
  let { id = 0 }: { id?: number } = $props()
  let kept = $state(last<Kept[]>('/kept'))
  let query = $state('')
  const reload = () => get<Kept[]>('/kept').then((k) => (kept = keep('/kept', k))).catch(oops)
  reload()
  if (!app.books) loadBooks().catch(oops)

  // Lines other people here sent over.
  let sent = $state<Sent[]>([])
  const loadSent = () => get<Sent[]>('/sent').then((s) => (sent = s)).catch(oops)
  loadSent()
  const want = (s: Sent) => post(`/sent/${s.id}/want`).then(() => say('On Want to read, unless you have it already.'), oops)
  const drop = (s: Sent) => del(`/sent/${s.id}`).then(loadSent, oops)

  const has = (text: string) => text.toLowerCase().includes(query.trim().toLowerCase())
  let found = $derived(query.trim() ? (kept ?? []).filter((k) => has(`${k.text} ${k.note} ${k.question ?? ''} ${k.title} ${k.author}`)) : [])
  let one = $derived((kept ?? []).filter((k) => k.book === id))

  // The book kept from last comes first.
  let shelf = $derived.by(() => {
    const out = new Map<number, { id: number; title: string; author: string; underline: number; echo: number; bookmark: number; line: string }>()
    for (const k of (kept ?? []).toSorted((a, b) => b.created - a.created)) {
      const b = out.get(k.book) ?? { id: k.book, title: k.title, author: k.author, underline: 0, echo: 0, bookmark: 0, line: k.text }
      b[k.kind]++
      out.set(k.book, b)
    }
    return [...out.values()]
  })
  const count = (n: number, one: string, many: string) => (n ? [`${n} ${n === 1 ? one : many}`] : [])
  const tell = (b: Pick<(typeof shelf)[number], 'underline' | 'echo' | 'bookmark'>) => [...count(b.underline, 'highlight', 'highlights'), ...count(b.bookmark, 'bookmark', 'bookmarks'), ...count(b.echo, 'echo', 'echoes')].join(', ')
  const bookOf = (id: number) => app.books?.find((b) => b.id === id)

  // One kept line at a time is said again, large, in its book's light: the last one
  // kept, then any other, another every so often while nobody is busy with it.
  let sayable = $derived((kept ?? []).filter((k) => k.kind !== 'bookmark' && k.text.length > 12 && k.text.length < 260))
  let said = $state<Kept | null>(null)
  let busy = $state(false)
  let sharing = $state<Kept | null>(null)
  let now = $derived(said && sayable.some((k) => k.kind === said!.kind && k.id === said!.id) ? said : (sayable.toSorted((a, b) => b.created - a.created)[0] ?? null))
  let past: string[] = []
  function another(from = sayable) {
    const tag = (k: Kept) => k.kind + k.id
    if (now) past = [...past, tag(now)].slice(-Math.ceil(from.length * 0.6))
    const next = from.filter((k) => !past.includes(tag(k)) && k !== now)
    if (next.length) said = next[Math.floor(Math.random() * next.length)]
    turned++
  }
  let turned = $state(0)
  $effect(() => {
    void turned
    if (id || busy || sharing || calm() || sayable.length < 2) return
    const wait = setInterval(() => !document.hidden && scrollY < 200 && another(), 13000)
    return () => clearInterval(wait)
  })
  const point = (book: number) => {
    if (now?.book === book) return
    const k = sayable.filter((k) => k.book === book).toSorted((a, b) => b.created - a.created)[0]
    if (k) (said = k), turned++
  }
  let line = $state<HTMLElement>()
  const visit = (k: Kept) => (k.kind === 'echo' ? go(`/book/${k.book}/chat`) : go(`/book/${k.book}#${k.short ? 's' : ''}${k.block}`))
  let whole = $derived(tell({ underline: one.filter((k) => k.kind === 'underline').length, echo: one.filter((k) => k.kind === 'echo').length, bookmark: one.filter((k) => k.kind === 'bookmark').length }))
</script>

<main in:enter|global out:leave|global>
  {#if id}
    <Stage book={bookOf(id)} low>
      <div class="head"><button class="rnd gl" aria-label="Everything kept" onclick={() => back('/kept')}><ChevronLeft size={22} /></button><Me /></div>
      {#if one.length}
        <div class="book">
          {#if bookOf(id)}<Cover book={bookOf(id)!} width={150} />{/if}
          <div>
            <h1 class="disp" class:long={one[0].title.length > 24}>{one[0].title}</h1>
            <p>{one[0].author}</p>
            <p class="mut">{whole}</p>
            <button class="btn s" onclick={() => go(`/book/${id}`)}>Open the book</button>
          </div>
        </div>
      {/if}
    </Stage>
    <div class="body">{#if kept}<KeptList kept={one} books={app.books ?? []} changed={reload} {query} wide />{/if}</div>
  {:else}
    {#if now && !query.trim()}
      <Stage book={bookOf(now.book)} low>
        <div class="head"><h1 class="disp title">Kept</h1><Me /></div>
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="saying" onpointerenter={(e) => (busy = e.pointerType === 'mouse')} onpointerleave={() => (busy = false)} onfocusin={() => (busy = true)} onfocusout={() => (busy = false)}>
          <button class="lit line" class:some={now.text.length > 90} class:much={now.text.length > 170} onclick={() => visit(now)} bind:this={line}><Words text={now.text} /></button>
          <div class="whose">
            {#key now.book}<span class="mini">{#if bookOf(now.book)}<Cover book={bookOf(now.book)!} width={44} />{/if}</span>{/key}
            <span class="grow"><strong>{now.title}</strong><small class="mut">{now.kind === 'echo' ? 'From your chat, answered by AI' : now.author}</small></span>
            <button class="rnd gl" aria-label="Share" title="Share" onclick={() => (sharing = now)}><Share2 size={19} /></button>
            {#if sayable.length > 1}<button class="rnd gl" aria-label="Another line" title="Another line" onclick={() => another()}><Shuffle size={19} /></button>{/if}
            <button class="rnd gl" aria-label={now.kind === 'echo' ? 'Go to the chat' : 'Go to the page'} title={now.kind === 'echo' ? 'Go to the chat' : 'Go to the page'} onclick={() => visit(now)}><ArrowRight size={20} /></button>
          </div>
        </div>
      </Stage>
    {:else}
      <div class="head plainhead"><h1 class="disp title">Kept</h1><Me /></div>
    {/if}
    <div class="body">
      {#if query.trim()}
        {#if found.length}<KeptList kept={found} books={app.books ?? []} changed={reload} all wide />{:else}<p class="empty">Nothing you kept says that.</p>{/if}
      {:else}
        {#if sent.length}
          <section>
            <h2 class="mut">Sent to you</h2>
            {#each sent as s (s.id)}
              <article class="in">
                <p class="lit">{s.text}</p>
                <p class="mut from">{s.from}: {s.title}{s.author ? `, ${s.author}` : ''}{s.kind === 'echo' ? ', answered by AI' : s.short ? ', shortened by AI' : ''}</p>
                <div>
                  <button class="btn g s" onclick={() => want(s)}>Want to read</button>
                  <button class="mut" onclick={() => drop(s)}>Remove</button>
                </div>
              </article>
            {/each}
          </section>
        {/if}
        <Shelf items={shelf.map((b) => ({ id: b.id, title: b.title, about: tell(b), line: b.line }))} books={app.books ?? []} open={(id) => go(`/kept/${id}`)} {point} />
        {#if kept && !shelf.length && !sent.length}
          <div class="none">
            <span><Quote size={30} /></span>
            <h2 class="disp">Nothing kept yet</h2>
            <p class="mut">Highlights, bookmarks and saved answers land here.</p>
          </div>
        {/if}
      {/if}
    </div>
  {/if}
</main>
{#if sharing}<ShareCard kept={sharing} from={line ? [line] : []} book={bookOf(sharing.book)} close={() => (sharing = null)} />{/if}
<TabBar on="/kept" bind:query />

<style>
  /* In the middle of the screen, whatever stands above and below. */
  .none {
    position: fixed;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 12px;
    padding: 0 40px;
    text-align: center;
    pointer-events: none;
  }
  .none span {
    display: grid;
    place-items: center;
    width: 76px;
    height: 76px;
    margin-bottom: 8px;
    border-radius: 38px;
    background: var(--gl);
  }
  .none h2 {
    padding: 0;
    border: 0;
    font-size: var(--t-title);
    font-weight: 600;
    color: var(--fg);
  }
  .none p {
    max-width: 300px;
    font-size: var(--t-text);
  }
  main {
    padding-bottom: calc(var(--bot) + 110px);
  }
  .plainhead {
    padding: var(--top) 20px 0;
  }
  .body {
    padding: 34px 20px 0;
  }
  /* The same height for a short line and a long one, so what is under it never moves. */
  .line {
    display: flex;
    align-items: center;
    width: 100%;
    height: clamp(120px, 11vw, 168px);
    text-align: left;
    font-size: var(--t-quote);
    line-height: 1.16;
    letter-spacing: -0.025em;
    text-wrap: balance;
  }
  .line :global(.words) {
    max-width: 22em;
  }
  .line.some {
    font-size: clamp(22px, 2.5vw, 36px);
    line-height: 1.2;
  }
  .line.much {
    font-size: clamp(18px, 2vw, 28px);
    line-height: 1.28;
  }
  .line.much :global(.words) {
    max-width: 34em;
  }
  .whose {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-top: 14px;
  }
  .whose .grow {
    min-width: 0;
    flex: 1;
  }
  .mini {
    display: flex;
    margin-right: 4px;
  }
  .whose .rnd {
    color: var(--fg);
  }
  .whose :is(strong, small) {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .whose strong {
    font-weight: 600;
  }
  .whose small {
    font-size: var(--t-small);
    margin-top: 2px;
  }
  .book {
    display: flex;
    align-items: center;
    gap: 22px;
    padding: 14px 0 12px;
  }
  .book > :global(:is(img, span)) {
    box-shadow: 0 34px 64px -16px rgba(0, 0, 0, 0.7);
  }
  .book h1 {
    font-size: var(--t-hero);
    line-height: 1;
  }
  .book h1.long {
    font-size: var(--t-long);
  }
  .book p {
    margin-top: 10px;
  }
  .book p + p {
    margin-top: 4px;
  }
  .book .btn {
    margin-top: 20px;
  }
  @media (min-width: 900px) {
    main {
      padding-bottom: 80px;
    }
    .plainhead {
      padding: var(--row) 56px 0;
    }
    .body {
      padding: 48px 56px 0;
    }
    .whose strong {
      font-size: var(--t-text);
    }
    .whose .grow {
      flex: 0 1 auto;
      margin-right: 22px;
    }
    .book {
      gap: 44px;
      padding: 40px 0 10px;
    }
    .book p {
      font-size: var(--t-large);
    }
  }
  @media (max-width: 899px) {
    .line {
      height: 176px;
    }
    .book > :global(:is(img, span)) {
      width: 104px !important;
    }
  }
  section {
    margin-bottom: 40px;
  }
  h2 {
    font-size: var(--t-small);
    font-weight: 500;
  }
  article {
    padding: 16px 0;
    border-bottom: 1px solid var(--line);
  }
  article .lit {
    font-size: var(--t-large);
    line-height: 30px;
  }
  .from {
    font-size: var(--t-small);
    margin-top: 10px;
  }
  article div {
    display: flex;
    gap: 18px;
    margin-top: 12px;
  }
</style>
