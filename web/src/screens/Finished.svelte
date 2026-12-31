<script lang="ts">
  import { X } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app, loadBooks } from '../lib/app.svelte'
  import { duration, paletteOf, WPM } from '../lib/format'
  import { go } from '../lib/router.svelte'
  import { enter, leave } from '../lib/motion'
  import { oops } from '../lib/toast.svelte'
  import Cover from '../ui/Cover.svelte'
  import Gradient from '../ui/Gradient.svelte'
  import ShareCard from '../ui/ShareCard.svelte'

  let { id }: { id: number } = $props()
  loadBooks().catch(oops)
  let sharing = $state(false)
  let book = $derived(app.books?.find((b) => b.id === id))
  let next = $derived(app.books?.find((b) => b.shelf === 'want' && !b.of))
  // Length of the book, and the days it was in the library.
  let length = $derived(book ? duration(book.format === 'audio' ? (book.blocks / 60) * WPM : book.words) : '')
  let days = $derived(book ? Math.max(1, Math.ceil(((book.finished || Date.now() / 1000) - book.added) / 86400)) : 0)
</script>

{#if book}
  <main class="page plain" in:enter|global out:leave|global>
    <button class="rnd gl" aria-label="Close" onclick={() => go('/', true)}><X size={22} /></button>
    <div class="card in">
      <div class="wash"><Gradient pal={paletteOf(book)} seed={book.id} {book} /></div>
      <div class="over">
        <Cover {book} width={110} />
        <div>
          <h1 class="disp">Finished.</h1>
          <p>{book.title}</p>
          <p class="soft">{book.author}</p>
          <p class="soft small">{length} over {days} {days === 1 ? 'day' : 'days'}</p>
        </div>
      </div>
    </div>
    {#if next}<p class="mut next">Next on your list, {next.title}</p>{/if}
    <button class="btn" onclick={() => (sharing = true)}>Share image</button>
    <button class="btn g" onclick={() => go('/', true)}>Back to library</button>
  </main>
  {#if sharing}
    <ShareCard kept={{ id: 0, kind: 'echo', book: book.id, title: book.title, author: book.author, block: 0, chapter: '', place: 0, text: 'Finished.', note: '', created: 0 }} {book} close={() => (sharing = false)} />
  {/if}
{/if}

<style>
  main {
    display: flex;
    flex-direction: column;
    gap: 12px;
    max-width: 440px;
  }
  main > .rnd {
    align-self: flex-start;
  }
  .card {
    position: relative;
    flex: 1;
    min-height: 380px;
    border-radius: 32px;
    overflow: hidden;
    display: flex;
  }
  .wash {
    position: absolute;
    inset: 0;
  }
  /* Everything on this card lies on the light. */
  .wash:global([data-pale]) + .over :is(h1, p) {
    color: #1c1710;
  }
  .over {
    position: relative;
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    align-items: flex-start;
    gap: 24px;
    padding: 24px;
  }
  h1 {
    font-size: var(--t-hero);
    line-height: 1.05;
    margin-bottom: 8px;
  }
  .soft {
    color: rgba(255, 255, 255, 0.72);
  }
  .small {
    font-size: var(--t-small);
    margin-top: 10px;
  }
  .next {
    text-align: center;
  }
  /* A phone on its side: everything stays on one screen. */
  @media (max-height: 520px) {
    .card {
      min-height: 0;
    }
    .over {
      flex-direction: row;
      align-items: center;
      padding: 16px;
    }
    .over > div {
      flex: 1;
    }
    h1 {
      font-size: var(--t-title);
    }
  }
</style>
