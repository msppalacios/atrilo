<script lang="ts">
  import { Download } from '@lucide/svelte'
  import { get, post } from '../lib/api'
  import { at } from '../lib/base'
  import { size } from '../lib/format'
  import { computer, place } from '../lib/place'
  import { oops } from '../lib/toast.svelte'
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

  // What a backup would hold now, and what the last one does not have.
  type Holds = { books: number; kept: number; chats: number; accounts: number }
  type About = { bytes: number; last: number; all: Holds; new: Holds }
  let about = $state<About>()
  const look = () => get<About>('/backup/about').then((a) => (about = a))
  look().catch(oops)

  const count = (n: number, one: string, many = one + 's') => (n ? [`${n.toLocaleString('en-US')} ${n === 1 ? one : many}`] : [])
  const list = (h: Holds) => [...count(h.books, 'book'), ...count(h.kept, 'kept line'), ...count(h.chats, 'chat')]
  const days = (t: number) => Math.round((new Date(new Date().toDateString()).getTime() - new Date(new Date(t * 1000).toDateString()).getTime()) / 864e5)
  // The server's clock can be ahead of this one.
  let age = $derived(about?.last ? Math.max(0, days(about.last)) : 0)
  let when = $derived(!about?.last ? 'No backup yet' : age === 0 ? 'Backed up today' : age === 1 ? 'Backed up yesterday' : `Backed up ${age} days ago`)
  let missing = $derived(about ? list(about.last ? about.new : about.all) : [])
  let says = $derived(!about ? '' : !missing.length ? (about.last ? 'Everything you have is in it.' : 'Nothing to back up yet.') : missing.join(', ') + (about.last ? ' since then' : ''))

  // The browser saves the file; the date changes once all of it was sent.
  let saving = $state(false)
  function save() {
    const was = about?.last
    let tries = 0
    saving = true
    const watch = setInterval(async () => {
      await look().catch(() => {})
      if (about?.last === was && ++tries < 600) return
      clearInterval(watch)
      saving = false
    }, 1000)
  }
</script>

<main class="page plain">
  <Head title="Backup and moving" fallback="/settings" />
  <p class="mut lead">One file with every account, book, highlight and chat.</p>

  <section class="safe">
    <div class="grow">
      {#if about}<strong>{when}</strong><span class="mut">{says}</span>{/if}
    </div>
    <a class="btn s" href={at('/api/backup')} download onclick={save}><Download size={16} />{saving ? 'Saving' : 'Back up now'}{#if about && !saving}<small>{size(about.bytes)}</small>{/if}</a>
  </section>

  <div class="row tip"><span class="grow">To restore it<br /><small class="mut">{computer() ? 'Install Atrilo, choose On this computer, then restore a backup.' : 'Set up a new server. When it asks you to make your account, enter the setup code and restore a backup.'} The file opens every account, so keep it private.</small></span></div>

  <h2>Move to a server</h2>
  {#if moved}
    <p role="status" class="mut">Your library is on the new server. Sign in there with the same name and password. This {place()} keeps its copy until you remove it.</p>
  {:else if busy && sent?.records}
    <div role="status">
      {#each [{ name: 'Highlights, chats and places', value: 'Sent', part: 1 }, { name: 'Books', value: `${sent.books} of ${sent.total}`, part: sent.total ? sent.books / sent.total : 1 }] as row (row.name)}
        <div class="going">
          <p><span>{row.name}</span><span class="mut">{row.value}</span></p>
          <div class="bar"><i style:width="{row.part * 100}%"></i></div>
        </div>
      {/each}
      <p class="mut">Keep reading. This page shows when your library has arrived.</p>
    </div>
  {:else}
    <p class="mut">Start Atrilo on the new server. Enter its address here with the setup code from its log, and your library is sent over.</p>
    <form onsubmit={move}>
      <label class="field"><span>Server address</span><input bind:value={address} required placeholder="books.example.com" autocapitalize="none" spellcheck="false" /></label>
      <label class="field"><span>Setup code</span><input bind:value={code} required autocapitalize="characters" autocomplete="off" spellcheck="false" /></label>
      <button class="btn g s" disabled={busy}>{busy ? 'Moving' : 'Move my library'}</button>
      {#if problem}<p class="warn" role="alert">{problem}</p>{/if}
    </form>
  {/if}
</main>

<style>
  .safe {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 16px;
    padding: 16px 16px 16px 20px;
    min-height: 72px;
    border-radius: 20px;
    background: var(--s1);
  }
  .safe .grow {
    flex: 1;
    min-width: 200px;
    display: grid;
    gap: 1px;
  }
  .safe .mut {
    font-size: var(--t-small);
  }
  strong {
    font-weight: 600;
  }
  .btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    text-decoration: none;
  }
  .btn small {
    font-size: var(--t-small);
    opacity: 0.6;
  }
  .tip {
    margin-top: 12px;
  }
  h2 {
    font-size: var(--t-head);
    font-weight: 600;
    letter-spacing: -0.02em;
    margin: 34px 0 6px;
  }
  h2 + p {
    font-size: var(--t-label);
    max-width: 40em;
  }
  form {
    display: grid;
    gap: 14px 24px;
    margin-top: 16px;
  }
  .going {
    padding: 14px 0;
  }
  .going p {
    display: flex;
    justify-content: space-between;
    margin: 0 0 10px;
  }
  .bar {
    height: 4px;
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
  .warn {
    color: #ffb4a0;
  }
  @media (min-width: 900px) {
    form {
      grid-template-columns: 1.5fr 1fr;
    }
    form .btn {
      justify-self: start;
      margin-top: 6px;
    }
    .warn {
      grid-column: 1 / -1;
    }
  }
</style>
