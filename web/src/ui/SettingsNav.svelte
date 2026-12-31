<script lang="ts">
  // In a window, the parts of Settings sit beside the one that is open.
  import { BookOpen, Boxes, ChevronLeft, HardDrive, Info, RefreshCw, Search, Smartphone, User, Users, AudioLines } from '@lucide/svelte'
  import { untrack } from 'svelte'
  import { calm } from '../lib/motion'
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
        ['Read and ask', [
          ['/settings/voice', 'Voices', AudioLines, true, 'voice narrator download hide preview'],
          ['/settings/models', 'Models', Boxes, true, 'chat key service cloudflare ollama elevenlabs openai usage spending cost limit storage'],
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

  // The mark slides to the part that opens, and that part's icon is drawn afresh.
  let nav: HTMLElement
  let mark = $state({ y: 0, on: false })
  function draw(button: HTMLElement) {
    if (calm()) return
    for (const el of button.querySelectorAll<SVGGeometryElement>('svg > *')) {
      const long = el.getTotalLength?.() ?? 0
      if (long) el.animate({ strokeDasharray: [`0 ${long}`, `${long} ${long}`] }, { duration: 560, easing: 'cubic-bezier(.5,0,.1,1)' })
    }
  }
  let drawn = ''
  $effect(() => {
    void groups
    const button = nav.querySelector<HTMLElement>(`[data-part="${here}"]`)
    const y = untrack(() => mark.y)
    mark = button ? { y: button.offsetTop, on: true } : { y, on: false }
    if (button && drawn && drawn !== here) draw(button)
    drawn = here
  })
</script>

<nav aria-label="Settings" bind:this={nav}>
  <span class="mark" class:shown={mark.on} style="transform:translateY({mark.y}px)"></span>
  <button class="part" onclick={() => go('/')}><ChevronLeft size={18} />Library</button>
  <label class="find"><Search size={16} /><input type="search" bind:value={query} placeholder="Search settings" aria-label="Search settings" /></label>
  {#each groups as g (g.name)}
    <p class="mut">{g.name}</p>
    {#each g.parts as [path, label, Icon] (path)}
      <button class="part" data-part={path} class:on={here === path} aria-current={here === path ? 'page' : undefined} onclick={() => go(path, true)}>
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
    font-size: var(--t-label);
    text-align: left;
    color: #c9c6c0;
    transition: background 0.15s;
  }
  .mark {
    position: absolute;
    top: 0;
    left: 14px;
    right: 14px;
    height: 36px;
    border-radius: 9px;
    background: rgba(255, 255, 255, 0.11);
    opacity: 0;
    transition: transform 0.42s cubic-bezier(0.3, 1.2, 0.4, 1), opacity 0.2s;
  }
  .mark.shown {
    opacity: 1;
  }
  .part {
    position: relative;
  }
  .part.on {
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
    font-size: var(--t-small);
  }
  p {
    font-size: var(--t-note);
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
