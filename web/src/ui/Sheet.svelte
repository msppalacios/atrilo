<script lang="ts">
  import type { Snippet } from 'svelte'
  import { cubicOut } from 'svelte/easing'
  import { fade, fly } from 'svelte/transition'

  let { close, title, children }: { close: () => void; title?: string; children: Snippet } = $props()

  function open(node: HTMLDialogElement) {
    const before = document.activeElement as HTMLElement | null
    node.showModal()
    return { destroy: () => before?.focus() }
  }
</script>

<dialog use:open oncancel={(e) => { e.preventDefault(); close() }} aria-label={title ?? 'Options'}>
  <button class="shade" transition:fade|global={{ duration: 200 }} onclick={close} aria-label="Close" tabindex="-1"></button>
  <div class="gl sheet" transition:fly|global={{ y: 40, duration: 280, easing: cubicOut }}>
    {#if title}<h2 class="disp">{title}</h2>{/if}
    {@render children()}
  </div>
</dialog>

<style>
  dialog {
    position: fixed;
    inset: 0;
    width: 100%;
    height: 100%;
    max-width: none;
    max-height: none;
    background: none;
    border: 0;
    color: inherit;
    display: flex;
    align-items: flex-end;
    justify-content: center;
    padding: 8px;
  }
  dialog::backdrop {
    background: none;
  }
  .shade {
    position: absolute;
    inset: 0;
    background: rgba(0, 0, 0, 0.55);
  }
  .sheet {
    position: relative;
    width: 100%;
    max-width: 440px;
    max-height: 86dvh;
    overflow: auto;
    border-radius: 36px;
    padding: 24px 22px calc(var(--bot) + 8px);
    background: rgba(24, 24, 26, 0.92);
  }
  h2 {
    font-size: 27px;
    margin-bottom: 10px;
  }
  @media (min-width: 900px) {
    dialog {
      align-items: center;
    }
    .sheet {
      padding-bottom: 24px;
    }
  }
</style>
