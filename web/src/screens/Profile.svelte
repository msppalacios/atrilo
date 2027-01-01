<script lang="ts">
  import type { State } from '../lib/types'
  import { del, get, patch, post, put } from '../lib/api'
  import { app, loadBooks, signedOut } from '../lib/app.svelte'
  import { when } from '../lib/format'
  import { quiet } from '../lib/ambient.svelte'
  import { stop } from '../lib/player.svelte'
  import { go } from '../lib/router.svelte'
  import { shell } from '../lib/shell'
  import { oops, say } from '../lib/toast.svelte'
  import { Camera, Image, KeyRound, Library, LogOut, Trash2 } from '@lucide/svelte'
  import { slide } from 'svelte/transition'
  import { lightOf } from '../lib/face'
  import Sheet from '../ui/Sheet.svelte'
  import { last, keep } from '../lib/seen'
  import type { ChatRow, Kept } from '../lib/types'
  import Stage from '../ui/Stage.svelte'
  import Avatar from '../ui/Avatar.svelte'
  import Head from '../ui/Head.svelte'

  type Device = { id: number; name: string; seen: number; current: boolean }
  let devices = $state<Device[]>([])
  let old = $state('')
  let next = $state('')
  const load = () => get<Device[]>('/devices').then((d) => (devices = d)).catch(oops)
  load()

  let name = $state(app.user!.name)
  let pick: HTMLInputElement
  const me = () => get<State>('/state').then((s) => (app.user = s.user ?? null))

  async function rename(e: Event) {
    e.preventDefault()
    try {
      await patch('/me', { name })
      await me()
      say('Name changed.')
    } catch (e) {
      oops(e)
    }
  }

  async function picture() {
    const file = pick.files?.[0]
    pick.value = ''
    if (file) await put('/me/photo', file).then(me).catch(oops)
  }

  async function change(e: Event) {
    e.preventDefault()
    try {
      await put('/password', { old, new: next })
      old = next = ''
      changing = false
      say('Password changed. Other devices were signed out.')
      load()
    } catch (e) {
      oops(e)
    }
  }

  async function out() {
    await post('/logout').catch(oops)
    quiet()
    stop()
    signedOut()
    go('/', true)
  }

  // Their own light: the colors of the photo, or of the letter while there is none.
  let pal = $state<string[]>()
  $effect(() => {
    const u = app.user
    if (u) lightOf(u).then((p) => (pal = p))
  })
  let choosing = $state(false)
  let cam = $state<HTMLElement>()
  let changing = $state(false)

  // What this person has made of their library.
  if (!app.books) loadBooks().catch(oops)
  let kept = $state(last<Kept[]>('/kept'))
  let chats = $state(last<ChatRow[]>('/chats'))
  get<Kept[]>('/kept').then((k) => (kept = keep('/kept', k))).catch(() => {})
  get<ChatRow[]>('/chats').then((c) => (chats = keep('/chats', c))).catch(() => {})
  let books = $derived(app.books ?? [])
  const n = (count: number, one: string, many: string) => (count ? [`${count.toLocaleString('en-US')} ${count === 1 ? one : many}`] : [])
  let sum = $derived([...n(books.length, 'book', 'books'), ...n(kept?.length ?? 0, 'line kept', 'lines kept'), ...n(chats?.length ?? 0, 'book asked', 'books asked')].join(', '))

</script>

<main class="page plain">
  <div class="front">
    <Stage {pal} low>
      <Head fallback="/settings" />
      <div class="me">
        <button class="face" aria-label={app.user!.photo ? 'Change or remove your photo' : 'Add a photo'} onclick={() => (app.user!.photo ? (choosing = true) : pick.click())}>
          <Avatar name={app.user!.name} person={app.user!} size={96} />
          <span class="cam" bind:this={cam}><Camera size={16} /></span>
        </button>
        <div><h1 class="disp">{app.user!.name}</h1><p class="mut">{sum || 'Your library starts here'}</p></div>
      </div>
    </Stage>
  </div>
  <input bind:this={pick} type="file" accept="image/*" hidden onchange={picture} />
  <form onsubmit={rename}>
    <label class="field"><span>Name</span><input bind:value={name} required maxlength="40" autocomplete="username" /></label>
    {#if name.trim() && name.trim() !== app.user!.name}<div transition:slide={{ duration: 220 }}><button class="btn s">Save name</button></div>{/if}
  </form>
  <button class="row" aria-expanded={changing} onclick={() => (changing = !changing)}><KeyRound size={20} /><span class="grow">Password</span><span class="mut">{changing ? 'Cancel' : 'Change'}</span></button>
  {#if changing}
    <form onsubmit={change} transition:slide={{ duration: 260 }}>
      <label class="field"><span>Current password</span><input type="password" bind:value={old} required autocomplete="current-password" /></label>
      <label class="field"><span>New password</span><input type="password" bind:value={next} required minlength="8" autocomplete="new-password" /></label>
      <button class="btn s">Change password</button>
    </form>
  {/if}
  <h2 class="mut">Signed in on</h2>
  {#each devices as d (d.id)}
    <div class="row">
      <span class="grow">{d.name}<br /><small class="mut">{d.current ? 'This device' : when(d.seen)}</small></span>
      {#if !d.current}<button class="mut tap" onclick={() => del(`/devices/${d.id}`).then(load, oops)}>Sign out</button>{/if}
    </div>
  {/each}
  <!-- The Mac has this in its menus. -->
  {#if shell?.ways && !shell.mac}<a class="row out" href="atrilo://choose"><Library size={20} /><span class="grow">Change where your books are</span></a>{/if}
  <button class="row" class:out={!shell?.ways || shell.mac} onclick={out}><LogOut size={20} /><span class="grow">Sign out</span></button>
</main>

{#if choosing}
  <Sheet close={() => (choosing = false)} from={cam}>
    <button class="row" onclick={() => ((choosing = false), pick.click())}><Image size={20} /><span class="grow">Choose another</span></button>
    <button class="row bad" onclick={() => ((choosing = false), del('/me/photo').then(me, oops))}><Trash2 size={20} /><span class="grow">Remove</span></button>
  </Sheet>
{/if}

<style>
  .me {
    display: flex;
    align-items: center;
    gap: 24px;
    padding-top: 8px;
  }
  .me h1 {
    font-size: var(--t-title);
    line-height: 1;
  }
  .me p {
    margin-top: 8px;
    font-size: var(--t-text);
  }
  /* The photo is its own button. */
  .face {
    position: relative;
    flex: none;
    border-radius: 48px;
    transition: transform 0.35s var(--ease-out);
  }
  .face :global(:is(img, .disp)) {
    display: flex;
    box-shadow: 0 24px 48px -16px rgba(0, 0, 0, 0.6);
  }
  .cam {
    position: absolute;
    right: 0;
    bottom: 0;
    width: 34px;
    height: 34px;
    display: grid;
    place-items: center;
    border-radius: 20px;
    background: #f1efeb;
    color: #0b0b0b;
    box-shadow: 0 6px 16px -4px rgba(0, 0, 0, 0.5);
    transition: transform 0.35s var(--ease-out);
  }
  .face:active {
    transform: scale(0.96);
  }
  @media (hover: hover) {
    .face:hover .cam {
      transform: scale(1.12);
    }
  }
  .row.out {
    margin-top: 24px;
  }
  form {
    display: grid;
    gap: 6px;
  }
  form + form {
    margin-top: 26px;
  }
  form .btn {
    justify-self: start;
    margin-top: 10px;
  }
  h2 {
    font-size: var(--t-small);
    font-weight: 500;
    margin: 30px 0 2px;
  }
</style>
