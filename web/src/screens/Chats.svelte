<script lang="ts">
  import { SquarePen } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app, loadBooks } from '../lib/app.svelte'
  import { when } from '../lib/format'
  import { go } from '../lib/router.svelte'
  import { keep, last } from '../lib/seen'
  import { enter, fill, leave } from '../lib/motion'
  import { oops } from '../lib/toast.svelte'
  import type { ChatRow, Message } from '../lib/types'
  import Shelf from '../ui/Shelf.svelte'
  import Stage from '../ui/Stage.svelte'
  import Words from '../ui/Words.svelte'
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

  // The last conversation goes on from here; with none yet, the book being read is
  // there to be asked.
  let now = $derived(chats?.[0])
  let book = $derived(now ? bookOf(now.book) : chats ? askable[0] : undefined)
  let title = $derived(now?.title ?? book?.title ?? '')
  // What was asked last.
  let asked = $state(last<string>('/asked') ?? '')
  $effect(() => {
    if (now) get<Message[]>(`/books/${now.book}/messages`).then((m) => (asked = keep('/asked', m.findLast((x) => x.role === 'user')?.content ?? ''))).catch(() => {})
  })
  let quiet = $derived(askable.filter((b) => !(chats ?? []).some((c) => c.book === b.id)))
</script>

<main in:enter|global out:leave|global>
  {#if chats && (now || book)}
    <Stage {book} low>
      <div class="head"><h1 class="disp title">Chats</h1><Me /></div>
      <button class="talk" aria-label="Open the chat with {title}" onclick={() => book && go(`/book/${book.id}/chat`)}>
        {#if book}<span class="cover"><Cover {book} width={150} /></span>{/if}
        <span class="said">
          {#if now}
            <span class="from"><strong>{title}</strong><span class="mut">{when(now.created)}</span></span>
            {#if asked}<span class="asked">{asked}</span>{/if}
            <span class="room"><span class="lit answer" use:fill={now.last}><Words text={now.last} delay={70} /></span></span>
          {:else}
            <span class="from"><strong>{title}</strong></span>
            <span class="disp first">Ask this book something.</span>
          {/if}
        </span>
      </button>
    </Stage>
  {:else}
    <div class="head plainhead"><h1 class="disp title">Chats</h1><Me /></div>
    {#if chats}<p class="empty none">Add a book to ask it something.</p>{/if}
  {/if}
  <div class="body">
    <Shelf items={(chats ?? []).slice(1).map((c) => ({ id: c.book, title: c.title, about: when(c.created), line: c.last }))} books={app.books ?? []} open={(id) => go(`/book/${id}/chat`)} />
    {#if quiet.length && chats?.length}
      <h2 class="mut">Not asked yet</h2>
      <div class="quiet">
        {#each quiet.slice(0, 12) as b (b.id)}<button aria-label="Ask {b.title}" title={b.title} onclick={() => go(`/book/${b.id}/chat`)}><Cover book={b} width={72} /></button>{/each}
      </div>
    {/if}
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
  main {
    padding-bottom: calc(var(--bot) + 110px);
  }
  .plainhead {
    padding: var(--top) 20px 0;
  }
  .none {
    padding: 36px 20px;
  }
  .talk {
    display: flex;
    align-items: center;
    gap: 44px;
    width: 100%;
    margin-top: 14px;
    text-align: left;
  }
  .cover {
    display: flex;
    flex: none;
    transform-origin: 0 100%;
    transition: transform 0.45s var(--ease-out);
  }
  .cover :global(:is(img, span[data-cover])) {
    box-shadow: 0 30px 54px -16px rgba(0, 0, 0, 0.65);
  }
  .talk:active .cover {
    transform: scale(0.97);
  }
  .said {
    flex: 1;
    min-width: 0;
    display: grid;
    align-content: center;
    justify-items: start;
  }
  .from {
    display: flex;
    gap: 12px;
    font-size: var(--t-text);
  }
  .from strong {
    font-weight: 600;
  }
  .asked {
    margin-top: 12px;
    padding: 9px 16px;
    max-width: min(100%, 38em);
    border-radius: 20px 20px 20px 6px;
    background: rgba(10, 10, 12, 0.24);
    font-size: var(--t-text);
    overflow: hidden;
    display: -webkit-box;
    -webkit-line-clamp: 1;
    line-clamp: 1;
    -webkit-box-orient: vertical;
  }
  /* An answer is as large as its room lets it be: a short one is not lost, a long one not cut early. */
  .room {
    width: 100%;
    max-height: 140px;
    margin-top: 16px;
    overflow: hidden;
  }
  .answer {
    --most: 34;
    --least: 20;
    display: block;
    max-width: 940px;
    line-height: 1.24;
    letter-spacing: -0.02em;
    text-wrap: balance;
  }
  .first {
    margin-top: 8px;
    font-size: var(--t-quote);
  }
  @media (hover: hover) {
    .talk:hover .cover {
      transform: rotate(-2.5deg) translateY(-5px);
    }
  }
  @media (max-width: 899px) {
    .talk {
      gap: 18px;
      margin-top: 2px;
    }
    .cover :global(:is(img, span[data-cover])) {
      width: 96px !important;
    }
    .asked {
      font-size: var(--t-label);
      padding: 7px 13px;
      margin-top: 9px;
    }
    .room {
      max-height: 104px;
      margin-top: 11px;
    }
    .answer {
      --most: 24;
      --least: 17;
      text-wrap: pretty;
    }
  }
  .body {
    padding: 34px 20px 0;
  }
  h2 {
    font-size: var(--t-label);
    font-weight: 500;
    margin: 52px 0 18px;
  }
  .quiet {
    display: flex;
    flex-wrap: wrap;
    gap: 20px;
  }
  .quiet button {
    display: flex;
    transition: transform 0.35s var(--ease-out);
  }
  .quiet button:active {
    transform: scale(0.95);
  }
  @media (hover: hover) {
    .quiet button:hover {
      transform: translateY(-6px);
    }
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
  }
</style>
