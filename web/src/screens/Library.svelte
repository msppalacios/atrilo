<script lang="ts">
  import { untrack } from 'svelte'
  import { Bookmark, ChevronRight, Play, Plus } from '@lucide/svelte'
  import { del, get, patch, put, post } from '../lib/api'
  import { app, loadBooks, wants as uses } from '../lib/app.svelte'
  import { left, paletteOf, progress } from '../lib/format'
  import { play, prepare } from '../lib/player.svelte'
  import { go, swap } from '../lib/router.svelte'
  import { oops } from '../lib/toast.svelte'
  import { flip } from 'svelte/animate'
  import { cubicOut } from 'svelte/easing'
  import { enter, leave } from '../lib/motion'
  import type { Block, Book, FullBook } from '../lib/types'
  import AddBook from '../ui/AddBook.svelte'
  import Avatar from '../ui/Avatar.svelte'
  import Cover from '../ui/Cover.svelte'
  import Gradient from '../ui/Gradient.svelte'
  import Sheet from '../ui/Sheet.svelte'
  import TabBar from '../ui/TabBar.svelte'
  import Pick from '../ui/Pick.svelte'
  import Toggle from '../ui/Toggle.svelte'

  let searching = $state(false)
  let query = $state('')
  // While searching, the book on top makes room for the results. The light behind
  // it stays as it is and is only uncovered less, so it is not drawn again.
  let looking = $state(false)
  let tall = $state<number>()
  const PARTS = '#app > main :is(.hero, .now, .at, .foot, .tabline, .shelves, ul, .empty, .days)'
  async function look(to: boolean) {
    const header = () => document.querySelector<HTMLElement>('#app > main > header')
    const from = header()?.offsetHeight ?? 0
    if (to) tall = from
    await swap(PARTS, () => ((looking = to), scrollTo(0, 0)), () => {
      const h = header()
      h?.animate({ height: [`${from}px`, `${h.offsetHeight}px`] }, { duration: 340, easing: 'cubic-bezier(.32,.72,0,1)' }).finished.then(() => looking || (tall = undefined), () => {})
    })
  }
  $effect(() => {
    const to = searching || !!query
    if (to !== untrack(() => looking)) untrack(() => look(to))
  })
  let shelf = $state<'all' | 'reading' | 'want' | 'finished'>('all')
  let editing = $state<Book | null>(null)
  let sure = $state(false)
  let days = $state<string[]>([])

  // Titles kept for later that there is no file for yet.
  type Want = { id: number; title: string; author: string; source: string }
  let wants = $state<Want[]>([])
  let adding = $state<{ title: string; author: string } | null>(null)
  let wanted = $state<Want | null>(null)
  const loadWants = () => get<Want[]>('/wants').then((w) => (wants = w)).catch(oops)

  // Adding a book can take its title off that list.
  const added = () => loadWants()

  async function keepWant() {
    if (!adding) return
    try {
      await post('/wants', adding)
      adding = null
      await loadWants()
    } catch (e) {
      oops(e)
    }
  }

  async function dropWant() {
    if (!wanted) return
    await del(`/wants/${wanted.id}`).catch(oops)
    wanted = null
    await loadWants()
  }

  loadBooks().catch(oops)
  loadWants()
  get<string[]>('/days').then((d) => (days = d)).catch(() => {})

  // An audiobook put together with its book is reached from that book.
  let books = $derived((app.books ?? []).filter((b) => !b.of))
  let current = $derived(books.find((b) => b.opened > 0 && b.shelf === 'reading') ?? books[0])
  let shown = $derived(
    books.filter((b) => {
      if (looking) return (b.title + ' ' + b.author).toLowerCase().includes(query.toLowerCase())
      if (shelf !== 'all') return b.shelf === shelf
      return b.id !== current?.id
    }),
  )
  // Want to read is always there: it is where a title without a file is added.
  let shelves = $derived(
    ([['reading', 'Reading'], ['want', 'Want to read'], ['finished', 'Finished']] as const).filter(([id]) => id === 'want' || books.some((b) => b.shelf === id)),
  )
  // The last two weeks, oldest first.
  let week = $derived(
    Array.from({ length: 14 }, (_, i) => {
      const d = new Date(Date.now() - (13 - i) * 86400000)
      const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
      return days.includes(key)
    }),
  )

  // A window has its own layout: shelves as tabs beside the reading days, and
  // a whole page for the only book.
  const windowed = matchMedia('(min-width: 900px)')
  let wide = $state(windowed.matches)
  $effect(() => {
    const change = () => (wide = windowed.matches)
    windowed.addEventListener('change', change)
    return () => windowed.removeEventListener('change', change)
  })
  const TABS = [['reading', 'Reading'], ['want', 'Want to read'], ['finished', 'Finished']] as const
  let tab = $state<'reading' | 'want' | 'finished'>('reading')
  let rest = $derived(books.filter((b) => b.id !== current?.id))
  let grid = $derived(looking ? shown : rest.filter((b) => b.shelf === tab))
  let alone = $derived(books.length === 1 && !wants.length && !looking)

  // Days in a row, counting back from today, or from yesterday if today has none yet.
  let streak = $derived.by(() => {
    const kept = week.toReversed()
    if (!kept[0]) kept.shift()
    const end = kept.indexOf(false)
    return end < 0 ? kept.length : end
  })
  let talks = $derived(app.settings.talking !== 'chat' && app.settings.talking !== 'neither')

  // The only book's page quotes it from where the reader is.
  let quote = $state('')
  $effect(() => {
    const b = current
    quote = ''
    if (!alone || !b || b.format === 'audio') return
    get<FullBook>(`/books/${b.id}`)
      .then(async (full) => {
        const chapter = full.chapters.findLast((c) => c.first <= b.position) ?? full.chapters[0]
        const blocks = await get<Block[]>(`/books/${b.id}/chapters/${chapter.n}`)
        const text = blocks.find((x) => x.kind === 'p' && x.n >= b.position && x.text.length > 40)?.text ?? ''
        quote = text.length > 180 ? text.slice(0, text.lastIndexOf(' ', 180)) + '…' : text
      })
      .catch(() => {})
  })

  const chapterOf = (b: Book) => (b.position === 0 ? 'New' : `${Math.round(progress(b) * 100)}%, ${left(b)}`)

  // The book on top is the one whose play button is right there.
  $effect(() => {
    if (uses.voice && current?.opened) prepare(current, current.position, 800)
  })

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

  let pick = $state<HTMLInputElement>()

  async function detailsChanged(id: number) {
    app.covers[id] = Date.now()
    editing = null
    await loadBooks().catch(oops)
  }

  async function newCover() {
    const file = pick?.files?.[0]
    const id = editing?.id
    if (file && id) await put(`/books/${id}/cover`, file).then(() => detailsChanged(id), oops)
  }

  async function restore() {
    const id = editing?.id
    if (id) await post(`/books/${id}/original`).then(() => detailsChanged(id), oops)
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
    // The list is loaded again after a change, and the same button then stands for the new copy.
    return { update: (b: Book) => (book = b) }
  }
</script>

{#snippet add()}
  <AddBook done={added}>
    {#snippet children(pick)}<button class="rnd gl" aria-label="Add a book" title="Add books" onclick={pick}><Plus size={22} /></button>{/snippet}
  </AddBook>
{/snippet}

{#snippet later(high: number)}
  {#each wants as w (w.id)}
    <li class="in">
      <button onclick={() => (wanted = w)}>
        <span class="slot"><span class="blank" style="height:{high}px"></span></span>
        <span class="name">{w.title}</span>
        <span class="mut by">{w.source || w.author || 'Not in your library yet'}</span>
      </button>
    </li>
  {/each}
  <li class="in">
    <button onclick={() => (adding = { title: '', author: '' })}>
      <span class="slot"><span class="blank" style="height:{high}px"><Plus size={24} /></span></span>
      <span class="name">Add a title</span>
      <span class="mut by">No file needed</span>
    </button>
  </li>
{/snippet}

{#snippet reading()}
  {#if app.settings.streaks !== 'no' && days.length > 0}
    <button class="streak" onclick={() => go('/days')}>
      <span><strong>{streak > 1 ? `${streak} days in a row` : 'Reading days'}</strong><small class="mut">{streak > 1 ? 'Reading days' : 'The last two weeks'}</small></span>
      <span class="ticks" role="img" aria-label="{week.filter(Boolean).length} of the last 14 days">{#each week as on, i (i)}<i class:on></i>{/each}</span>
      <ChevronRight size={18} />
    </button>
  {/if}
{/snippet}

{#if (wide || alone) && app.books && books.length && current}
  <main class="desk" class:alone in:enter|global out:leave|global>
    <header>
      <!-- One book: the light is the whole screen, on a phone too. More: it is a card. -->
      {#key current.id}<Gradient pal={paletteOf(current)} seed={current.id} book={current} {tall} />{/key}
      <div class="inner top">
        <div class="head">
          <h1 class="disp title">Library</h1>
          <div class="buttons">
            {@render add()}
            <button aria-label="Settings" onclick={() => go('/settings')}><Avatar name={app.user!.name} person={app.user!} /></button>
          </div>
        </div>
        {#if !looking}
          {#key current.id}
            <div class="hero in">
              <button class="art" style:border-radius="{(alone ? 300 : 184) * 0.045}px" use:hold={current} aria-label="Open {current.title}"><Cover book={current} width={alone ? 300 : 184} /></button>
              <div class="about">
                <h2 class="disp" class:long={current.title.length > 24}>{current.title}</h2>
                <p>{current.author}</p>
                {#if alone && quote}<p class="quote lit">“{quote}”</p>{/if}
                <div class="actions">
                  {#if current.format === 'audio' || talks}
                    <button class="rnd play" aria-label="Listen" onclick={() => listen(current)}><Play size={22} fill="currentColor" /></button>
                  {/if}
                  <button class="read" onclick={() => go(`/book/${current.id}`)}>{current.format === 'audio' ? 'Open' : current.position ? 'Keep reading' : 'Read'}</button>
                  <div class="at">
                    <span>{chapterOf(current)}</span>
                    <div class="bar"><i style="width:{progress(current) * 100}%"></i></div>
                  </div>
                </div>
              </div>
            </div>
          {/key}
        {/if}
      </div>
      {#if alone}
        <div class="inner">
          <div class="foot">
            <AddBook done={added}>
              {#snippet children(pick)}
                <button class="another" onclick={pick}>
                  <span class="plus"><Plus size={24} /></span>
                  <span><strong>Add books</strong><small class="mut">EPUB, PDF or audiobook.</small></span>
                </button>
              {/snippet}
            </AddBook>
            <button class="another" onclick={() => (adding = { title: '', author: '' })}>
              <span class="plus"><Bookmark size={22} /></span>
              <span><strong>Want to read</strong><small class="mut">Add a title, no file needed.</small></span>
            </button>
            {@render reading()}
          </div>
        </div>
      {/if}
    </header>

    {#if !alone}
      <div class="inner body">
        {#if !looking}
          <div class="tabline">
            <div class="tabsrow" role="tablist">
              {#each TABS as [id, name] (id)}
                <button role="tab" aria-selected={tab === id} class:on={tab === id} onclick={() => (tab = id)}>{name}<small class="mut">{rest.filter((b) => b.shelf === id).length + (id === 'want' ? wants.length : 0)}</small></button>
              {/each}
            </div>
            {@render reading()}
          </div>
        {/if}
        <ul>
          {#each grid as b (b.id)}
            <li class="in" animate:flip={{ duration: 420, easing: cubicOut }}>
              <button use:hold={b}>
                <span class="slot"><Cover book={b} width={148} /></span>
                <span class="name">{b.title}</span>
                <span class="mut by">{b.author}</span>
              </button>
            </li>
          {/each}
          {#if tab === 'want' && !looking}{@render later(222)}{/if}
        </ul>
        {#if !grid.length && (looking || tab !== 'want')}<p class="empty">{looking ? 'No book matches.' : tab === 'reading' ? 'No other book on the go.' : 'No finished books yet.'}</p>{/if}
      </div>
    {/if}
  </main>
{:else}
<main in:enter|global out:leave|global>
  <header class:empty={!current}>
    {#if current}<Gradient pal={paletteOf(current)} seed={current.id} book={current} {tall} />{/if}
    <div class="inner">
      <div class="head">
        <h1 class="disp title">Library</h1>
        <div class="buttons">
          <AddBook done={added}>
            {#snippet children(pick)}<button class="rnd gl" aria-label="Add a book" title="Add books" onclick={pick}><Plus size={22} /></button>{/snippet}
          </AddBook>
          <button aria-label="Settings" onclick={() => go('/settings')}><Avatar name={app.user!.name} person={app.user!} /></button>
        </div>
      </div>
      {#if current && !looking}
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
      <div class="first stack">
        <h2 class="disp">Add your first book</h2>
        <p class="mut">EPUB, PDF or an audiobook.</p>
        <AddBook done={added}>
          {#snippet children(pick)}<button class="btn" onclick={pick}>Choose files</button>{/snippet}
        </AddBook>
      </div>
    {:else}
      {#if books.length && !looking}
        <div class="shelves">
          <button class:on={shelf === 'all'} onclick={() => (shelf = 'all')}>All</button>
          {#each shelves as [id, name] (id)}<button class:on={shelf === id} onclick={() => (shelf = id)}>{name}</button>{/each}
        </div>
      {/if}
      <ul>
        {#each shown as b (b.id)}
          <li class="in" animate:flip={{ duration: 420, easing: cubicOut }}>
            <button use:hold={b}>
              <span class="slot"><Cover book={b} width={107} /></span>
              <span class="name">{b.title}</span>
              <span class="mut by">{b.author}</span>
            </button>
          </li>
        {/each}
        {#if shelf === 'want' && !looking}{@render later(160)}{/if}
      </ul>
      {#if looking && !shown.length}<p class="empty">No book matches.</p>{/if}
      {#if app.settings.streaks !== 'no' && days.length > 0 && !looking}
        <button class="days" onclick={() => go('/days')}>
          <span class="mut">Reading days</span>
          <div role="img" aria-label="{week.filter(Boolean).length} of the last 14 days">{#each week as on, i (i)}<i class:on></i>{/each}</div>
        </button>
      {/if}
    {/if}
  </div>
</main>
{/if}

{#if editing}
  <Sheet close={() => (editing = null)} title="Details" kind="form">
    <label class="field"><span>Title</span><input bind:value={editing.title} /></label>
    <label class="field"><span>Author</span><input bind:value={editing.author} /></label>
    <div class="row">
      <button class="btn g s" onclick={() => pick?.click()}>Change cover</button>
      {#if editing.changed}<button class="mut" onclick={restore}>Restore the file's details</button>{/if}
      <input bind:this={pick} type="file" accept="image/*" hidden onchange={newCover} />
    </div>
    <div class="field">
      <span>Shelf</span>
      <Pick block value={editing.shelf} label="Shelf" options={[{ value: 'reading', label: 'Reading' }, { value: 'want', label: 'Want to read' }, { value: 'finished', label: 'Finished' }]} change={(v) => editing && (editing.shelf = v as typeof editing.shelf)} />
    </div>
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

{#if adding}
  <Sheet close={() => (adding = null)} title="Want to read" kind="form">
    <label class="field"><span>Title</span><input bind:value={adding.title} maxlength="200" /></label>
    <label class="field"><span>Author</span><input bind:value={adding.author} maxlength="200" /></label>
    <div class="edit"><button class="btn" disabled={!adding.title.trim()} onclick={keepWant}>Add</button></div>
  </Sheet>
{/if}

{#if wanted}
  <Sheet close={() => (wanted = null)} title={wanted.title} kind="form">
    <p class="mut">{wanted.author ? wanted.author + '. ' : ''}Not in your library yet.</p>
    <div class="edit"><button class="btn g" onclick={dropWant}>Remove from the list</button></div>
  </Sheet>
{/if}

<TabBar on="/" bind:query bind:searching />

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
    font-size: var(--t-title);
    line-height: 1.05;
    overflow-wrap: anywhere;
  }
  .about h2.long {
    font-size: var(--t-sub);
  }
  .about h2.longer {
    font-size: var(--t-head);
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
    font-size: var(--t-text);
    padding: 0 22px;
    border-radius: 24px;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.42);
    font-weight: 500;
  }
  .at {
    display: flex;
    align-items: center;
    gap: 14px;
    font-size: var(--t-small);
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
  .body {
    padding-top: 14px;
  }
  .shelves {
    display: flex;
    gap: 18px;
    margin-bottom: 14px;
    overflow-x: auto;
    font-size: var(--t-label);
    font-weight: 500;
  }
  .shelves button {
    color: var(--mut);
    white-space: nowrap;
    padding: 6px 0;
    transition: color 0.2s;
  }
  @media (pointer: coarse) {
    .shelves {
      gap: 0;
      margin: -6px -9px 8px;
    }
    .shelves button {
      padding: 12px 9px;
    }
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
    font-size: var(--t-small);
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
    font-size: var(--t-small);
    margin-top: 3px;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .blank {
    display: flex;
    align-items: center;
    justify-content: center;
    aspect-ratio: 2 / 3;
    max-width: 100%;
    border-radius: 6px;
    box-shadow: inset 0 0 0 1px var(--s2);
    color: var(--mut);
  }
  .days {
    width: 100%;
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: 34px;
    font-size: var(--t-small);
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
    padding-top: 30vh;
    max-width: 380px;
  }
  .first h2 {
    font-size: var(--t-title);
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
      font-size: var(--t-hero);
    }
    .at {
      max-width: 520px;
    }
  }
  .desk {
    padding-bottom: 40px;
  }
  .desk header {
    padding-bottom: 14px;
  }
  .hero {
    display: flex;
    gap: 44px;
    align-items: center;
    padding-bottom: 30px;
  }
  .hero .art {
    /* The shadow keeps to the cover's corners, which shows on a pale light. */
    box-shadow: 0 34px 64px -16px rgba(0, 0, 0, 0.7);
  }
  .hero .about {
    flex: 1;
  }
  .hero h2 {
    font-size: var(--t-hero);
    line-height: 1;
    /* Lifts the title off a bright cover's light without dimming it. */
    text-shadow: 0 1px 18px rgba(0, 0, 0, 0.35);
  }
  .hero h2.long {
    font-size: var(--t-long);
  }
  .hero p {
    font-size: var(--t-head);
  }
  .hero .actions {
    gap: 22px;
    align-items: center;
    margin-top: 34px;
  }
  .hero .play {
    flex: none;
  }
  .hero .read {
    white-space: nowrap;
  }
  .hero .at {
    display: grid;
    gap: 11px;
    flex: 1;
    max-width: 340px;
    margin: 0;
    font-size: var(--t-label);
  }
  .hero .bar {
    flex: none;
  }
  .tabline {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 24px;
    min-height: 56px;
    border-bottom: 1px solid var(--line);
    margin-bottom: 30px;
  }
  .tabsrow {
    display: flex;
    gap: 34px;
    align-self: stretch;
    font-size: var(--t-large);
    font-weight: 600;
  }
  .tabsrow button {
    color: #8b8882;
    transition: color 0.2s;
    border-bottom: 2px solid transparent;
  }
  .tabsrow button.on {
    color: var(--fg);
    border-color: var(--fg);
  }
  .tabsrow small {
    font-size: var(--t-small);
    font-weight: 500;
    margin-left: 8px;
  }
  .streak {
    display: flex;
    align-items: center;
    gap: 18px;
    text-align: right;
    margin-left: auto;
    padding: 8px 0;
  }
  .streak > span:first-child {
    display: grid;
    font-size: var(--t-label);
  }
  .ticks {
    display: flex;
    gap: 5px;
    align-items: flex-end;
    height: 32px;
  }
  .ticks i {
    width: 8px;
    height: 8px;
    border-radius: 3px;
    background: var(--s2);
  }
  .ticks i.on {
    height: 32px;
    background: var(--acc);
  }
  .desk ul {
    grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
    gap: 36px;
  }
  .desk .slot,
  .desk .slot :global(img),
  .desk .slot :global(span) {
    max-height: 228px;
  }
  .desk .slot {
    height: 228px;
  }
  .desk.alone {
    display: flex;
    flex-direction: column;
    min-height: 100dvh;
    padding-bottom: 0;
  }
  .desk.alone header {
    border-radius: 0;
    padding-bottom: 0;
    flex: 1;
    display: flex;
    flex-direction: column;
  }
  .desk.alone header > .inner {
    width: 100%;
  }
  .desk.alone header > .top {
    flex: 1;
    display: flex;
    flex-direction: column;
  }
  .desk.alone .hero {
    flex: 1;
    gap: clamp(36px, 5.4vw, 80px);
    justify-content: center;
    padding: 0 clamp(0px, 4vw - 24px, 56px) 40px;
  }
  .desk.alone .about {
    flex: 0 1 760px;
  }
  .desk.alone .hero h2 {
    font-size: var(--t-hero);
  }
  .desk.alone .hero h2.long {
    font-size: var(--t-long);
  }
  /* The cover gives way in a low window, so that everything stays in sight. */
  .desk.alone .hero .art :global(:is(img, span)) {
    width: clamp(150px, (100dvh - 330px) / 1.5, 300px) !important;
    height: auto;
    aspect-ratio: auto 2 / 3;
  }
  .quote {
    font-size: 27px !important;
    line-height: 1.55;
    margin-top: 40px !important;
  }
  /* A low window keeps the buttons in sight: the quoted line gives way. */
  @media (max-height: 780px) {
    .quote {
      display: -webkit-box;
      -webkit-line-clamp: 3;
      line-clamp: 3;
      -webkit-box-orient: vertical;
      overflow: hidden;
      margin-top: 24px !important;
    }
  }
  .foot {
    display: flex;
    flex-wrap: wrap;
    gap: 20px 40px;
    justify-content: space-between;
    align-items: center;
    border-top: 1px solid var(--line);
    padding-top: 26px;
    padding-bottom: 40px;
  }
  /* On the light itself, the quiet words and lines are white, not gray. */
  .desk.alone .foot {
    border-color: rgba(255, 255, 255, 0.2);
  }
  .desk.alone .foot :is(small, .mut) {
    color: rgba(255, 255, 255, 0.74);
  }
  .desk.alone .foot .ticks i:not(.on) {
    background: rgba(255, 255, 255, 0.22);
  }
  .another {
    display: flex;
    align-items: center;
    gap: 18px;
    text-align: left;
  }
  .another > span:last-child {
    display: grid;
  }
  .plus {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 60px;
    height: 60px;
    border-radius: 14px;
    box-shadow: inset 0 0 0 1.5px rgba(255, 255, 255, 0.24);
  }
  /* The only book on a phone, or in a window as narrow as one: the same page, stacked. */
  @media (max-width: 899px) {
    .desk.alone .top > .head {
      margin-bottom: 12px;
    }
    .desk.alone .hero p {
      font-size: var(--t-large);
      margin-top: 6px;
    }
    .desk.alone .hero .quote {
      font-size: 18px !important;
      line-height: 1.5;
      margin-top: 18px !important;
      display: -webkit-box;
      -webkit-line-clamp: 3;
      line-clamp: 3;
      -webkit-box-orient: vertical;
      overflow: hidden;
    }
    .desk.alone .hero .actions {
      margin-top: 22px;
      gap: 12px;
    }
    .hero .at {
      font-size: var(--t-small);
      gap: 9px;
    }
    .foot {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 16px 12px;
      padding-top: 16px;
      padding-bottom: calc(var(--rest) + 88px);
    }
    .foot .another {
      gap: 12px;
      font-size: var(--t-label);
    }
    .foot .another small {
      display: none;
    }
    .foot .plus {
      width: 44px;
      height: 44px;
      border-radius: 12px;
      flex: none;
    }
    .foot .streak {
      grid-column: 1 / -1;
      margin: 0;
      width: 100%;
      text-align: left;
      padding: 0;
    }
    .foot .ticks {
      margin-left: auto;
      height: 24px;
    }
    .foot .ticks i.on {
      height: 24px;
    }
  }
  @media (max-width: 599px) {
    .desk.alone .hero {
      flex-direction: column;
      align-items: flex-start;
      gap: 24px;
      padding: 0 0 22px;
    }
    .desk.alone .about {
      flex: none;
      width: 100%;
    }
    .desk.alone .hero .art :global(:is(img, span)) {
      width: clamp(96px, (100dvh - 560px) / 1.65, 230px) !important;
    }
    .desk.alone .hero h2 {
      font-size: var(--t-hero);
    }
    .desk.alone .hero h2.long {
      font-size: var(--t-long);
    }
  }
  /* A low screen: the quoted line goes before anything that can be pressed. */
  @media (max-width: 899px) and (max-height: 720px) {
    .desk.alone .hero .quote {
      display: none;
    }
  }
</style>
