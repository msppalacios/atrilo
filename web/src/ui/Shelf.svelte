<script lang="ts">
  // Books by what was said in them: the cover, whose it is, and its last words.
  import { fly } from 'svelte/transition'
  import { cubicOut } from 'svelte/easing'
  import type { Book } from '../lib/types'
  import Cover from './Cover.svelte'

  type Item = { id: number; title: string; about: string; line: string }
  let { items, books, open, point }: { items: Item[]; books: Book[]; open: (id: number) => void; /** Rested on with a pointer. */ point?: (id: number) => void } = $props()
  const bookOf = (id: number) => books.find((b) => b.id === id)

  let wait: ReturnType<typeof setTimeout>
  const rest = (e: PointerEvent, id: number) => {
    clearTimeout(wait)
    if (e.pointerType === 'mouse' && point) wait = setTimeout(() => point(id), 170)
  }
</script>

<div class="shelf">
  {#each items as b, i (b.id)}
    <button in:fly|global={{ y: 22, duration: 520, delay: 90 + Math.min(i, 7) * 45, easing: cubicOut }} onclick={() => open(b.id)} onpointerenter={(e) => rest(e, b.id)} onpointerleave={() => clearTimeout(wait)}>
      <span class="cover">{#if bookOf(b.id)}<Cover book={bookOf(b.id)!} width={96} />{/if}</span>
      <span class="what">
        <strong>{b.title}</strong>
        <small class="mut">{b.about}</small>
        <span class="lit last">{b.line}</span>
      </span>
    </button>
  {/each}
</div>

<style>
  .shelf {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 400px), 1fr));
    gap: 34px 56px;
  }
  button {
    display: flex;
    gap: 22px;
    text-align: left;
    align-items: flex-start;
  }
  .cover {
    display: flex;
    flex: none;
    width: 96px;
    transform-origin: 0 100%;
    transition: transform 0.4s var(--ease-out);
  }
  .what {
    min-width: 0;
    display: grid;
    padding-top: 2px;
  }
  strong {
    font-size: var(--t-large);
    font-weight: 600;
  }
  small {
    font-size: var(--t-small);
    margin-top: 3px;
  }
  .last {
    display: -webkit-box;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
    margin-top: 10px;
    font-size: var(--t-text);
    line-height: 26px;
    color: #bdbab4;
    transition: color 0.3s;
  }
  @media (hover: hover) {
    /* The book is tipped off the shelf, as with a finger. */
    button:hover .cover {
      transform: rotate(-2.5deg) translateY(-5px);
    }
    button:hover .last {
      color: var(--fg);
    }
  }
  button:active .cover {
    transform: scale(0.97);
  }
  @media (max-width: 899px) {
    .shelf {
      gap: 26px;
    }
    button {
      gap: 18px;
    }
    .cover,
    .cover :global(:is(img, span)) {
      width: 72px !important;
    }
  }
</style>
