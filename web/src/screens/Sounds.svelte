<script lang="ts">
  import { X } from '@lucide/svelte'
  import { ambient, onAmbient, quiet } from '../lib/ambient'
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
  // The one heard on its own.
  let alone = $state('')
  onAmbient((id) => (alone = id))
  // Under a book that is playing, the choice goes into the voice. Otherwise it plays by itself.
  let underVoice = $derived(player.playing || player.loading)
  let heard = $derived(chosen !== '' && (alone === chosen || (underVoice && player.book?.format !== 'audio')))

  function pick(id: string) {
    // Before anything is awaited: phones only allow sound that began with a tap.
    if (underVoice && player.book?.format !== 'audio') quiet()
    else if (!id) quiet()
    else ambient(id).catch(oops)
    set({ sound: id }).then(restart).catch(oops)
  }
</script>

<main>
  <div class="art in"><Strings {pal} sound={chosen} playing={heard} /></div>
  <button class="rnd gl close" aria-label="Close" onclick={() => back('/')}><X size={22} /></button>
  <div class="foot">
    <h1 class="disp">{sound?.name ?? 'Off'}</h1>
    <p>{sound?.line ?? 'Only the voice.'}</p>
    <div class="picks">
      <button class:on={!chosen} aria-pressed={!chosen} onclick={() => pick('')}>Off</button>
      {#each sounds as s (s.id)}<button class:on={chosen === s.id} aria-pressed={chosen === s.id} onclick={() => pick(s.id)}>{s.name}</button>{/each}
    </div>
    <div class="under">
      <span>{chosen && !heard ? `Tap ${sound?.name ?? ''} to play` : 'Also plays quietly under the voice'}</span>
    </div>
  </div>
</main>

<style>
  main {
    height: 100dvh;
    display: flex;
    flex-direction: column;
  }
  /* The lines end above the words, never behind them. */
  .art {
    position: relative;
    flex: 1;
    min-height: 0;
    -webkit-mask-image: linear-gradient(#000 80%, transparent);
    mask-image: linear-gradient(#000 80%, transparent);
  }
  .close {
    position: fixed;
    top: var(--top);
    right: 16px;
    z-index: 2;
  }
  .foot {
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
    margin: 6px 0 clamp(12px, 5vh, 48px);
  }
  .picks {
    display: flex;
    flex-wrap: wrap;
    gap: 2px 21px;
    font-size: 17px;
    color: var(--mut);
    padding: 6px 2px 18px;
    white-space: nowrap;
  }
  .picks button {
    padding: 6px 0;
  }
  .picks button.on {
    color: #fff;
  }
  .under {
    font-size: 15px;
    color: #d8d5cf;
  }
</style>
