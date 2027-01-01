<script lang="ts" module>
  import type { X } from '@lucide/svelte'

  // Where the highlight was, so it slides from there on the next screen.
  let last = -1
  // What the round button showed, so it turns from that into what it shows here.
  let lastFace: typeof X | undefined
</script>

<script lang="ts">
  import { Library, MessageCircle, Quote, Search, Waves, X as Shut } from '@lucide/svelte'
  import { go } from '../lib/router.svelte'
  import { tabsIn, tabsOut } from '../lib/motion'
  import { wants } from '../lib/app.svelte'
  import { noisy } from '../lib/player.svelte'
  import WavesIcon from './WavesIcon.svelte'

  import { flushSync, untrack } from 'svelte'
  import { cubicOut } from 'svelte/easing'

  // With query, the round button turns the tabs into a search field. With
  // act, it does that.
  let { on, act, query = $bindable(), searching = $bindable(false) }: { on: string; act?: { name: string; Icon: typeof X; run: () => void }; query?: string; searching?: boolean } = $props()
  let field = $state<HTMLInputElement>()
  let typed = $state('')
  function open() {
    typed = ''
    flushSync(() => (searching = true))
    // Within the press, or a phone keeps its keyboard down.
    field?.focus()
  }
  function close() {
    searching = false
    query = ''
    field?.blur()
  }
  let tabs = $derived(
    [
      { path: '/', name: 'Library', Icon: Library, show: true },
      { path: '/chats', name: 'Chats', Icon: MessageCircle, show: wants.chat },
      { path: '/kept', name: 'Kept', Icon: Quote, show: true },
      { path: '/sounds', name: 'Soundscapes', Icon: Waves, show: true },
    ].filter((t) => t.show),
  )
  let face = $derived(act ? act.Icon : query === undefined ? undefined : searching ? Shut : Search)
  let shownFace = $state.raw(untrack(() => lastFace ?? face))
  const turn = (_: Element) => ({ duration: 240, easing: cubicOut, css: (t: number) => `opacity:${t};transform:scale(${0.5 + t / 2}) rotate(${(1 - t) * -40}deg)` })
  let now = $derived(tabs.findIndex((t) => t.path === on))
  let shown = $state(untrack(() => (last < 0 ? now : last)))
  $effect(() => {
    const to = now
    // A frame at the old place first, or there is nothing to slide from.
    requestAnimationFrame(() => requestAnimationFrame(() => (shown = to)))
    last = to
  })
  $effect(() => {
    const to = face
    if (lastFace === undefined || searching) shownFace = to
    else requestAnimationFrame(() => requestAnimationFrame(() => (shownFace = to)))
    lastFace = to
  })
</script>

<div class="fade" in:tabsIn|global out:tabsOut|global></div>
<nav class:searching in:tabsIn|global out:tabsOut|global>
  <div class="gl bar">
    <div class="tabs" inert={searching}>
      {#if shown >= 0}<i style="width:calc(100% / {tabs.length});transform:translateX({shown * 100}%)"></i>{/if}
      {#each tabs as { path, name, Icon } (path)}
        <a href={path} class:on={on === path} aria-label={name} aria-current={on === path ? 'page' : undefined} onclick={(e) => { e.preventDefault(); go(path) }}>
          {#if path === '/sounds'}<WavesIcon size={25} moving={noisy()} />{:else}<Icon size={25} strokeWidth={2} />{/if}
        </a>
      {/each}
    </div>
    {#if query !== undefined}
      <label class="find" inert={!searching}>
        <Search size={21} />
        <input bind:this={field} bind:value={typed} oninput={() => (query = typed)} placeholder="Search" aria-label="Search" onkeydown={(e) => e.key === 'Escape' && close()} />
      </label>
    {/if}
  </div>
  {#if face}
    <button class="rnd gl context" aria-label={act?.name ?? (searching ? 'Close search' : 'Search')} onclick={() => (act ? act.run() : searching ? close() : open())}>
      {#key shownFace}{@const Icon = shownFace}<span in:turn out:turn>{#if Icon}<Icon size={24} />{/if}</span>{/key}
    </button>
  {/if}
</nav>

<style>
  .fade {
    position: fixed;
    left: 0;
    right: 0;
    bottom: 0;
    height: 128px;
    background: linear-gradient(transparent, var(--bg) 82%);
    pointer-events: none;
    z-index: 8;
  }
  nav {
    position: fixed;
    left: 16px;
    right: 16px;
    bottom: var(--rest);
    display: flex;
    gap: 10px;
    z-index: 10;
    max-width: 460px;
    margin: 0 auto;
    transition: max-width 0.32s var(--ease-drawer), bottom 0.25s var(--ease-out);
  }
  nav.searching {
    bottom: var(--bot);
    touch-action: none;
  }
  .bar {
    --pad: 5px;
    position: relative;
    flex: 1;
    min-width: 0;
    height: 64px;
    border-radius: 32px;
    overflow: hidden;
  }
  /* One fades into the other while the bar grows around them. The tabs keep their
     size and place meanwhile, or they would be seen to stretch. */
  .tabs,
  .find {
    position: absolute;
    inset: var(--pad);
    display: flex;
    transition: opacity 0.2s var(--ease-out) 0.1s;
  }
  .find,
  .searching .tabs {
    opacity: 0;
    transition: opacity 0.12s var(--ease-out);
  }
  .searching .find {
    opacity: 1;
    transition: opacity 0.22s var(--ease-out) 0.12s;
  }
  i {
    position: absolute;
    inset: 0 auto 0 0;
    border-radius: 27px;
    background: var(--sel);
    transition: transform 0.42s cubic-bezier(0.3, 1.25, 0.4, 1);
  }
  a {
    position: relative;
    flex: 1;
    border-radius: 27px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #c4c1bb;
    transition: color 0.25s, transform 0.16s var(--ease-out);
  }
  a:active {
    transform: scale(0.88);
  }
  a.on {
    color: var(--fg);
  }
  .find {
    align-items: center;
    gap: 14px;
    padding: 0 18px;
  }
  .find input {
    flex: 1;
    min-width: 0;
    height: 100%;
    font-size: var(--t-large);
  }
  .context {
    position: relative;
    width: 64px;
    height: 64px;
    border-radius: 32px;
  }
  .context span {
    position: absolute;
    display: flex;
  }
  @media (min-width: 900px) {
    .fade {
      display: none;
    }
    nav {
      top: var(--row);
      bottom: auto;
      max-width: 320px;
      left: 0;
      right: 0;
    }
    .bar {
      --pad: 4px;
      height: 48px;
    }
    .context {
      width: 48px;
      height: 48px;
    }
    .tabs {
      left: 50%;
      right: auto;
      width: calc(320px - 48px - 10px - 2 * var(--pad));
      translate: -50% 0;
    }
    nav.searching {
      max-width: 640px;
    }
  }
</style>
