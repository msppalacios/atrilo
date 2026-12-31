<script lang="ts">
  import { get, post } from '../lib/api'
  import { at } from '../lib/base'
  import { hosting } from '../lib/shell'
  import Head from '../ui/Head.svelte'

  let address = $state('')
  let code = $state('')
  let busy = $state(false)
  let moved = $state(false)
  let problem = $state('')
  let sent = $state<{ records: boolean; books: number; total: number }>()

  async function move(e: SubmitEvent) {
    e.preventDefault()
    busy = true
    problem = ''
    sent = undefined
    const watch = setInterval(async () => {
      const now = await get<typeof sent | null>('/move').catch(() => null)
      if (busy && now) sent = now
    }, 500)
    try {
      await post('/move', { address, code })
      moved = true
    } catch (e) {
      problem = (e as Error).message
    } finally {
      clearInterval(watch)
      busy = false
    }
  }
</script>

<main class="page plain">
  <Head title="Backup and moving" fallback="/settings" />
  <p class="mut">Every account, its books, notes and chats in one file. Keep it private.</p>
  <a class="btn" href={at('/api/backup')} download>Download a backup</a>

  <h2 class="disp">Move to a server</h2>
  <p class="mut">Start Atrilo on the new server, then enter its address and setup code.</p>
  {#if moved}
    <p role="status">Your library is on the new server. Sign in there with the same name and password. This {hosting ? 'computer' : 'server'} keeps its copy until you remove it.</p>
  {:else if busy && sent?.records}
    <div role="status">
      <h3>Moving your library</h3>
      {#each [{ name: 'Highlights, chats and places', value: 'Sent', part: 1 }, { name: 'Books', value: `${sent.books} of ${sent.total}`, part: sent.total ? sent.books / sent.total : 1 }] as row (row.name)}
        <div class="row">
          <p><span>{row.name}</span><span class="mut">{row.value}</span></p>
          <div class="bar"><i style:width="{row.part * 100}%"></i></div>
        </div>
      {/each}
      <p class="mut">Keep reading. This page shows when your library has arrived.</p>
    </div>
  {:else}
    <form onsubmit={move}>
      <label class="field"><span>Server address</span><input bind:value={address} required placeholder="books.example.com" autocapitalize="none" spellcheck="false" /></label>
      <label class="field"><span>Setup code, shown by the new server</span><input bind:value={code} required autocapitalize="characters" autocomplete="off" spellcheck="false" /></label>
      {#if problem}<p class="warn" role="alert">{problem}</p>{/if}
      <button class="btn" disabled={busy}>{busy ? 'Moving your library…' : 'Move my library'}</button>
    </form>
  {/if}
</main>

<style>
  a.btn {
    margin-top: 16px;
    text-decoration: none;
  }
  h2 {
    font-size: 24px;
    margin: 36px 0 8px;
  }
  h3 {
    margin: 18px 0 4px;
  }
  .row {
    display: block;
    padding: 14px 0;
    border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  }
  .row p {
    display: flex;
    justify-content: space-between;
    margin: 0 0 10px;
  }
  .bar {
    height: 3px;
    background: rgba(255, 255, 255, 0.1);
    border-radius: 2px;
  }
  .bar i {
    display: block;
    height: 100%;
    background: #f1efeb;
    border-radius: 2px;
    transition: width 0.4s ease-out;
  }
  form {
    display: grid;
    gap: 10px;
    margin-top: 12px;
  }
  .warn {
    color: #ffb4a0;
  }
</style>
