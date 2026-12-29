<script lang="ts">
  // In a window, the parts of Settings sit beside the one that is open.
  import { app } from '../lib/app.svelte'
  import { go, route } from '../lib/router.svelte'
  import { hosting } from '../lib/shell'

  let parts = $derived(
    (
      [
        ['/settings/profile', 'You', true],
        ['/settings', 'Reading', true],
        ['/settings/services', 'Voice and chat', true],
        ['/settings/people', 'People', !!app.user?.owner],
        ['/settings/phone', 'Phone', hosting && !!app.user?.owner],
        ['/settings/backup', 'Backup', !!app.user?.owner],
        ['/settings/credits', 'Credits', true],
      ] as const
    ).filter((p) => p[2]),
  )
</script>

<nav aria-label="Settings">
  <p class="disp">Settings</p>
  {#each parts as [path, label] (path)}
    <button class:on={route.path === path} aria-current={route.path === path ? 'page' : undefined} onclick={() => go(path, true)}>{label}</button>
  {/each}
</nav>

<style>
  nav {
    display: none;
  }
  @media (min-width: 900px) {
    nav {
      display: grid;
      justify-items: start;
      position: fixed;
      top: 96px;
      left: 40px;
      width: 180px;
      z-index: 1;
    }
  }
  p {
    font-size: 30px;
    margin-bottom: 18px;
  }
  button {
    color: var(--mut);
    padding: 7px 0;
    transition: color 0.2s;
  }
  button.on {
    color: var(--fg);
  }
</style>
