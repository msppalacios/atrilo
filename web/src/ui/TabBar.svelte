<script lang="ts">
  import { AudioLines, Bookmark, Library, MessageCircle, Search, SquarePen } from '@lucide/svelte'
  import { go } from '../lib/router.svelte'
  import { wants } from '../lib/app.svelte'

  let { on, action }: { on: string; action: () => void } = $props()
  let tabs = $derived(
    [
      { path: '/', name: 'Library', Icon: Library, show: true },
      { path: '/chats', name: 'Chats', Icon: MessageCircle, show: wants.chat },
      { path: '/kept', name: 'Kept', Icon: Bookmark, show: true },
      { path: '/voices', name: 'Voices', Icon: AudioLines, show: wants.voice },
    ].filter((t) => t.show),
  )
</script>

<div class="fade"></div>
<nav>
  <div class="gl bar">
    {#each tabs as { path, name, Icon } (path)}
      <a href={path} class:on={on === path} aria-label={name} aria-current={on === path ? 'page' : undefined} onclick={(e) => { e.preventDefault(); go(path) }}>
        <Icon size={25} strokeWidth={2} />
      </a>
    {/each}
  </div>
  <button class="rnd gl context" aria-label={on === '/chats' ? 'New chat' : 'Search'} onclick={action}>
    {#if on === '/chats'}<SquarePen size={24} />{:else}<Search size={24} />{/if}
  </button>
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
    bottom: var(--bot);
    display: flex;
    gap: 10px;
    z-index: 10;
    max-width: 460px;
    margin: 0 auto;
  }
  .bar {
    flex: 1;
    height: 64px;
    border-radius: 32px;
    display: flex;
    padding: 5px;
  }
  a {
    flex: 1;
    border-radius: 27px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #c4c1bb;
    transition: background 0.25s, color 0.25s;
  }
  a.on {
    background: var(--sel);
    color: var(--fg);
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
      top: 22px;
      bottom: auto;
      width: 320px;
      left: 0;
      right: 0;
    }
    .bar {
      height: 48px;
      padding: 4px;
    }
    .context {
      width: 48px;
      height: 48px;
    }
  }
</style>
