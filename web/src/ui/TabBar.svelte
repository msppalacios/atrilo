<script lang="ts" module>
  // Where the highlight was, so it slides from there on the next screen.
  let last = -1
</script>

<script lang="ts">
  import { AudioLines, Bookmark, Library, MessageCircle, Search, SquarePen, X } from '@lucide/svelte'
  import { go } from '../lib/router.svelte'
  import { wants } from '../lib/app.svelte'

  import { untrack } from 'svelte'

  // With query, the round button opens a search field where the tabs are. With
  // action, it does that. With neither, there is no button.
  let { on, action, query = $bindable(), searching = $bindable(false) }: { on: string; action?: () => void; query?: string; searching?: boolean } = $props()
  const close = () => ((searching = false), (query = ''))
  let tabs = $derived(
    [
      { path: '/', name: 'Library', Icon: Library, show: true },
      { path: '/chats', name: 'Chats', Icon: MessageCircle, show: wants.chat },
      { path: '/kept', name: 'Kept', Icon: Bookmark, show: true },
      { path: '/voices', name: 'Voices', Icon: AudioLines, show: wants.voice },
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
<nav>
  {#if searching}
    <div class="gl find in">
      <Search size={20} />
      <!-- svelte-ignore a11y_autofocus -->
      <input bind:value={query} placeholder="Search" aria-label="Search" autofocus onkeydown={(e) => e.key === 'Escape' && close()} />
    </div>
    <button class="rnd gl context" aria-label="Close search" onclick={close}><X size={24} /></button>
  {:else}
    <div class="gl bar">
      {#if shown >= 0}<i style="width:calc((100% - 2 * var(--pad)) / {tabs.length});transform:translateX({shown * 100}%)"></i>{/if}
      {#each tabs as { path, name, Icon } (path)}
        <a href={path} class:on={on === path} aria-label={name} aria-current={on === path ? 'page' : undefined} onclick={(e) => { e.preventDefault(); go(path) }}>
          <Icon size={25} strokeWidth={2} />
        </a>
      {/each}
    </div>
    {#if action}
      <button class="rnd gl context" aria-label="New chat" onclick={action}><SquarePen size={24} /></button>
    {:else if query !== undefined}
      <button class="rnd gl context" aria-label="Search" onclick={() => (searching = true)}><Search size={24} /></button>
    {/if}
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
    view-transition-name: tabs;
    position: fixed;
    left: 16px;
    right: 16px;
    bottom: var(--bot);
    display: flex;
    gap: 10px;
    z-index: 10;
    max-width: 460px;
    margin: 0 auto;
  }
  .bar {
    --pad: 5px;
    position: relative;
    flex: 1;
    height: 64px;
    border-radius: 32px;
    display: flex;
    padding: var(--pad);
  }
  i {
    position: absolute;
    top: var(--pad);
    bottom: var(--pad);
    left: var(--pad);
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
    flex: 1;
    height: 64px;
    border-radius: 32px;
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 0 22px;
    min-width: 0;
  }
  .find input {
    flex: 1;
    min-width: 0;
    font-size: 17px;
  }
  .context {
    width: 64px;
    height: 64px;
    border-radius: 32px;
  }
  @media (min-width: 900px) {
    .fade {
      display: none;
    }
    nav {
      top: var(--row);
      bottom: auto;
      width: 320px;
      left: 0;
      right: 0;
    }
    .bar {
      --pad: 4px;
      height: 48px;
    }
    .find {
      height: 48px;
    }
    .context {
      width: 48px;
      height: 48px;
    }
  }
</style>
