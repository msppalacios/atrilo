<script lang="ts">
  import { Timer, X } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app, loadBooks, set } from '../lib/app.svelte'
  import { paletteOf } from '../lib/format'
  import { player, restart } from '../lib/player.svelte'
  import { back } from '../lib/router.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Sound, Voices } from '../lib/types'
  import Strings from '../ui/Strings.svelte'

  let sounds = $state<Sound[]>([])
  get<Voices>('/voices').then((v) => (sounds = v.sounds)).catch(oops)
  if (!app.books) loadBooks().catch(() => {})

  let chosen = $derived(app.settings.sound ?? '')
  let sound = $derived(sounds.find((s) => s.id === chosen))
  let pal = $derived(paletteOf(player.book ?? app.books?.[0]))
  let minutes = $derived(player.sleep ? Math.max(1, Math.round((player.sleep - Date.now()) / 60000)) : 0)

  async function pick(id: string) {
    await set({ sound: id }).catch(oops)
    restart()
  }

  function timer() {
    const next = [15, 30, 45, 60, 0].find((m) => m === 0 || m > minutes) ?? 0
    player.sleep = next ? Date.now() + next * 60000 : 0
  }
</script>

<main>
  {#key chosen === ''}<div class="art in"><Strings {pal} moving={chosen !== ''} /></div>{/key}
  <div class="shade"></div>
  <button class="rnd gl close" aria-label="Close" onclick={() => back('/')}><X size={22} /></button>
  <div class="foot">
    <h1 class="disp">{sound?.name ?? 'Off'}</h1>
    <p>{sound?.line ?? 'Only the voice.'}</p>
    <div class="picks">
      <button class:on={!chosen} onclick={() => pick('')}>Off</button>
      {#each sounds as s (s.id)}<button class:on={chosen === s.id} onclick={() => pick(s.id)}>{s.name}</button>{/each}
    </div>
    <div class="under">
      <span>Plays quietly under the voice</span>
      <button onclick={timer} disabled={!player.playing && !player.sleep}><Timer size={18} />{minutes ? `${minutes} min` : 'Sleep timer'}</button>
    </div>
  </div>
</main>

<style>
  main {
    min-height: 100dvh;
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
  }
  .art {
    position: fixed;
    inset: 0;
  }
  .shade {
    position: fixed;
    left: 0;
    right: 0;
    bottom: 0;
    height: 56%;
    background: linear-gradient(transparent, rgba(0, 0, 0, 0.86) 45%, #000);
  }
  .close {
    position: fixed;
    top: var(--top);
    right: 16px;
    z-index: 2;
  }
  .foot {
    position: relative;
    width: 100%;
    max-width: 560px;
    margin: 0 auto;
    padding: 0 20px calc(var(--bot) + 16px);
  }
  h1 {
    font-size: 64px;
    line-height: 1.1;
  }
  p {
    color: #bdbab4;
    margin: 6px 0 56px;
  }
  .picks {
    display: flex;
    gap: 21px;
    font-size: 17px;
    color: var(--mut);
    overflow-x: auto;
    padding: 6px 2px 18px;
    white-space: nowrap;
  }
  .picks button.on {
    color: #fff;
  }
  .under {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    font-size: 15px;
    color: #d8d5cf;
  }
  .under button {
    display: flex;
    gap: 6px;
    align-items: center;
  }
</style>
