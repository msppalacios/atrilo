<script lang="ts">
  import { SquarePen } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app, loadBooks } from '../lib/app.svelte'
  import { when } from '../lib/format'
  import { go } from '../lib/router.svelte'
  import { keep, last } from '../lib/seen'
  import { oops } from '../lib/toast.svelte'
  import type { ChatRow } from '../lib/types'
  import Cover from '../ui/Cover.svelte'
  import Sheet from '../ui/Sheet.svelte'
  import Me from '../ui/Me.svelte'
  import TabBar from '../ui/TabBar.svelte'

  let chats = $state(last<ChatRow[]>('/chats'))
  let picking = $state(false)
  let wanted = $state('')
  // Books that can be asked about, the last opened first.
  let askable = $derived((app.books ?? []).filter((b) => b.format !== 'audio').toSorted((a, b) => b.opened - a.opened))
  let found = $derived(wanted ? askable.filter((b) => (b.title + ' ' + b.author).toLowerCase().includes(wanted.toLowerCase())) : askable.slice(0, 6))
  // One book needs no question.
  const ask = () => (askable.length === 1 ? go(`/book/${askable[0].id}/chat`) : ((wanted = ''), (picking = true)))
  get<ChatRow[]>('/chats').then((c) => (chats = keep('/chats', c))).catch(oops)
  if (!app.books) loadBooks().catch(oops)
  const bookOf = (id: number) => app.books?.find((b) => b.id === id)
</script>

<main class="page tabs">
  <div class="head"><h1 class="disp title">Chats</h1><Me /></div>
  <div class="column">
  {#each chats ?? [] as c (c.book)}
    <button class="row chat in" onclick={() => go(`/book/${c.book}/chat`)}>
      {#if bookOf(c.book)}<Cover book={bookOf(c.book)!} width={46} />{/if}
      <span class="grow"><span class="top"><strong>{c.title}</strong><small class="mut">{when(c.created)}</small></span><span class="lit mut last">{c.last}</span></span>
    </button>
  {/each}
  {#if chats && !chats.length}<p class="empty">Ask a book something and the chat shows up here.</p>{/if}
  </div>
</main>

{#if picking}
  <Sheet close={() => (picking = false)} title="Ask which book?" typed={askable.length > 6}>
    {#if askable.length > 6}
      <!-- svelte-ignore a11y_autofocus -->
      <label class="field"><span>Title or author</span><input bind:value={wanted} autofocus /></label>
    {/if}
    {#each found as b (b.id)}
      <button class="row" onclick={() => go(`/book/${b.id}/chat`)}><Cover book={b} width={32} /><span class="grow">{b.title}</span></button>
    {:else}
      <p class="empty">{wanted ? 'No book matches.' : 'Add a book first.'}</p>
    {/each}
  </Sheet>
{/if}
<TabBar on="/chats" act={{ name: 'New chat', Icon: SquarePen, run: ask }} />

<style>
  .chat {
    align-items: flex-start;
    padding: 16px 0;
  }
  .top {
    display: flex;
    justify-content: space-between;
    gap: 12px;
  }
  strong {
    font-weight: 500;
  }
  .last {
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    margin-top: 6px;
  }
</style>
