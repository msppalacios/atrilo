<script lang="ts">
  // What was kept, in the order of the book: one book by its chapters, or
  // several, each under its own name.
  import { Bookmark, BookOpen, Copy, Ellipsis, FoldVertical, Highlighter, MessageCircle, Quote, Search, Share2, StickyNote, Trash2 } from '@lucide/svelte'
  import { del, patch } from '../lib/api'
  import { go } from '../lib/router.svelte'
  import { markOf } from '../lib/marks'
  import { oops, say } from '../lib/toast.svelte'
  import type { Book, Kept } from '../lib/types'
  import ShareCard from './ShareCard.svelte'
  import Pick from './Pick.svelte'
  import Sheet from './Sheet.svelte'

  // With query, the words looked for are typed elsewhere.
  let { kept, books, changed, all = false, query = undefined, narrow = false, wide = false, went }: { kept: Kept[]; books: Book[]; changed: () => void; all?: boolean; query?: string; /** Beside a page, in a panel. */ narrow?: boolean; /** On a screen of its own: chapters at the side, lines large. */ wide?: boolean; went?: (k: Kept) => void } = $props()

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
  let noting = $state<Kept | null>(null)
  const bookOf = (k: Kept) => books.find((b) => b.id === k.book)
  // A phone away from its server over plain http has no clipboard to write to.
  const copies = !!navigator.clipboard
  const copy = (k: Kept) => ((open = null), navigator.clipboard.writeText(k.text).then(() => say('Copied'), oops))
  const visit = (k: Kept) => (went?.(k), (open = null), k.kind === 'echo' ? go(`/book/${k.book}/chat`) : go(`/book/${k.book}#${k.short ? 's' : ''}${k.block}`))

  async function saveNote() {
    if (noting) await patch(`/${KINDS[noting.kind].path}/${noting.id}`, { note }).catch(oops)
    noting = null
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
      <span class="by"><Pick value={chapter} label="Chapter" options={[{ value: '', label: 'Every chapter' }, ...chapters.map((c) => ({ value: c, label: c }))]} change={(v) => (chapter = v)} /></span>
    {/if}
    {#if kinds.length > 1}
      <span class="by"><Pick value={kind} label="Show" options={[{ value: '', label: 'Everything' }, ...kinds.map((k) => ({ value: k, label: KINDS[k].many }))]} change={(v) => (kind = v as typeof kind)} /></span>
    {/if}
  </div>
{/if}

{#each groups as [name, list] (name)}
  <section class:narrow class:full={wide}>
    <h2>{name}</h2>
    <div class="lines">
    {#each list as k (k.kind + k.id)}
      {@const { Icon, one } = KINDS[k.kind]}
      <article>
        <span class="icon" title={one} style:color={k.kind === 'underline' ? markOf(k.color) : undefined}><Icon size={17} aria-label={one} /></span>
        <div class="what">
          <button class="text" onclick={() => visit(k)} aria-label="{k.kind === 'echo' ? 'Go to the chat' : 'Go to the page'}: {k.text.slice(0, 80)}">
            <span data-line-kept="{k.kind}{k.id}" class="lit" class:mark={k.kind === 'bookmark'}>{k.text}</span>
          </button>
          {#if k.note}<p class="note">{k.note}</p>{/if}
          {#if k.short}<span class="tag brief"><FoldVertical size={12} />From the short version</span>{/if}
        </div>
        <button class="rnd more" aria-label="Options" aria-haspopup="dialog" onclick={() => (open = k)}><Ellipsis size={19} /></button>
      </article>
    {/each}
    </div>
  </section>
{:else}
  <p class="empty">{kept.length ? 'Nothing here says that.' : 'Lines you highlight, pages you bookmark and answers you keep show up here.'}</p>
{/each}
{#if found.length > room}<div use:near class="end"></div>{/if}

{#if open}
  <Sheet close={() => (open = null)}>
    <button class="row" onclick={() => visit(open!)}>{#if open.kind === 'echo'}<MessageCircle size={20} />{:else}<BookOpen size={20} />{/if}<span class="grow">{open.kind === 'echo' ? 'Go to the chat' : 'Go to the page'}</span></button>
    {#if copies}<button class="row" onclick={() => copy(open!)}><Copy size={20} /><span class="grow">Copy</span></button>{/if}
    {#if open.kind !== 'bookmark'}
      <button class="row" onclick={() => ((sharing = open), (open = null))}><Share2 size={20} /><span class="grow">Share</span></button>
      <button class="row" onclick={() => ((note = open!.note), (noting = open), (open = null))}><StickyNote size={20} /><span class="grow">{open.note ? 'Change the note' : 'Add a note'}</span></button>
    {/if}
    <button class="row bad" onclick={remove}><Trash2 size={20} /><span class="grow">Remove</span></button>
  </Sheet>
{/if}
{#if noting}
  <Sheet close={() => (noting = null)} title="Note" kind="form">
    <label class="field"><span>Only you can see it</span><textarea bind:value={note} rows="3" maxlength="4000"></textarea></label>
    <button class="btn" style="width:100%;margin-top:16px" onclick={saveNote}>Save</button>
  </Sheet>
{/if}
{#if sharing}
  <ShareCard kept={sharing} from={[...document.querySelectorAll<HTMLElement>(`[data-line-kept="${sharing.kind}${sharing.id}"]`)]} book={bookOf(sharing)} close={() => (sharing = null)} />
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
  .by {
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
    font-size: var(--t-text);
    color: var(--fg);
    appearance: none;
  }
  .by {
    display: flex;
    align-items: center;
    flex: 0 1 auto;
    min-width: 0;
    max-width: 220px;
    padding: 0 14px;
    font-size: var(--t-label);
  }
  section {
    padding-top: 14px;
  }
  h2 {
    padding: 8px 0;
    font-size: var(--t-small);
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
    font-size: var(--t-large);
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
    font-size: var(--t-label);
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
      font-size: var(--t-head);
      line-height: 32px;
    }
    section:not(.narrow) .icon {
      height: 32px;
    }
  }
  @media (min-width: 900px) {
    /* The chapter stays in view beside its lines. */
    section.full {
      display: grid;
      grid-template-columns: minmax(180px, 0.28fr) 1fr;
      gap: 56px;
      padding: 0 0 56px;
    }
    .full h2 {
      position: sticky;
      top: 28px;
      align-self: start;
      padding: 8px 0;
      font-size: var(--t-text);
      line-height: 1.4;
    }
    section.full article {
      padding: 0 0 26px;
      border: 0;
      contain-intrinsic-size: auto 150px;
    }
    section.full .text span {
      font-size: var(--t-head);
      line-height: 32px;
    }
    section.full .icon {
      height: 32px;
    }
    .full .what {
      max-width: 1100px;
    }
    .full .note {
      font-size: var(--t-text);
      margin-top: 12px;
    }
  }
</style>
