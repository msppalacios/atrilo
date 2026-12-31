<script lang="ts">
  import { FoldVertical, Share2, StickyNote, Trash2 } from '@lucide/svelte'
  import { del, patch } from '../lib/api'
  import { go } from '../lib/router.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Book, Kept } from '../lib/types'
  import Cover from './Cover.svelte'
  import ShareCard from './ShareCard.svelte'
  import Sheet from './Sheet.svelte'

  let { kept, books, changed }: { kept: Kept[]; books: Book[]; changed: () => void } = $props()
  let kind = $state<'all' | 'underline' | 'echo'>('all')
  let open = $state<Kept | null>(null)
  let sharing = $state<Kept | null>(null)
  let note = $state('')
  let shown = $derived(kept.filter((k) => kind === 'all' || k.kind === kind))
  const bookOf = (k: Kept) => books.find((b) => b.id === k.book)

  async function saveNote() {
    if (open) await patch(`/${open.kind === 'echo' ? 'echoes' : 'underlines'}/${open.id}`, { note }).catch(oops)
    open = null
    changed()
  }

  async function remove() {
    if (open) await del(`/${open.kind === 'echo' ? 'echoes' : 'underlines'}/${open.id}`).catch(oops)
    open = null
    changed()
  }
</script>

<div class="kinds">
  {#each [['all', 'All'], ['underline', 'Highlights'], ['echo', 'Echoes']] as const as [id, name] (id)}
    <button class:on={kind === id} onclick={() => (kind = id)}>{name}</button>
  {/each}
</div>
<div class="cols">
{#each shown as k (k.kind + k.id)}
  <article>
    <button class="text" onclick={() => ((open = k), (note = k.note))} aria-label="Options for this line">
      <span class="lit" class:u={k.kind === 'underline'}>{k.text}</span>
    </button>
    {#if k.note}<p class="note">{k.note}</p>{/if}
    <div class="from mut">
      {#if bookOf(k)}<Cover book={bookOf(k)!} width={20} />{/if}
      <span>{k.title}</span>
      {#if k.short}<span class="tag brief"><FoldVertical size={12} />From the short version</span>{/if}
      <span class="kind">{k.kind === 'echo' ? 'Echo' : 'Highlight'}</span>
    </div>
  </article>
{:else}
  <p class="empty">Lines you highlight and answers you keep show up here.</p>
{/each}
</div>

{#if open}
  <Sheet close={() => (open = null)}>
    <button class="row" onclick={() => ((sharing = open), (open = null))}><Share2 size={20} /><span class="grow">Share</span></button>
    <label class="field"><span><StickyNote size={14} /> Note</span><textarea bind:value={note} rows="2" maxlength="4000"></textarea></label>
    <button class="row" onclick={saveNote}><span class="grow">Save the note</span></button>
    {#if open.kind === 'underline'}
      <button class="row" onclick={() => go(`/book/${open!.book}#${open!.short ? 's' : ''}${open!.block}`)}><span class="grow">Go to the page</span></button>
    {/if}
    <button class="row" onclick={remove}><Trash2 size={20} /><span class="grow">Remove</span></button>
  </Sheet>
{/if}
{#if sharing}
  <ShareCard kept={sharing} book={bookOf(sharing)} close={() => (sharing = null)} />
{/if}

<style>
  .kinds {
    display: flex;
    gap: 20px;
    font-size: 15px;
    margin-bottom: 6px;
  }
  .kinds button {
    color: var(--mut);
    padding: 6px 0;
  }
  .kinds button.on {
    color: var(--fg);
  }
  /* As many columns as fit: one on a phone or beside a book. */
  .cols .empty {
    column-span: all;
  }
  /* The list fades in as one: WebKit lays animated columns out as a single one
     until they have settled. */
  .cols {
    columns: 320px;
    column-gap: 64px;
    animation: appear 0.26s var(--ease-out) backwards;
  }
  article {
    break-inside: avoid;
    padding: 18px 0;
    border-bottom: 1px solid var(--line);
  }
  .text {
    text-align: left;
    -webkit-user-select: text;
    user-select: text;
  }
  .text span {
    font-size: 19px;
    line-height: 30px;
  }
  .u {
    text-decoration: underline;
    text-decoration-color: var(--acc);
    text-decoration-thickness: 3px;
    text-underline-offset: 5px;
    text-decoration-skip-ink: none;
  }
  .note {
    margin-top: 8px;
    font-size: 15px;
    color: #d8d5cf;
  }
  .from {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 12px;
    font-size: 14px;
  }
  .from > span:nth-child(2) {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .brief {
    gap: 5px;
    font-weight: 500;
    flex: none;
  }
  .kind {
    margin-left: auto;
  }
  @media (min-width: 900px) {
    .kinds {
      gap: 32px;
      font-size: 19px;
      margin-bottom: 18px;
    }
    .kinds button {
      padding: 10px 0;
    }
    .text span {
      font-size: 22px;
      line-height: 34px;
    }
  }
</style>
