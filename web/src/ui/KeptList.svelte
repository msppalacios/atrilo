<script lang="ts">
  // What was kept, in the order of the book: one book by its chapters, or
  // several, each under its own name.
  import { Bookmark, Ellipsis, FoldVertical, Highlighter, Quote, Search, Share2, StickyNote, Trash2 } from '@lucide/svelte'
  import { del, patch } from '../lib/api'
  import { go } from '../lib/router.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Book, Kept } from '../lib/types'
  import ShareCard from './ShareCard.svelte'
  import Sheet from './Sheet.svelte'

  // With query, the words looked for are typed elsewhere.
  let { kept, books, changed, all = false, query = undefined, narrow = false, went }: { kept: Kept[]; books: Book[]; changed: () => void; all?: boolean; query?: string; /** Beside a page, in a panel. */ narrow?: boolean; went?: (k: Kept) => void } = $props()

  const KINDS = {
    underline: { path: 'underlines', one: 'Highlight', many: 'Highlights', Icon: Highlighter },
    echo: { path: 'echoes', one: 'Echo', many: 'Echoes', Icon: Quote },
    bookmark: { path: 'bookmarks', one: 'Bookmark', many: 'Bookmarks', Icon: Bookmark },
  } as const

  let typed = $state('')
  let looked = $derived((query ?? typed).trim().toLowerCase())
  let kind = $state<'' | Kept['kind']>('')
  let chapter = $state('')
  let room = $state(80) // how many are drawn; more as the end comes near
  $effect(() => {
    void [looked, kind, chapter]
    room = 80
  })

  const under = (k: Kept) => (all ? k.title : k.kind === 'echo' ? 'From your chat' : k.chapter || 'Before the first chapter')
  // Answers come from no page, so they stand after the pages.
  const order = (k: Kept) => (k.place < 0 ? Infinity : k.place)
  let sorted = $derived(all ? kept : kept.toSorted((a, b) => (order(a) === order(b) ? a.created - b.created : order(a) - order(b))))
  let chapters = $derived([...new Set(sorted.map(under))])
  let kinds = $derived((Object.keys(KINDS) as Kept['kind'][]).filter((x) => kept.some((k) => k.kind === x)))
  let found = $derived(
    sorted.filter((k) => (!kind || k.kind === kind) && (!chapter || under(k) === chapter) && `${k.text} ${k.note} ${k.question ?? ''}`.toLowerCase().includes(looked)),
  )
  let groups = $derived.by(() => {
    const out = new Map<string, Kept[]>()
    for (const k of found.slice(0, room)) out.set(under(k), [...(out.get(under(k)) ?? []), k])
    return [...out]
  })
  function near(node: HTMLElement) {
    const seen = new IntersectionObserver((e) => e[0].isIntersecting && (room += 80), { rootMargin: '600px' })
    seen.observe(node)
    return { destroy: () => seen.disconnect() }
  }

  let open = $state<Kept | null>(null)
  let sharing = $state<Kept | null>(null)
  let note = $state('')
  const bookOf = (k: Kept) => books.find((b) => b.id === k.book)
  const options = (k: Kept) => ((open = k), (note = k.note))
  const visit = (k: Kept) => (went?.(k), (open = null), k.kind === 'echo' ? go(`/book/${k.book}/chat`) : go(`/book/${k.book}#${k.short ? 's' : ''}${k.block}`))

  async function saveNote() {
    if (open) await patch(`/${KINDS[open.kind].path}/${open.id}`, { note }).catch(oops)
    open = null
    changed()
  }
  async function remove() {
    if (open) await del(`/${KINDS[open.kind].path}/${open.id}`).catch(oops)
    open = null
    changed()
  }
</script>

{#if !all && kept.length > 12}
  <div class="tools" class:narrow>
    {#if query === undefined}
      <label class="find"><Search size={17} /><input type="search" bind:value={typed} placeholder="Search {kept.length} lines" aria-label="Search what you kept" /></label>
    {/if}
    {#if chapters.length > 1}
      <select bind:value={chapter} aria-label="Chapter">
        <option value="">Every chapter</option>
        {#each chapters as c (c)}<option value={c}>{c}</option>{/each}
      </select>
    {/if}
    {#if kinds.length > 1}
      <select bind:value={kind} aria-label="Kind">
        <option value="">Everything</option>
        {#each kinds as k (k)}<option value={k}>{KINDS[k].many}</option>{/each}
      </select>
    {/if}
  </div>
{/if}

{#each groups as [name, list] (name)}
  <section class:narrow>
    <h2>{name}</h2>
    {#each list as k (k.kind + k.id)}
      {@const { Icon, one } = KINDS[k.kind]}
      <article>
        <span class="icon" title={one}><Icon size={17} aria-label={one} /></span>
        <div class="what">
          <button class="text" onclick={() => visit(k)} aria-label="{k.kind === 'echo' ? 'Go to the chat' : 'Go to the page'}: {k.text.slice(0, 80)}">
            <span class="lit" class:mark={k.kind === 'bookmark'}>{k.text}</span>
          </button>
          {#if k.note}<p class="note">{k.note}</p>{/if}
          {#if k.short}<span class="tag brief"><FoldVertical size={12} />From the short version</span>{/if}
        </div>
        <button class="rnd more" aria-label="Options" onclick={() => options(k)}><Ellipsis size={19} /></button>
      </article>
    {/each}
  </section>
{:else}
  <p class="empty">{kept.length ? 'Nothing here says that.' : 'Lines you highlight, pages you bookmark and answers you keep show up here.'}</p>
{/each}
{#if found.length > room}<div use:near class="end"></div>{/if}

{#if open}
  <Sheet close={() => (open = null)}>
    <button class="row" onclick={() => visit(open!)}><span class="grow">{open.kind === 'echo' ? 'Go to the chat' : 'Go to the page'}</span></button>
    {#if open.kind !== 'bookmark'}
      <button class="row" onclick={() => ((sharing = open), (open = null))}><Share2 size={20} /><span class="grow">Share</span></button>
      <label class="field"><span><StickyNote size={14} /> Note</span><textarea bind:value={note} rows="2" maxlength="4000"></textarea></label>
      <button class="row" onclick={saveNote}><span class="grow">Save the note</span></button>
    {/if}
    <button class="row" onclick={remove}><Trash2 size={20} /><span class="grow">Remove</span></button>
  </Sheet>
{/if}
{#if sharing}
  <ShareCard kept={sharing} book={bookOf(sharing)} close={() => (sharing = null)} />
{/if}

<style>
  .tools {
    display: flex;
    flex-wrap: wrap;
    padding-top: 10px;
    gap: 8px;
    margin-bottom: 12px;
  }
  .find,
  select {
    height: 44px;
    border-radius: 22px;
    background: rgba(255, 255, 255, 0.06);
  }
  .find {
    flex: 1 1 220px;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 0 16px;
    color: var(--mut);
  }
  .find input {
    flex: 1;
    min-width: 0;
    font-size: 16px;
    color: var(--fg);
    appearance: none;
  }
  select {
    flex: 0 1 auto;
    min-width: 0;
    max-width: 220px;
    padding: 0 14px;
    font-size: 15px;
    text-overflow: ellipsis;
  }
  select option {
    background: #111112;
  }
  section {
    padding-top: 14px;
  }
  h2 {
    padding: 8px 0;
    font-size: 14.5px;
    font-weight: 500;
    color: var(--mut);
  }
  article {
    display: flex;
    gap: 14px;
    padding: 14px 0;
    border-bottom: 1px solid var(--line);
    content-visibility: auto;
    contain-intrinsic-size: auto 90px;
  }
  .icon {
    flex: none;
    height: 30px;
    display: flex;
    align-items: center;
    color: var(--mut);
  }
  .what {
    flex: 1;
    min-width: 0;
  }
  .text {
    display: block;
    width: 100%;
    text-align: left;
    -webkit-user-select: text;
    user-select: text;
  }
  .text span {
    font-size: 18.5px;
    line-height: 30px;
  }
  .mark {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    overflow: hidden;
    color: #bdbab4;
  }
  .note {
    margin-top: 6px;
    font-size: 15px;
    color: #d8d5cf;
  }
  .brief {
    gap: 5px;
    margin-top: 8px;
    font-weight: 500;
  }
  .more {
    width: 36px;
    height: 36px;
    margin: -3px -8px 0 0;
    color: var(--mut);
  }
  .end {
    height: 1px;
  }
  @media (hover: hover) {
    .more:hover {
      background: rgba(255, 255, 255, 0.08);
      color: var(--fg);
    }
  }
  @media (min-width: 900px) {
    .tools:not(.narrow) {
      flex-wrap: nowrap;
    }
    section:not(.narrow) .text span {
      font-size: 20px;
      line-height: 32px;
    }
    section:not(.narrow) .icon {
      height: 32px;
    }
  }
</style>
