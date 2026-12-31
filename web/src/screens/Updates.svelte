<script lang="ts">
  import { Download } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app } from '../lib/app.svelte'
  import type { Updates } from '../lib/types'
  import { notices, type Notice } from '../lib/updates'
  import Words from '../ui/Words.svelte'
  import Head from '../ui/Head.svelte'

  let ready = $state<Notice[]>([])
  let page = $state('')
  let checking = $state(false)
  let said = $state('')
  let at = $state(localStorage.getItem('checked') ?? '')

  async function load(now: boolean) {
    checking = now
    try {
      const u = await get<Updates>(now ? '/updates?now' : '/updates')
      ready = notices(u)
      page = u.page ?? ''
      if (!now) return
      if (u.failed) said = 'Could not check. Try again later.'
      else {
        said = ready.length ? '' : 'Atrilo is up to date.'
        at = new Date().toISOString()
        localStorage.setItem('checked', at)
      }
    } catch {
      if (now) said = 'Could not check. Try again later.'
    } finally {
      checking = false
    }
  }
  load(false)

  let last = $derived(at ? `Last checked ${new Date(at).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })}.` : '')
</script>

<main class="page plain">
  <div class="lead-in">
      <Head fallback="/settings" />
      <div class="about" class:checking>
        <h1 class="disp">Atrilo {#each [...app.version] as c, i (i)}<span style="--i:{i}">{c}</span>{/each}</h1>
        <p class="mut" role="status"><Words text={checking ? 'Looking for a new version' : ready.length ? 'A new version is ready.' : said || last || 'This is the version you have.'} /></p>
      </div>
      </div>

  {#each ready as n (n.title + n.how)}
    <div class="card gl in">
      <span class="icon"><Download size={18} /></span>
      <span class="grow"><strong>{n.title}</strong><small class="mut">{n.how}</small></span>
      {#if n.action}<a class="btn s" href={n.action.href} target={n.action.href.startsWith('https:') ? '_blank' : undefined} rel="noreferrer noopener">{n.action.label}</a>{/if}
    </div>
  {/each}

  <div class="row">
    <span class="grow">Look for a new version<br /><small class="mut">New versions install over this one. Your books and notes stay.</small></span>
    <button class="btn g s" disabled={checking} onclick={() => load(true)}>{checking ? 'Checking' : 'Check now'}</button>
  </div>
  {#if page}
    <a class="row" href={page} target="_blank" rel="noreferrer noopener">
      <span class="grow">What’s new<br /><small class="mut">Read what changed in each version.</small></span>
      <span class="val">Open</span>
    </a>
  {/if}
</main>

<style>
  .about {
    padding-top: 0;
  }
  .about h1 {
    font-size: var(--t-title);
    line-height: 1.05;
    margin: 0 0 12px;
  }
  .about h1 span {
    display: inline-block;
  }
  .checking h1 span {
    animation: look 1.1s var(--ease-in-out) calc(var(--i) * 0.09s) infinite;
  }
  @keyframes look {
    50% {
      transform: translateY(-0.09em);
      opacity: 0.55;
    }
  }
  .card {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 16px;
    border-radius: 20px;
    padding: 16px 16px 16px 20px;
    margin-bottom: 12px;
  }
  .card .grow {
    flex: 1;
    display: grid;
    min-width: 180px;
  }
  .icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border-radius: 18px;
    background: var(--acc);
    color: #000;
  }
</style>
