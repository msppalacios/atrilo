<script lang="ts">
  import { get, put } from '../lib/api'
  import { clock, paletteOf } from '../lib/format'
  import { play, player } from '../lib/player.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { FullBook } from '../lib/types'
  import Cover from '../ui/Cover.svelte'
  import Gradient from '../ui/Gradient.svelte'
  import Head from '../ui/Head.svelte'
  import Player from '../ui/Player.svelte'

  let { id }: { id: number } = $props()

  let book = $state<FullBook | null>(null)
  get<FullBook>(`/books/${id}`)
    .then((b) => {
      book = player.book?.id === id ? player.book : b
      // Opening a book puts it first in the library.
      put(`/books/${id}/position`, { block: book.position }).catch(() => {})
    })
    .catch(oops)

  let at = $derived(player.book?.id === id && player.block >= 0 ? player.block : (book?.position ?? 0))
  let chapter = $derived(book?.chapters.findLast((c) => c.first <= at) ?? book?.chapters[0])
</script>

<main class="page">
  {#if book}<div class="wash"><Gradient pal={paletteOf(book)} seed={book.id} {book} /></div>{/if}
  <div class="over">
    <Head fallback="/" />
    {#if book}
      <div class="what">
        <Cover {book} width={118} />
        <div>
          <h1 class="disp">{book.title}</h1>
          <p>{book.author}</p>
        </div>
      </div>
      {#each book.chapters as c (c.n)}
        <button class="row" class:on={chapter?.n === c.n} onclick={() => play(book!, c.first)}>
          <span class="mut n">{c.n + 1}</span><span class="grow">{c.title}</span><span class="mut">{clock(c.count)}</span>
        </button>
      {/each}
    {/if}
  </div>
  {#if book && chapter}
    <div class="docked"><Player {book} {chapter} block={at} /></div>
  {/if}
</main>

<style>
  /* The light is the window's, not the column's. */
  .wash {
    position: absolute;
    top: 0;
    left: calc(50% - 50vw);
    right: calc(50% - 50vw);
    height: 420px;
    mask-image: linear-gradient(#000 45%, transparent);
  }
  /* A pale light holds only the title: the list under it is written light. */
  .wash:global([data-pale]) {
    height: 272px;
    mask-image: linear-gradient(#000 86%, transparent);
  }
  .page {
    position: relative;
    padding-bottom: calc(var(--bot) + 190px);
  }
  .over {
    position: relative;
  }
  .what {
    display: flex;
    gap: 20px;
    align-items: flex-end;
    margin: 14px 0 30px;
  }
  .what h1 {
    font-size: 30px;
    line-height: 1.05;
    overflow-wrap: anywhere;
  }
  .what p {
    margin-top: 8px;
  }
  .n {
    width: 26px;
  }
  .row.on .grow {
    font-weight: 600;
  }
  .docked {
    position: fixed;
    left: 0;
    right: 0;
    bottom: var(--bot);
    padding: 0 16px;
    max-width: 560px;
    margin: 0 auto;
    z-index: 6;
  }
</style>
