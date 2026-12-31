<script lang="ts">
  // In a window, the parts of Settings sit beside the one that is open.
  import { BookOpen, ChevronLeft, Gauge, HardDrive, Info, MessageCircle, RefreshCw, Search, Smartphone, User, Users, AudioLines } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app } from '../lib/app.svelte'
  import { go, route } from '../lib/router.svelte'
  import { hosting } from '../lib/shell'
  import type { Updates } from '../lib/types'
  import { notices } from '../lib/updates'

  // A dot beside Updates when there is one to install.
  let waiting = $state(false)
  get<Updates>('/updates').then((u) => (waiting = notices(u).length > 0)).catch(() => {})

  let query = $state('')
  const here = $derived(route.path === '/settings' ? '/settings/profile' : route.path)
  const owner = $derived(!!app.user?.owner)
  // Each part: where, name, icon, shown, and other words it answers to.
  let groups = $derived(
    (
      [
        ['You', [
          ['/settings/profile', 'Profile', User, true, 'account password devices sign out'],
          ['/settings/reading', 'Reading', BookOpen, true, 'text size color theme talking short chapters days daily goal'],
        ]],
        ['Models', [
          ['/settings/voice', 'Voice', AudioLines, true, 'narrator download storage elevenlabs openai key'],
          ['/settings/chat', 'Chat', MessageCircle, true, 'model key cloudflare ollama'],
          ['/settings/spending', 'Spending', Gauge, true, 'usage cost'],
        ]],
        [hosting ? 'This computer' : 'This server', [
          ['/settings/people', 'People', Users, owner, 'invite family'],
          ['/settings/phone', 'Phone', Smartphone, hosting && owner, 'away from home background running closed'],
          ['/settings/backup', 'Backup and moving', HardDrive, owner, 'server restore download'],
          ['/settings/updates', 'Updates', RefreshCw, true, 'version new'],
        ]],
        ['Atrilo', [['/settings/credits', 'Credits', Info, true, 'licenses sounds']]],
      ] as const
    )
      .map(([name, parts]) => ({
        name,
        parts: parts.filter(([, label, , shown, words]) => shown && `${label} ${words}`.toLowerCase().includes(query.trim().toLowerCase())),
      }))
      .filter((g) => g.parts.length),
  )
</script>

<nav aria-label="Settings">
  <button class="part" onclick={() => go('/')}><ChevronLeft size={18} />Library</button>
  <label class="find"><Search size={16} /><input type="search" bind:value={query} placeholder="Search settings" aria-label="Search settings" /></label>
  {#each groups as g (g.name)}
    <p class="mut">{g.name}</p>
    {#each g.parts as [path, label, Icon] (path)}
      <button class="part" class:on={here === path} aria-current={here === path ? 'page' : undefined} onclick={() => go(path, true)}>
        <Icon size={18} />{label}{#if waiting && path === '/settings/updates'}<i aria-label="ready"></i>{/if}
      </button>
    {/each}
  {:else}
    <p class="mut">Nothing matches.</p>
  {/each}
</nav>

<style>
  nav {
    display: none;
  }
  @media (min-width: 900px) {
    nav {
      display: flex;
      flex-direction: column;
      gap: 2px;
      position: fixed;
      top: 0;
      bottom: 0;
      left: 0;
      width: 260px;
      padding: calc(var(--top) + 44px) 14px 24px;
      overflow: auto;
      background: #0b0b0c;
      border-right: 1px solid var(--line);
      z-index: 1;
    }
  }
  .part {
    display: flex;
    align-items: center;
    gap: 12px;
    flex: none;
    height: 36px;
    padding: 0 10px;
    border-radius: 9px;
    font-size: 15px;
    text-align: left;
    color: #c9c6c0;
    transition: background 0.15s;
  }
  .part.on {
    background: rgba(255, 255, 255, 0.11);
    color: var(--fg);
    font-weight: 500;
  }
  @media (hover: hover) {
    .part:hover:not(.on) {
      background: rgba(255, 255, 255, 0.05);
    }
  }
  .find {
    display: flex;
    align-items: center;
    gap: 10px;
    flex: none;
    height: 36px;
    margin-top: 8px;
    padding: 0 10px;
    border-radius: 10px;
    border: 1px solid var(--line);
    background: rgba(255, 255, 255, 0.05);
    color: var(--mut);
  }
  .find input {
    min-width: 0;
    width: 100%;
    font-size: 14.5px;
  }
  p {
    font-size: 12.5px;
    font-weight: 600;
    margin: 20px 10px 4px;
  }
  i {
    width: 7px;
    height: 7px;
    margin-left: auto;
    border-radius: 4px;
    background: var(--acc);
  }
</style>
