<script module lang="ts">
  // What was last pressed. A menu in a window opens beside it. (Safari does not
  // focus a pressed button, so focus cannot say.)
  let pressed: Element | null = null
  addEventListener('pointerdown', (e) => (pressed = (e.target as Element).closest?.('button, a') ?? pressed), true)
  addEventListener('keydown', (e) => (e.key === 'Enter' || e.key === ' ') && (pressed = document.activeElement), true)
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import { cubicOut } from 'svelte/easing'
  import { fade, fly } from 'svelte/transition'

  // On a phone everything comes up from the bottom. In a window a menu opens at
  // the button that asked for it, a form sits in the middle and a side panel
  // slides in from the left.
  let { close, title, label, kind = 'menu', right = false, children }: { close: () => void; title?: string; label?: string; kind?: 'menu' | 'form' | 'side'; /** A side panel on the right instead. */ right?: boolean; children: Snippet } = $props()

  const wide = matchMedia('(min-width: 900px)').matches
  const from = wide && kind === 'menu' && pressed?.isConnected ? pressed.getBoundingClientRect() : null
  // Opens downward from a button in the top half, upward from one below it.
  const at = (() => {
    if (!from) return ''
    const width = 340
    const left = Math.max(12, Math.min(from.left + from.width / 2 - width / 2, innerWidth - width - 12))
    const down = from.top < innerHeight / 2
    const side = down ? `top:${from.bottom + 8}px` : `bottom:${innerHeight - from.top + 8}px`
    const room = (down ? innerHeight - from.bottom : from.top) - 24
    return `left:${left}px;${side};max-height:${Math.max(200, room)}px;transform-origin:${from.left + from.width / 2 - left}px ${down ? 'top' : 'bottom'}`
  })()

  function open(node: HTMLDialogElement) {
    const before = document.activeElement as HTMLElement | null
    node.showModal()
    return { destroy: () => before?.focus() }
  }
</script>

<dialog class:right class={wide ? (from ? 'anchored' : kind === 'side' ? 'aside' : 'middle') : ''} use:open oncancel={(e) => { e.preventDefault(); close() }} aria-label={title ?? label ?? 'Options'}>
  <button class="shade" transition:fade|global={{ duration: 200 }} onclick={close} aria-label="Close" tabindex="-1"></button>
  <div class="gl sheet" style={at} transition:fly|global={wide && kind === 'side' ? { x: right ? 440 : -360, duration: 260, easing: cubicOut, opacity: 1 } : { y: from ? -6 : 40, duration: from ? 160 : 280, easing: cubicOut }}>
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
    transition: padding 0.25s var(--ease-out);
    background: rgba(24, 24, 26, 0.92);
  }
  h2 {
    font-size: 27px;
    margin-bottom: 10px;
  }
  .middle {
    align-items: center;
  }
  .middle .sheet,
  .anchored .sheet {
    padding-bottom: 22px;
  }
  .anchored .shade {
    background: transparent;
  }
  .anchored .sheet {
    position: fixed;
    width: 340px;
    border-radius: 18px;
    padding: 14px 18px;
  }
  .anchored h2 {
    font-size: 19px;
  }
  .anchored .sheet :global(.row) {
    min-height: 46px;
  }
  .anchored .sheet :global(.row:last-child) {
    border-bottom: 0;
  }
  /* Below the window's own buttons, never under them. */
  :global(.desktop-app) dialog.aside {
    padding-top: var(--top);
  }
  :global(.desktop-app) .aside .sheet {
    padding-top: 22px;
  }
  .aside {
    justify-content: flex-start;
    align-items: stretch;
  }
  .aside.right {
    justify-content: flex-end;
  }
  .aside.right .sheet {
    width: 440px;
  }
  .aside .sheet {
    width: 360px;
    max-height: none;
    border-radius: 24px;
    padding: calc(var(--top) + 8px) 22px 22px;
  }
</style>
