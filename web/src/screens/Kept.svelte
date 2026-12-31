<script lang="ts">
  import { ChevronLeft, ChevronRight } from '@lucide/svelte'
  import { del, get, post } from '../lib/api'
  import { app, loadBooks } from '../lib/app.svelte'
  import { back, go } from '../lib/router.svelte'
  import { keep, last } from '../lib/seen'
  import { oops, say } from '../lib/toast.svelte'
  import type { Kept, Sent } from '../lib/types'
  import Cover from '../ui/Cover.svelte'
  import KeptList from '../ui/KeptList.svelte'
  import Me from '../ui/Me.svelte'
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
    const out = new Map<number, { id: number; title: string; author: string; underline: number; echo: number; bookmark: number }>()
    for (const k of kept ?? []) {
      const b = out.get(k.book) ?? { id: k.book, title: k.title, author: k.author, underline: 0, echo: 0, bookmark: 0 }
      b[k.kind]++
      out.set(k.book, b)
    }
    return [...out.values()]
  })
  const count = (n: number, one: string, many: string) => (n ? [`${n} ${n === 1 ? one : many}`] : [])
  const tell = (b: (typeof shelf)[number]) => [...count(b.underline, 'highlight', 'highlights'), ...count(b.bookmark, 'bookmark', 'bookmarks'), ...count(b.echo, 'echo', 'echoes')].join(', ')
  const bookOf = (id: number) => app.books?.find((b) => b.id === id)
</script>

<main class="page tabs">
  {#if id}
    <div class="head"><button class="rnd gl" aria-label="Everything kept" onclick={() => back('/kept')}><ChevronLeft size={22} /></button><Me /></div>
    <div class="column">
      {#if one.length}
        <div class="book">
          {#if bookOf(id)}<Cover book={bookOf(id)!} width={64} />{/if}
          <div><h1 class="disp">{one[0].title}</h1><p class="mut">{one[0].author}</p></div>
        </div>
      {/if}
      {#if kept}<KeptList kept={one} books={app.books ?? []} changed={reload} {query} />{/if}
    </div>
  {:else}
  <div class="head"><h1 class="disp title">Kept</h1><Me /></div>
  <div class="column">
  {#if sent.length && !query}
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
  {#if query.trim()}
    {#if found.length}<KeptList kept={found} books={app.books ?? []} changed={reload} all />{:else}<p class="empty">Nothing you kept says that.</p>{/if}
  {:else}
    {#each shelf as b (b.id)}
      <button class="row shelf" onclick={() => go(`/kept/${b.id}`)}>
        {#if bookOf(b.id)}<Cover book={bookOf(b.id)!} width={46} />{/if}
        <span class="grow"><strong>{b.title}</strong><small class="mut">{b.author}</small><small class="mut">{tell(b)}</small></span>
        <ChevronRight size={18} />
      </button>
    {/each}
    {#if kept && !shelf.length}<p class="empty">Lines you highlight, pages you bookmark and answers you keep show up here.</p>{/if}
  {/if}
  </div>
  {/if}
</main>
<TabBar on="/kept" bind:query />

<style>
  .book {
    display: flex;
    align-items: center;
    gap: 18px;
    margin-bottom: 22px;
  }
  .book h1 {
    font-size: 26px;
  }
  .book p {
    margin-top: 6px;
  }
  .shelf {
    min-height: 92px;
    padding: 12px 0;
  }
  strong,
  .shelf small {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  strong {
    font-size: 17px;
    font-weight: 500;
  }
  .shelf small {
    font-size: 14px;
    margin-top: 2px;
  }
  section {
    margin-bottom: 24px;
  }
  h2 {
    font-size: 13.5px;
    font-weight: 500;
  }
  article {
    padding: 16px 0;
    border-bottom: 1px solid var(--line);
  }
  article .lit {
    font-size: 19px;
    line-height: 30px;
  }
  .from {
    font-size: 14px;
    margin-top: 10px;
  }
  article div {
    display: flex;
    gap: 18px;
    margin-top: 12px;
  }
</style>
