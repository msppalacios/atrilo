<script lang="ts" module>
  // Where the highlight was, so it slides from there on the next screen.
  let last = -1
</script>

<script lang="ts">
  import { Library, MessageCircle, Quote, Search, Waves, X } from '@lucide/svelte'
  import { go } from '../lib/router.svelte'
  import { wants } from '../lib/app.svelte'

  import { flushSync, untrack } from 'svelte'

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
  let now = $derived(tabs.findIndex((t) => t.path === on))
  let shown = $state(untrack(() => (last < 0 ? now : last)))
  $effect(() => {
    const to = now
    // A frame at the old place first, or there is nothing to slide from.
    requestAnimationFrame(() => requestAnimationFrame(() => (shown = to)))
    last = to
  })
</script>

<div class="fade"></div>
<nav class:searching>
  <div class="gl bar">
    <div class="tabs" inert={searching}>
      {#if shown >= 0}<i style="width:calc(100% / {tabs.length});transform:translateX({shown * 100}%)"></i>{/if}
      {#each tabs as { path, name, Icon } (path)}
        <a href={path} class:on={on === path} aria-label={name} aria-current={on === path ? 'page' : undefined} onclick={(e) => { e.preventDefault(); go(path) }}>
          <Icon size={25} strokeWidth={2} />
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
  {#if act}
    <button class="rnd gl context" aria-label={act.name} onclick={act.run}><act.Icon size={24} /></button>
  {:else if query !== undefined}
    <button class="rnd gl context" aria-label={searching ? 'Close search' : 'Search'} onclick={() => (searching ? close() : open())}>
      <span class="look"><Search size={24} /></span><span class="shut"><X size={24} /></span>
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
    transition: height 0.32s var(--ease-drawer);
  }
  /* One fades into the other while the bar grows or shrinks around them. */
  .tabs,
  .find {
    position: absolute;
    inset: var(--pad);
    display: flex;
    transition: opacity 0.22s var(--ease-out);
  }
  .find,
  .searching .tabs {
    opacity: 0;
  }
  .searching .find {
    opacity: 1;
  }
  i {
    position: absolute;
    inset: 0 auto 0 0;
    border-radius: 27px;
    background: var(--sel);
    transition: transform 0.28s var(--ease-drawer);
  }
  a {
    position: relative;
    flex: 1;
    border-radius: 27px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #c4c1bb;
    transition: color 0.25s;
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
    font-size: 18px;
  }
  .context {
    position: relative;
    width: 64px;
    height: 64px;
    border-radius: 32px;
    transition: width 0.32s var(--ease-drawer), height 0.32s var(--ease-drawer);
  }
  .context span {
    position: absolute;
    display: flex;
    transition: opacity 0.22s var(--ease-out), transform 0.32s var(--ease-drawer);
  }
  .shut,
  .searching .look {
    opacity: 0;
    transform: rotate(-45deg) scale(0.7);
  }
  .searching .shut {
    opacity: 1;
    transform: none;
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
    nav.searching {
      max-width: 640px;
    }
    .searching .bar,
    .searching .context {
      height: 60px;
    }
    .searching .context {
      width: 60px;
    }
  }
</style>
