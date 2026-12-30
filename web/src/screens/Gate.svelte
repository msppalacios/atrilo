<script lang="ts">
  import { at as under } from '../lib/base'
  // Signed out: the opening, then setup, sign in or join.
  import { ChevronLeft, Eye, EyeOff } from '@lucide/svelte'
  import { post } from '../lib/api'
  import { app, boot } from '../lib/app.svelte'
  import { route } from '../lib/router.svelte'
  import { hosting, shell } from '../lib/shell'
  import Gradient from '../ui/Gradient.svelte'
  import Opening from '../ui/Opening.svelte'
  import Tour from '../ui/Tour.svelte'

  const MOBY = ['#032234', '#163c53', '#fe8a60', '#ffbe9e']

  const invite = route.path === '/join' ? route.hash.slice(1) : ''
  // The desktop apps pass the setup code along, so nobody has to copy it.
  const given = /^#code=([A-Z0-9-]+)$/.exec(route.hash)?.[1] ?? ''
  // The desktop app sends the person at this computer here to choose a new password.
  const reset = route.path === '/reset' ? route.hash.slice(1) : ''
  // Ways out that only the desktop app can offer.
  const ways = !!shell?.ways
  // Plain HTTP works, as on any self-hosted server. Say what it means, once.
  const secure = location.protocol === 'https:' || ['localhost', '127.0.0.1', '[::1]'].includes(location.hostname)

  // Someone invited, or sent here by a desktop app that has greeted them, goes straight on.
  let started = $state(!!invite || !!given || !!reset)
  // What Atrilo does, shown before the account is asked for.
  let toured = $state(started)
  let name = $state('')
  let password = $state('')
  let code = $state(given)
  let shown = $state(false)
  let error = $state('')
  let busy = $state(false)

  if (reset)
    post<{ name: string }>('/reset', { code: reset, password: '' }).then(
      (r) => (name = r.name),
      (e) => (error = e.message),
    )

  let making = $derived(app.setup || !!invite || !!reset)

  async function submit(e: Event) {
    e.preventDefault()
    error = ''
    busy = true
    try {
      if (app.setup) await post('/setup', { code, name, password })
      else if (reset) {
        await post('/reset', { code: reset, password })
        history.replaceState(null, '', '/')
        route.path = '/'
      } else if (invite) await post('/join', { invite, name, password })
      else await post('/login', { name, password })
      if (invite) history.replaceState(null, '', '/')
      await boot()
      if (invite) route.path = '/'
    } catch (e) {
      error = (e as Error).message
    } finally {
      busy = false
    }
  }

  let restoring = $state(false)
  async function restore(e: Event) {
    const input = e.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return
    error = ''
    if (!code) return void (error = 'Enter the setup code first.')
    restoring = true
    try {
      const res = await fetch(under('/api/restore'), { method: 'POST', body: file, headers: { 'X-Setup-Code': code } })
      if (!res.ok) throw new Error((await res.json().catch(() => null))?.error ?? 'That backup could not be restored.')
      location.reload()
    } catch (e) {
      error = (e as Error).message
      restoring = false
    }
  }
</script>

{#if app.setup && !started}
  <Opening onstart={() => (started = true)} />
{:else if app.setup && !toured}
  <div class="tour"><Tour done={() => (toured = true)} /></div>
{:else}
  <div class="form">
    <Gradient pal={MOBY} setup />
    <form class="in" onsubmit={submit}>
      {#if app.setup}
        <button type="button" class="rnd gl" aria-label="Back" onclick={() => (started = toured = false)}><ChevronLeft size={22} /></button>
        <h1 class="disp">Make it yours</h1>
        <p class="lead">You’re the owner. This account exists on your server and nowhere else.</p>
      {:else if invite}
        <h1 class="disp">You’re invited</h1>
        <p class="lead">Your library, chats and notes are yours alone.</p>
      {:else if reset}
        <h1 class="disp">New password</h1>
        {#if name}<p class="lead">For {name}, the owner of this library.</p>{/if}
      {:else}
        <h1 class="disp">Sign in</h1>
        {#if hosting && ways}<p class="lead">Your library is on this computer.</p>{/if}
      {/if}
      {#if !secure}
        <p class="hint">This connection is not encrypted. On the internet, put HTTPS in front of your server.</p>
      {/if}
      {#if app.setup && !given}
        <label class="field"><span>Setup code, printed when the server started</span><input bind:value={code} required autocapitalize="characters" autocomplete="off" spellcheck="false" /></label>
      {/if}
      {#if !reset}<label class="field"><span>Name</span><input bind:value={name} required maxlength="40" autocomplete="username" /></label>{/if}
      <label class="field pass">
        <span>Password</span>
        <input bind:value={password} type={shown ? 'text' : 'password'} required minlength={making ? 8 : 1} autocomplete={making ? 'new-password' : 'current-password'} />
        <button type="button" aria-label={shown ? 'Hide password' : 'Show password'} onclick={() => (shown = !shown)}>{#if shown}<EyeOff size={20} />{:else}<Eye size={20} />{/if}</button>
      </label>
      {#if making}<p class="hint">At least 8 characters. Save it somewhere safe: nobody can email you a reset link.</p>{/if}
      {#if error}<p class="warn" role="alert">{error}</p>{/if}
      <button class="btn go" disabled={busy}>{making ? 'Continue' : 'Sign in'}</button>
      {#if app.setup}
        <label class="restore">{restoring ? 'Restoring your library…' : 'Or restore a backup'}<input type="file" accept=".zip,application/zip" onchange={restore} disabled={restoring} hidden /></label>
      {/if}
      {#if ways}
        <div class="ways">
          {#if hosting}
            {#if !app.setup && !reset}<a href="atrilo://reset">Forgot your password?</a>{/if}
            {#if !app.setup}<a href="atrilo://fresh">Start with an empty library</a>{/if}
          {/if}
          <a href="atrilo://choose">{hosting ? 'Use a server instead' : 'Use a different server'}</a>
        </div>
      {/if}
    </form>
  </div>
{/if}

<style>
  .tour {
    min-height: 100dvh;
    display: flex;
    flex-direction: column;
    padding: var(--top) 24px var(--bot);
  }
  .ways {
    display: grid;
    justify-items: center;
    gap: 2px;
    margin-top: 18px;
  }
  .ways a {
    color: rgba(255, 255, 255, 0.68);
    text-decoration: none;
    padding: 8px;
    font-size: 14.5px;
  }
  .restore {
    display: block;
    text-align: center;
    color: var(--mut);
    padding: 12px;
    cursor: pointer;
  }
  .form {
    min-height: 100dvh;
    position: relative;
    display: flex;
    flex-direction: column;
    justify-content: center;
    padding: var(--top) 24px var(--bot);
  }
  form {
    position: relative;
    display: grid;
    gap: 6px;
    width: 100%;
    max-width: 380px;
    margin: 0 auto;
  }
  form h1 {
    font-size: 36px;
    margin: 14px 0 2px;
  }
  .lead,
  .hint {
    color: rgba(255, 255, 255, 0.68);
  }
  .hint {
    font-size: 14.5px;
    margin-top: 10px;
  }
  .warn {
    color: #ffb4a0;
    margin-top: 10px;
  }
  .pass {
    position: relative;
  }
  .pass button {
    position: absolute;
    right: 0;
    bottom: 8px;
    color: rgba(255, 255, 255, 0.6);
  }
  .pass input {
    padding-right: 36px;
  }
  .go {
    margin-top: 22px;
  }
</style>
