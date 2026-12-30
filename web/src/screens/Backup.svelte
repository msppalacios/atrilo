<script lang="ts">
  import { post } from '../lib/api'
  import { at } from '../lib/base'
  import { hosting } from '../lib/shell'
  import Head from '../ui/Head.svelte'

  let address = $state('')
  let code = $state('')
  let busy = $state(false)
  let moved = $state(false)
  let problem = $state('')

  async function move(e: SubmitEvent) {
    e.preventDefault()
    busy = true
    problem = ''
    try {
      await post('/move', { address, code })
      moved = true
    } catch (e) {
      problem = (e as Error).message
    } finally {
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
  form {
    display: grid;
    gap: 10px;
    margin-top: 12px;
  }
  .warn {
    color: #ffb4a0;
  }
</style>
