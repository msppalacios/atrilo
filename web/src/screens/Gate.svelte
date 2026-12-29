<script lang="ts">
  // Signed out: the opening, then setup, sign in or join.
  import { ChevronLeft, Eye, EyeOff } from '@lucide/svelte'
  import { post } from '../lib/api'
  import { app, boot } from '../lib/app.svelte'
  import { route } from '../lib/router.svelte'
  import Gradient from '../ui/Gradient.svelte'
  import MovingLines from '../ui/MovingLines.svelte'

  const MOBY = ['#032234', '#163c53', '#fe8a60', '#ffbe9e']
  const openings = [
    { title: 'Moby-Dick', author: 'Herman Melville', lines: ['Call me', 'Ishmael.', 'Some years'], pal: MOBY },
    { title: 'Pride and Prejudice', author: 'Jane Austen', lines: ['A truth', 'universally', 'acknowledged'], pal: ['#04261a', '#1f4a39', '#e3d8c4', '#dfd6c7'] },
    { title: 'Frankenstein', author: 'Mary Shelley', lines: ['A dreary', 'night of', 'November'], pal: ['#1e1f24', '#15161b', '#d4ee69', '#cfe387'] },
    { title: 'Alice’s Adventures in Wonderland', author: 'Lewis Carroll', lines: ['Alice was', 'beginning', 'to get tired'], pal: ['#0f212e', '#587990', '#a9d5f4', '#e64834'] },
  ]

  const invite = route.path === '/join' ? route.hash.slice(1) : ''
  // The desktop apps pass the setup code along, so nobody has to copy it.
  const given = /^#code=([A-Z0-9-]+)$/.exec(route.hash)?.[1] ?? ''
  // Never send a password over plain HTTP to another machine.
  const secure = location.protocol === 'https:' || ['localhost', '127.0.0.1', '[::1]'].includes(location.hostname)

  let started = $state(!!invite)
  let n = $state(0)
  let name = $state('')
  let password = $state('')
  let code = $state(given)
  let shown = $state(false)
  let error = $state('')
  let busy = $state(false)

  $effect(() => {
    if (started) return
    const timer = setInterval(() => (n = (n + 1) % openings.length), 7000)
    return () => clearInterval(timer)
  })

  async function submit(e: Event) {
    e.preventDefault()
    error = ''
    busy = true
    try {
      if (app.setup) await post('/setup', { code, name, password })
      else if (invite) await post('/join', { invite, name, password })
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
</script>

{#if app.setup && !started}
  <div class="opening">
    <div class="from in">
      {#key n}<p class="in"><strong>{openings[n].title}</strong><span class="mut">{openings[n].author}</span></p>{/key}
    </div>
    <div class="art"><MovingLines lines={openings[n].lines} pal={openings[n].pal} size={66} height={300} /></div>
    <div class="welcome">
      <h1 class="disp">Atrilo</h1>
      <p class="big">Your books talk back.</p>
      <p class="small">Listen to a chapter, ask about it, and keep what you want to find again.</p>
      <button class="btn" onclick={() => (started = true)}>Get started</button>
    </div>
  </div>
{:else}
  <div class="form">
    <Gradient pal={MOBY} setup />
    <form class="in" onsubmit={submit}>
      {#if app.setup}
        <button type="button" class="rnd gl" aria-label="Back" onclick={() => (started = false)}><ChevronLeft size={22} /></button>
        <h1 class="disp">Make it yours</h1>
        <p class="lead">You’re the owner. This account exists on your server and nowhere else.</p>
      {:else if invite}
        <h1 class="disp">You’re invited</h1>
        <p class="lead">Your library, chats and notes are yours alone.</p>
      {:else}
        <h1 class="disp">Sign in</h1>
      {/if}
      {#if !secure}
        <p class="warn">This page is not encrypted, so a password typed here could be read on the way. Open Atrilo over https.</p>
      {/if}
      {#if app.setup && !given}
        <label class="field"><span>Setup code, printed when the server started</span><input bind:value={code} required autocapitalize="characters" autocomplete="off" spellcheck="false" /></label>
      {/if}
      <label class="field"><span>Name</span><input bind:value={name} required maxlength="40" autocomplete="username" /></label>
      <label class="field pass">
        <span>Password</span>
        <input bind:value={password} type={shown ? 'text' : 'password'} required minlength={app.setup || invite ? 8 : 1} autocomplete={app.setup || invite ? 'new-password' : 'current-password'} />
        <button type="button" aria-label={shown ? 'Hide password' : 'Show password'} onclick={() => (shown = !shown)}>{#if shown}<EyeOff size={20} />{:else}<Eye size={20} />{/if}</button>
      </label>
      {#if app.setup || invite}<p class="hint">At least 8 characters. Save it somewhere safe: nobody can email you a reset link.</p>{/if}
      {#if error}<p class="warn" role="alert">{error}</p>{/if}
      <button class="btn go" disabled={busy || !secure}>{app.setup || invite ? 'Continue' : 'Sign in'}</button>
    </form>
  </div>
{/if}

<style>
  .opening {
    min-height: 100dvh;
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
    padding-bottom: var(--bot);
    overflow: hidden;
  }
  .from {
    position: absolute;
    top: calc(var(--top) + 8px);
    left: 24px;
  }
  .from p {
    display: grid;
  }
  .from span {
    font-size: 13px;
  }
  .art {
    width: 100%;
    max-width: 720px;
    margin: 0 auto;
  }
  .welcome {
    width: 100%;
    max-width: 460px;
    margin: 0 auto;
    padding: 24px 24px 12px;
    display: grid;
  }
  .welcome h1 {
    font-size: 52px;
    font-weight: 800;
    line-height: 1;
  }
  .big {
    font-size: 21px;
    font-weight: 600;
    margin-top: 12px;
  }
  .small {
    color: #bdbab4;
    margin: 7px 0 22px;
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
  @media (min-width: 900px) {
    .form {
      padding-left: 10vw;
    }
    form {
      margin: 0;
    }
    .from {
      left: 64px;
      top: 44px;
    }
  }
</style>
