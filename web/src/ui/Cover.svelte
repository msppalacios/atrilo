<script lang="ts" module>
  // Once seen, a cover's shape is known before its picture is there.
  const shapes = new Map<number, number>()
</script>

<script lang="ts">
  import { coverURL } from '../lib/app.svelte'
  import { paletteOf } from '../lib/format'
  import type { Book } from '../lib/types'

  let { book, width }: { book: Pick<Book, 'id' | 'title' | 'cover' | 'palette'>; width: number } = $props()
  let pal = $derived(paletteOf(book))
</script>

{#if book.cover}
  <img data-cover={book.id} src={coverURL(book.id)} alt="" onload={(e) => { const i = e.currentTarget as HTMLImageElement; if (i.naturalHeight) shapes.set(book.id, i.naturalWidth / i.naturalHeight) }} style="width:{width}px;aspect-ratio:auto {shapes.get(book.id) ?? 2 / 3};border-radius:{Math.max(3, width * 0.045)}px" />
{:else}
  <span data-cover={book.id} class="lit" style="width:{width}px;height:{width * 1.5}px;border-radius:{Math.max(3, width * 0.045)}px;background:{pal[1]};color:{pal[3]};font-size:{width * 0.14}px;padding:{width * 0.1}px">
    {#if width > 56}{book.title}{/if}
  </span>
{/if}

<style>
  img,
  span {
    display: flex;
    flex: none;
    box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.1) inset;
  }
  img {
    height: auto;
    max-height: calc(100% + 0px);
  }
  span {
    align-items: flex-end;
    line-height: 1.15;
    overflow: hidden;
  }
</style>
