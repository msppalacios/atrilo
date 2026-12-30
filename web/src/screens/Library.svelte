<script lang="ts">
  import { Play, Plus, Search, X } from '@lucide/svelte'
  import { del, get, patch } from '../lib/api'
  import { app, loadBooks } from '../lib/app.svelte'
  import { left, paletteOf, progress } from '../lib/format'
  import { play } from '../lib/player.svelte'
  import { go } from '../lib/router.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Book, FullBook } from '../lib/types'
  import AddBook from '../ui/AddBook.svelte'
  import Avatar from '../ui/Avatar.svelte'
  import Cover from '../ui/Cover.svelte'
  import Gradient from '../ui/Gradient.svelte'
  import Sheet from '../ui/Sheet.svelte'
  import TabBar from '../ui/TabBar.svelte'
  import Toggle from '../ui/Toggle.svelte'

  let searching = $state(false)
  let query = $state('')
  let shelf = $state<'all' | 'reading' | 'want' | 'finished'>('all')
  let editing = $state<Book | null>(null)
  let sure = $state(false)
  let days = $state<string[]>([])

  loadBooks().catch(oops)
  get<string[]>('/days').then((d) => (days = d)).catch(() => {})

  // An audiobook put together with its book is reached from that book.
  let books = $derived((app.books ?? []).filter((b) => !b.of))
  let current = $derived(books.find((b) => b.opened > 0 && b.shelf === 'reading') ?? books[0])
  let shown = $derived(
    books.filter((b) => {
      if (query) return (b.title + ' ' + b.author).toLowerCase().includes(query.toLowerCase())
      if (shelf !== 'all') return b.shelf === shelf
      return b.id !== current?.id
    }),
  )
  let shelves = $derived(
    ([['reading', 'Reading'], ['want', 'Want to read'], ['finished', 'Finished']] as const).filter(([id]) => books.some((b) => b.shelf === id)),
  )
  // The last two weeks, oldest first.
  let week = $derived(
    Array.from({ length: 14 }, (_, i) => {
      const d = new Date(Date.now() - (13 - i) * 86400000)
      const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
      return days.includes(key)
    }),
  )

  const chapterOf = (b: Book) => (b.position === 0 ? 'New' : `${Math.round(progress(b) * 100)}%, ${left(b)}`)

  async function listen(b: Book) {
    try {
      const full = await get<FullBook>(`/books/${b.id}`)
      play(full, full.position)
      go(`/book/${b.id}`)
    } catch (e) {
      oops(e)
    }
  }

  async function save() {
    const b = editing
    if (!b) return
    await patch(`/books/${b.id}`, { title: b.title, author: b.author, shelf: b.shelf, fiction: b.fiction }).catch(oops)
    editing = null
    await loadBooks().catch(oops)
  }

  async function apart() {
    if (!editing) return
    await del(`/books/${editing.id}/recording`).catch(oops)
    editing = null
    await loadBooks().catch(oops)
  }

  async function remove() {
    if (!editing) return
    await del(`/books/${editing.id}`).catch(oops)
    editing = null
    await loadBooks().catch(oops)
  }

  // A long press or right click opens a book's details.
  function hold(node: HTMLElement, book: Book) {
    let timer: ReturnType<typeof setTimeout>
    let held = false
    const open = () => {
      held = true
      editing = { ...book }
      sure = false
    }
    node.addEventListener('pointerdown', () => ((held = false), (timer = setTimeout(open, 500))))
    for (const e of ['pointerup', 'pointerleave', 'pointercancel']) node.addEventListener(e, () => clearTimeout(timer))
    node.addEventListener('contextmenu', (e) => (e.preventDefault(), clearTimeout(timer), open()))
    node.addEventListener('click', () => !held && go(`/book/${book.id}`))
  }
</script>

<main>
  <header class:empty={!current}>
    {#if current}<Gradient pal={paletteOf(current)} seed={current.id} />{/if}
    <div class="inner">
      <div class="head">
        <h1 class="disp title">Library</h1>
        <div class="buttons">
          <AddBook done={() => loadBooks().catch(oops)}>
            {#snippet children(pick, busy, status)}<button class="rnd gl" aria-label={busy ? status : 'Add a book'} title={busy ? status : undefined} onclick={pick} disabled={busy}>{#if busy}<small>{status.match(/\d+%/)?.[0] ?? '…'}</small>{:else}<Plus size={22} />{/if}</button>{/snippet}
          </AddBook>
          <button aria-label="Settings" onclick={() => go('/settings')}><Avatar name={app.user!.name} /></button>
        </div>
      </div>
      {#if searching}
        <div class="search gl in">
          <Search size={19} />
          <!-- svelte-ignore a11y_autofocus -->
          <input bind:value={query} placeholder="Title or author" aria-label="Search your books" autofocus />
          <button aria-label="Close search" onclick={() => ((searching = false), (query = ''))}><X size={19} /></button>
        </div>
      {:else if current}
        {#key current.id}
          <div class="now in">
            <button class="art" onclick={() => go(`/book/${current.id}`)} aria-label="Open {current.title}"><Cover book={current} width={118} /></button>
            <div class="about">
              <h2 class="disp" class:long={current.title.length > 17} class:longer={current.title.length > 30}>{current.title}</h2>
              <p>{current.author}</p>
              <div class="actions">
                {#if current.format === 'audio' || (app.settings.talking !== 'chat' && app.settings.talking !== 'neither')}
                  <button class="rnd play" aria-label="Listen" onclick={() => listen(current)}><Play size={18} fill="currentColor" /></button>
                {/if}
                <button class="read" onclick={() => go(`/book/${current.id}`)}>{current.format === 'audio' ? 'Open' : 'Read'}</button>
              </div>
            </div>
          </div>
          <div class="at">
            <div class="bar"><i style="width:{progress(current) * 100}%"></i></div>
            <span>{chapterOf(current)}</span>
          </div>
        {/key}
      {/if}
    </div>
  </header>

  <div class="inner body">
    {#if app.books && !books.length}
      <div class="first">
        <h2 class="disp">Add your<br />first book</h2>
        <p class="mut">EPUB, PDF or an audiobook.</p>
        <AddBook done={() => loadBooks().catch(oops)}>
          {#snippet children(pick, busy, status)}<button class="btn" onclick={pick} disabled={busy}>{busy ? status : 'Choose a file'}</button>{/snippet}
        </AddBook>
      </div>
    {:else}
      {#if shelves.length > 1 && !query}
        <div class="shelves">
          <button class:on={shelf === 'all'} onclick={() => (shelf = 'all')}>All</button>
          {#each shelves as [id, name] (id)}<button class:on={shelf === id} onclick={() => (shelf = id)}>{name}</button>{/each}
        </div>
      {/if}
      <ul>
        {#each shown as b (b.id)}
          <li class="in">
            <button use:hold={b}>
              <span class="slot"><Cover book={b} width={107} /></span>
              <span class="name">{b.title}</span>
              <span class="mut by">{b.author}</span>
            </button>
          </li>
        {/each}
      </ul>
      {#if query && !shown.length}<p class="empty">No book matches.</p>{/if}
      {#if app.settings.streaks !== 'no' && days.length > 0 && !query}
        <button class="days" onclick={() => go('/days')}>
          <span class="mut">Reading days</span>
          <div role="img" aria-label="{week.filter(Boolean).length} of the last 14 days">{#each week as on, i (i)}<i class:on></i>{/each}</div>
        </button>
      {/if}
    {/if}
  </div>
</main>

{#if editing}
  <Sheet close={() => (editing = null)} title="Details">
    <label class="field"><span>Title</span><input bind:value={editing.title} /></label>
    <label class="field"><span>Author</span><input bind:value={editing.author} /></label>
    <label class="field">
      <span>Shelf</span>
      <select bind:value={editing.shelf}><option value="reading">Reading</option><option value="want">Want to read</option><option value="finished">Finished</option></select>
    </label>
    {#if editing.recording}
      <button class="row" onclick={apart}><span class="grow">Separate the audiobook</span></button>
    {/if}
    {#if editing.format !== 'audio'}
    <div class="row">
      <span class="grow">Fiction<br /><small class="mut">Shortened chapters are for non-fiction.</small></span>
      <Toggle on={editing.fiction} label="Fiction" change={(v) => editing && (editing.fiction = v)} />
    </div>
    {/if}
    <div class="edit">
      <button class="btn" onclick={save}>Save</button>
      <button class="btn g" onclick={() => (sure ? remove() : (sure = true))}>{sure ? 'Remove the book and its notes' : 'Remove'}</button>
    </div>
  </Sheet>
{/if}

<TabBar on="/" action={() => (searching = true)} />

<style>
  main {
    padding-bottom: calc(var(--bot) + 110px);
  }
  header {
    position: relative;
    border-radius: 0 0 40px 40px;
    overflow: hidden;
    padding-bottom: 18px;
  }
  header.empty {
    padding-bottom: 0;
  }
  .inner {
    position: relative;
    max-width: 960px;
    margin: 0 auto;
    padding: 0 20px;
  }
  .head {
    padding-top: var(--top);
    margin-bottom: 18px;
    min-height: calc(var(--top) + 52px);
  }
  .buttons {
    display: flex;
    gap: 8px;
  }
  .now {
    display: flex;
    gap: 20px;
    align-items: center;
    min-height: 177px;
  }
  .art {
    display: flex;
    box-shadow: 0 22px 44px -12px rgba(0, 0, 0, 0.65);
  }
  .about {
    min-width: 0;
  }
  .about h2 {
    font-size: 34px;
    line-height: 1.05;
    overflow-wrap: anywhere;
  }
  .about h2.long {
    font-size: 28px;
  }
  .about h2.longer {
    font-size: 23px;
  }
  .about p {
    margin-top: 8px;
    color: rgba(255, 255, 255, 0.86);
  }
  .actions {
    display: flex;
    gap: 9px;
    margin-top: 18px;
  }
  .play {
    width: 48px;
    height: 48px;
    border-radius: 24px;
    background: #f4f1ec;
    color: #000;
  }
  .read {
    height: 48px;
    padding: 0 22px;
    border-radius: 24px;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.42);
    font-weight: 500;
  }
  .at {
    display: flex;
    align-items: center;
    gap: 14px;
    font-size: 14px;
    color: rgba(255, 255, 255, 0.86);
    margin-top: 20px;
  }
  .bar {
    flex: 1;
    height: 3px;
    border-radius: 2px;
    background: rgba(255, 255, 255, 0.26);
  }
  .bar i {
    display: block;
    height: 100%;
    border-radius: 2px;
    background: #f1efeb;
  }
  .search {
    display: flex;
    align-items: center;
    gap: 10px;
    border-radius: 26px;
    padding: 14px 18px;
  }
  .search input {
    flex: 1;
    min-width: 0;
  }
  .body {
    padding-top: 14px;
  }
  .shelves {
    display: flex;
    gap: 18px;
    margin-bottom: 14px;
    overflow-x: auto;
    font-size: 15px;
    font-weight: 500;
  }
  .shelves button {
    color: var(--mut);
    white-space: nowrap;
    padding: 6px 0;
    transition: color 0.2s;
  }
  .shelves button.on {
    color: var(--fg);
  }
  ul {
    list-style: none;
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 24px 16px;
  }
  li button {
    display: flex;
    flex-direction: column;
    text-align: left;
    width: 100%;
    -webkit-touch-callout: none;
  }
  .slot {
    height: 160px;
    display: flex;
    align-items: flex-end;
    max-width: 100%;
  }
  .slot :global(img),
  .slot :global(span) {
    max-height: 160px;
    max-width: 100%;
  }
  .name {
    font-size: 14.5px;
    font-weight: 500;
    line-height: 1.28;
    margin-top: 11px;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
  .by {
    font-size: 13.5px;
    margin-top: 3px;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .days {
    width: 100%;
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: 34px;
    font-size: 14px;
  }
  .days div {
    display: flex;
    gap: 4px;
    align-items: flex-end;
  }
  .days i {
    width: 8px;
    height: 8px;
    border-radius: 2px;
    background: var(--s2);
  }
  .days i.on {
    height: 22px;
    background: var(--acc);
  }
  .first {
    display: grid;
    gap: 12px;
    padding-top: 30vh;
    max-width: 380px;
  }
  .first h2 {
    font-size: 36px;
  }
  .edit {
    display: grid;
    gap: 10px;
    margin-top: 20px;
  }
  @media (min-width: 900px) {
    .inner {
      max-width: none;
      padding: 0 56px;
    }
    .head {
      padding-top: var(--row);
      min-height: calc(var(--row) + 48px);
    }
    .first {
      margin: 0 auto;
      min-height: calc(100dvh - var(--row) - 160px);
      padding-top: 0;
      align-content: center;
      justify-items: center;
      text-align: center;
    }
    .first .btn {
      width: 380px;
    }
    header .head {
      margin-bottom: 40px;
    }
    .body {
      padding-top: 30px;
    }
    ul {
      grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
    }
    .about h2 {
      font-size: 52px;
    }
    .at {
      max-width: 520px;
    }
  }
</style>
