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
  import { bothWays, drag, grow, rise } from '../lib/motion'

  // A menu is its button, grown: it lies over what asked for it, whose icon stays
  // where it was, and closes back into it. A form sits in the middle of a window
  // and comes up from the bottom of a phone; a side panel slides in.
  type Props = {
    close: () => void
    title?: string
    kind?: 'menu' | 'form' | 'side'
    /** A side panel on the right instead. */
    right?: boolean
    /** What a menu belongs to, where that is not what was pressed. */
    from?: HTMLElement
    /** It has something to type in: on a phone, that needs room above the keyboard. */
    typed?: boolean
    /** The button's own words stay as the menu's heading, not only its icon. */
    whole?: boolean
    /** It holds controls that need room to be dragged. */
    broad?: boolean
    children: Snippet
  }
  let { close, title, kind = 'menu', right = false, from, typed = false, whole = false, broad = false, children }: Props = $props()

  const wide = matchMedia('(min-width: 900px)').matches
  const button = kind === 'menu' && (wide || !typed) ? (from ?? (pressed?.isConnected ? (pressed as HTMLElement) : null)) : null
  const name = title ?? button?.getAttribute('aria-label') ?? button?.textContent?.trim() ?? 'Options'
  // With nothing to say over its rows, a menu stands beside its button, not over it.
  const bare = !title && !whole
  // Room for the point that joins a menu to its button.
  const GAP = 11
  const EDGE = 12
  const place = (() => {
    if (!button) return null
    const icon = whole ? button : [...button.querySelectorAll('svg')].at(-1)
    const at = icon?.getBoundingClientRect()
    let r = button.getBoundingClientRect()
    // Its words keep their distance from the edges of what they become.
    if (whole) r = new DOMRect(r.left - 14, r.top, r.width + 28, r.height)
    const width = Math.min(Math.max(broad ? 320 : whole ? 200 : 248, whole ? r.width : Math.min(r.width, 340)), innerWidth - 2 * EDGE)
    // What is as wide as the page opens at its icon, or its end.
    if (r.width > width) r = at ? new DOMRect(at.left - 12, r.top, at.width + 24, r.height) : new DOMRect(r.right - 44, r.top, 44, r.height)
    const tall = Math.min(56, Math.max(44, r.height))
    const box = { left: r.left, top: r.top + r.height / 2 - tall / 2, width: r.width, height: tall }
    const down = box.top < innerHeight / 2
    const end = box.left + box.width / 2 > innerWidth / 2
    const left = Math.max(Math.min(EDGE, box.left), Math.min(end ? box.left + box.width - width : box.left, innerWidth - width - Math.min(EDGE, innerWidth - box.left - box.width)))
    const near = bare ? box.height + GAP : 0
    // The point stands under the middle of what was pressed, clear of the corners.
    const tip = Math.max(24, Math.min(width - 24, (at ? at.left + at.width / 2 : box.left + box.width / 2) - left))
    return { icon, at, box, width, left, down, end, near, tip }
  })()

  // The icon, or the whole button, stays put and still while the panel opens under it.
  function put(node: HTMLElement) {
    const copy = place!.icon!.cloneNode(true) as HTMLElement
    if (whole) {
      const { font, color, letterSpacing } = getComputedStyle(button!)
      Object.assign(copy.style, { font, color, letterSpacing, width: `${place!.at!.width}px`, height: `${place!.at!.height}px` })
      copy.tabIndex = -1
    }
    node.append(copy)
  }

  const show = bothWays((node: HTMLElement, _p: unknown, options) => {
    if (place) {
      const r = node.parentElement!.getBoundingClientRect()
      return grow(node, { from: { ...place.box, left: place.box.left - r.left, top: place.box.top - r.top } }, options)
    }
    if (!wide) return rise(node, _p, options)
    if (kind === 'side') return fly(node, { x: right ? 440 : -380, duration: 420, easing: cubicOut, opacity: 1 })
    return fly(node, { y: 24, duration: 320, easing: cubicOut })
  })
  const pull = (node: HTMLElement) => void (!wide && !place && drag(node, close))

  function open(node: HTMLDialogElement) {
    const before = document.activeElement as HTMLElement | null
    node.showModal()
    return { destroy: () => before?.focus() }
  }

  // A menu left behind by its button would belong to nothing.
  const still = () => place && button && Math.abs(button.getBoundingClientRect().top + button.offsetHeight / 2 - place.box.top - place.box.height / 2) > 4 && close()

  function arrows(e: KeyboardEvent) {
    const by = e.key === 'ArrowDown' ? 1 : e.key === 'ArrowUp' ? -1 : 0
    // A list opened from this menu answers its own keys.
    if (!by || (e.target as Element).closest('input[type=range], textarea') || (e.target as Element).closest('dialog') !== (e.currentTarget as Element).closest('dialog')) return
    e.preventDefault()
    const all = [...(e.currentTarget as HTMLElement).querySelectorAll<HTMLElement>('button:not(:disabled), input')]
    all.at((all.indexOf(document.activeElement as HTMLElement) + by) % all.length)?.focus()
  }
</script>

<svelte:window onscrollcapture={still} onresize={() => place && close()} />

<dialog class:right class={place ? 'menu' : wide ? (kind === 'side' ? 'aside' : 'middle') : ''} use:open oncancel={(e) => { e.preventDefault(); close() }} onclose={close} aria-label={name}>
  <button class="shade" transition:fade|global={{ duration: 200 }} onclick={close} aria-label="Close" tabindex="-1"></button>
  {#if place}
    <div class="hold" style="left:{place.left}px;width:{place.width}px;{place.down ? `top:${place.box.top + place.near}px;--room:${innerHeight - place.box.top - place.near - EDGE}px` : `bottom:${innerHeight - place.box.top - place.box.height + place.near}px;--room:${place.box.top + place.box.height - place.near - EDGE}px`}">
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <div class="panel" class:up={!place.down} class:bare transition:show|global onkeydown={arrows}>
        {#if !bare}<h2 class:end={!place.end} style="height:{place.box.height}px;--icon:{place.at ? place.box.width : 0}px">{#if !whole}<span>{name}</span>{/if}</h2>{/if}
        <div class="body">{@render children()}</div>
        {#if bare}<i class="tip" style="left:{place.tip}px" aria-hidden="true"></i>{/if}
      </div>
      {#if place.at && !bare}<span class="icon" use:put aria-hidden="true" style="left:{place.at.left - place.left}px;{place.down ? `top:${place.at.top - place.box.top}px` : `bottom:${place.box.top + place.box.height - place.at.bottom}px`}"></span>{/if}
    </div>
  {:else}
    <div class="gl sheet" transition:show|global use:pull>
      {#if !wide}<span class="grab" aria-hidden="true"></span>{/if}
      {#if title}<h2 class="disp">{title}</h2>{/if}
      {@render children()}
    </div>
  {/if}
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
    font-size: var(--t-sub);
    margin-bottom: 10px;
  }
  .middle {
    align-items: center;
  }
  .middle .sheet {
    padding-bottom: 22px;
  }
  .menu .shade {
    background: transparent;
  }
  .hold {
    position: fixed;
    filter: drop-shadow(0 18px 36px rgba(0, 0, 0, 0.6));
  }
  .panel {
    display: flex;
    flex-direction: column;
    max-height: var(--room);
    border-radius: 20px;
    background: #262629;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.12);
  }
  .panel.up {
    flex-direction: column-reverse;
  }
  .panel.bare {
    position: relative;
  }
  /* One piece with the panel: the same color, and its edge carried round the point. */
  .tip {
    position: absolute;
    top: -7px;
    width: 14px;
    height: 14px;
    margin-left: -7px;
    background: inherit;
    border-radius: 3px 0 0;
    box-shadow: inset 1px 1px 0 rgba(255, 255, 255, 0.12);
    /* Not `transform`: the opening animation sets that. */
    rotate: 45deg;
  }
  .up .tip {
    top: auto;
    bottom: -7px;
    rotate: 225deg;
  }
  .panel h2 {
    flex: none;
    display: flex;
    align-items: center;
    margin: 0;
    padding: 0 calc(var(--icon) + 4px) 0 20px;
    font-size: var(--t-small);
    font-weight: 600;
    color: #b8b4ac;
  }
  .panel h2.end {
    padding: 0 20px 0 calc(var(--icon) + 4px);
  }
  .panel h2 span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .icon {
    position: absolute;
    display: grid;
    pointer-events: none;
  }
  .body {
    min-height: 0;
    overflow: auto;
    overscroll-behavior: contain;
    padding: 0 6px 6px;
  }
  .up .body {
    padding: 6px 6px 0;
  }
  .bare .body {
    padding: 6px;
  }
  .body :global(.row) {
    min-height: 46px;
    padding: 6px 14px;
    border: 0;
    border-radius: 14px;
    gap: 13px;
    font-size: var(--t-text);
    transition: background-color 0.15s;
  }
  .body :global(button.row > svg:first-child) {
    flex: none;
    color: #c9c6c0;
  }
  .body :global(button.row:active),
  .body :global(button.row:focus-visible) {
    background: rgba(255, 255, 255, 0.1);
  }
  @media (hover: hover) {
    .body :global(button.row:hover) {
      background: rgba(255, 255, 255, 0.1);
    }
  }
  /* What cannot be taken back stands apart, in red. */
  .body :global(.row.bad),
  .body :global(.row.bad > svg:first-child) {
    color: #ff7d6b;
  }
  .body :global(.row.bad:not(:first-child)) {
    margin-top: 11px;
    overflow: visible;
    position: relative;
  }
  .body :global(.row.bad:not(:first-child))::before {
    content: '';
    position: absolute;
    left: 14px;
    right: 14px;
    top: -6px;
    height: 1px;
    background: rgba(255, 255, 255, 0.1);
  }
  .grab {
    position: absolute;
    top: 9px;
    left: calc(50% - 19px);
    width: 38px;
    height: 5px;
    border-radius: 3px;
    background: rgba(255, 255, 255, 0.24);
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
