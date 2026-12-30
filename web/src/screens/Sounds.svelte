<script lang="ts">
  import { Volume1, Volume2, X } from '@lucide/svelte'
  import { ambient, level, onAmbient, quiet } from '../lib/ambient'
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

  let loud = $derived(Number(app.settings.soundLevel ?? 70))
  $effect(() => level(loud))
  const louder = (v: string) => set({ soundLevel: v }).then(restart).catch(oops)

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
    <div class="fit">
      <div class="picks">
        <button class:on={!chosen} aria-pressed={!chosen} onclick={() => pick('')}>Off</button>
        {#each sounds as s (s.id)}<button class:on={chosen === s.id} aria-pressed={chosen === s.id} onclick={() => pick(s.id)}>{s.name}</button>{/each}
      </div>
      <!-- Off, it fades where it stands, so nothing above it moves. -->
      <div class="volume" class:gone={!chosen} inert={!chosen}>
        <Volume1 size={18} />
        <input type="range" min="0" max="100" value={loud} aria-label="Soundscape volume" style="--at:{loud}%"
          oninput={(e) => (app.settings.soundLevel = e.currentTarget.value)} onchange={(e) => louder(e.currentTarget.value)} />
        <Volume2 size={18} />
      </div>
    </div>
    <p class="under" class:gone={!chosen || heard} aria-hidden={!chosen || heard}>Tap {sound?.name ?? ''} to play</p>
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
    padding: 0 20px calc(var(--bot) + 32px);
    text-align: center;
  }
  /* As wide as the row of names, so the volume below it is too. */
  .fit {
    display: grid;
    width: fit-content;
    max-width: 100%;
    margin: 0 auto;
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
    justify-content: center;
    gap: 2px 21px;
    font-size: 17px;
    color: var(--mut);
    padding: 6px 0 18px;
    white-space: nowrap;
  }
  .picks button {
    padding: 6px 0;
  }
  .picks button.on {
    color: #fff;
  }
  .volume {
    display: flex;
    align-items: center;
    gap: 14px;
    margin-bottom: 14px;
    color: #bdbab4;
    transition: opacity 0.35s var(--ease-out);
  }
  .volume input {
    flex: 1;
    min-width: 0;
    appearance: none;
    height: 28px;
    background: linear-gradient(90deg, #f1efeb var(--at), rgba(255, 255, 255, 0.2) var(--at)) center / 100% 3px no-repeat;
  }
  .volume input::-webkit-slider-thumb {
    appearance: none;
    width: 16px;
    height: 16px;
    border-radius: 8px;
    background: #fff;
  }
  .volume input::-moz-range-thumb {
    width: 16px;
    height: 16px;
    border: 0;
    border-radius: 8px;
    background: #fff;
  }
  .gone {
    opacity: 0;
  }
  .under {
    margin: 0;
    font-size: 15px;
    color: #d8d5cf;
    transition: opacity 0.35s var(--ease-out);
  }
</style>
