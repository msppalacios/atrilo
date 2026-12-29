<script lang="ts">
  import { del, get, post, put } from '../lib/api'
  import { app, signedOut } from '../lib/app.svelte'
  import { when } from '../lib/format'
  import { stop } from '../lib/player.svelte'
  import { go } from '../lib/router.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import Head from '../ui/Head.svelte'

  type Device = { id: number; name: string; seen: number; current: boolean }
  let devices = $state<Device[]>([])
  let old = $state('')
  let next = $state('')
  const load = () => get<Device[]>('/devices').then((d) => (devices = d)).catch(oops)
  load()

  async function change(e: Event) {
    e.preventDefault()
    try {
      await put('/password', { old, new: next })
      old = next = ''
      say('Password changed. Other devices were signed out.')
      load()
    } catch (e) {
      oops(e)
    }
  }

  async function out() {
    await post('/logout').catch(oops)
    stop()
    signedOut()
    go('/', true)
  }
</script>

<main class="page plain">
  <Head title="Your account" fallback="/settings" />
  <form onsubmit={change}>
    <label class="field"><span>Current password</span><input type="password" bind:value={old} required autocomplete="current-password" /></label>
    <label class="field"><span>New password</span><input type="password" bind:value={next} required minlength="8" autocomplete="new-password" /></label>
    <button class="btn g s">Change password</button>
  </form>
  <h2 class="mut">Signed in on</h2>
  {#each devices as d (d.id)}
    <div class="row">
      <span class="grow">{d.name}<br /><small class="mut">{d.current ? 'This device' : when(d.seen)}</small></span>
      {#if !d.current}<button class="mut" onclick={() => del(`/devices/${d.id}`).then(load, oops)}>Sign out</button>{/if}
    </div>
  {/each}
  <button class="btn g" style="width:100%;margin-top:30px" onclick={out}>Sign out</button>
</main>

<style>
  form {
    display: grid;
    gap: 6px;
  }
  form .btn {
    justify-self: start;
    margin-top: 10px;
  }
  h2 {
    font-size: 13.5px;
    font-weight: 500;
    margin: 30px 0 2px;
  }
</style>
