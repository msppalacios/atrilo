<script lang="ts">
  // The top of a screen, in the light of one book. The light of the next book comes
  // up while the last one goes.
  import type { Snippet } from 'svelte'
  import { cubicInOut } from 'svelte/easing'
  import { paletteOf } from '../lib/format'
  import { calm } from '../lib/motion'
  import type { Book } from '../lib/types'
  import Gradient from './Gradient.svelte'

  let { book, pal, children, low = false, setup = false }: { book?: Book; /** The light of these colors, five of them, where no book is meant. */ pal?: string[]; /** Atrilo’s own light, where no book is meant. */ setup?: boolean; children: Snippet; /** Only as tall as what it holds. */ low?: boolean } = $props()
  let pales = $state<Record<number, boolean>>({})
  let bright = $state(false)
  const turn = (_node: Element) => ({ duration: calm() ? 200 : 900, easing: cubicInOut, css: (t: number) => `opacity:${t}` })
</script>

<header class:pale={pal ? bright : book && pales[book.id]} class:low>
  {#if setup}<div class="light"><Gradient pal={['#032234', '#163c53', '#fe8a60', '#ffbe9e']} setup /></div>{:else if pal}
    {#key pal.join()}<div class="light" in:turn out:turn><Gradient {pal} seed={2} onpale={(p) => (bright = p)} /></div>{/key}
  {:else if book}
    {#key book.id}
      {@const id = book.id}
      <div class="light" in:turn out:turn><Gradient pal={paletteOf(book)} seed={id} {book} onpale={(p) => (pales[id] = p)} /></div>
    {/key}
  {/if}
  <div class="on">{@render children()}</div>
</header>

<style>
  header {
    position: relative;
    display: flex;
    min-height: min(64vh, 720px);
    border-radius: 0 0 40px 40px;
    overflow: hidden;
    background: #060606;
    transition: color 0.6s;
  }
  header.low {
    min-height: 0;
  }
  .light {
    position: absolute;
    inset: 0;
  }
  .on {
    position: relative;
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    padding: var(--top) 20px 26px;
  }
  header :global(.mut) {
    color: rgba(255, 255, 255, 0.74);
  }
  header.pale {
    color: #1c1710;
  }
  header.pale :global(.mut) {
    color: rgba(28, 23, 16, 0.72);
  }
  @media (min-width: 900px) {
    .on {
      padding: var(--row) 56px 40px;
    }
  }
</style>
