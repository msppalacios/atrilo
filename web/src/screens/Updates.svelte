<script lang="ts">
  import { Download } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app } from '../lib/app.svelte'
  import type { Updates } from '../lib/types'
  import { notices, type Notice } from '../lib/updates'
  import Head from '../ui/Head.svelte'

  let ready = $state<Notice[]>([])
  let page = $state('')
  let checking = $state(false)
  let state = $state('')
  let at = $state(localStorage.getItem('checked') ?? '')

  async function load(now: boolean) {
    checking = now
    try {
      const u = await get<Updates>(now ? '/updates?now' : '/updates')
      ready = notices(u)
      page = u.page ?? ''
      if (!now) return
      if (u.failed) state = 'Could not check. Try again later.'
      else {
        state = ready.length ? '' : 'Atrilo is up to date.'
        at = new Date().toISOString()
        localStorage.setItem('checked', at)
      }
    } catch {
      if (now) state = 'Could not check. Try again later.'
    } finally {
      checking = false
    }
  }
  load(false)

  let last = $derived(at ? `Last checked ${new Date(at).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })}.` : '')
</script>

<main class="page plain">
  <Head title="Updates" fallback="/settings" />
  <p class="mut lead">New versions install over this one. Your books and notes stay.</p>

  {#each ready as n (n.title + n.how)}
    <div class="card gl in">
      <span class="icon"><Download size={22} /></span>
      <span class="grow"><strong>{n.title}</strong><small class="mut">{n.how}</small></span>
      {#if n.action}<a class="btn s" href={n.action.href} target={n.action.href.startsWith('https:') ? '_blank' : undefined} rel="noreferrer noopener">{n.action.label}</a>{/if}
    </div>
  {/each}

  <div class="row">
    <span class="grow">Version {app.version}<br /><small class="mut" role="status">{state || last}</small></span>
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
  .lead {
    margin-bottom: 18px;
  }
  .card {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 16px;
    border-radius: 18px;
    padding: 18px 20px;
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
    width: 46px;
    height: 46px;
    border-radius: 23px;
    background: var(--acc);
    color: #000;
  }
</style>
