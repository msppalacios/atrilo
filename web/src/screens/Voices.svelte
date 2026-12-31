<script lang="ts">
  // Who reads: hear them, choose one, download, and put away the ones never used.
  import { ChevronRight, Pause, Play } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app, set } from '../lib/app.svelte'
  import { restart } from '../lib/player.svelte'
  import { go } from '../lib/router.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Voices } from '../lib/types'
  import { chosenVoice, hear, hush, lasts, SENTENCE, voices } from '../lib/voices.svelte'
  import Head from '../ui/Head.svelte'
  import VoicePicker from '../ui/VoicePicker.svelte'

  let data = $state<Voices | null>(null)
  const load = () => get<Voices>('/voices').then((v) => (data = v)).catch(oops)
  load()
  let now = $derived(chosenVoice(app.settings, data))
  let about = $derived(data?.builtin.find((v) => v.id === now.id)?.about ?? (now.service ? 'From your service' : ''))
  // It answers the press at once, also while the sound is still on its way.
  let on = $derived(voices.heard === now.id || voices.waiting === now.id)
  async function use(id: string, built: boolean) {
    await set(built ? { useService: 'no', voice: id } : { useService: 'yes', serviceVoice: id }).catch(oops)
    restart()
  }

  // The words light up as they are said. Each takes as long as it is, and a stop is a breath.
  const said = SENTENCE.split(' ')
  const long = said.map((w) => 2 + w.length + (/[.]$/.test(w) ? 7 : /,$/.test(w) ? 3 : 0))
  const whole = long.reduce((a, b) => a + b, 0)
  let word = $state(-1)
  $effect(() => {
    if (!voices.heard) return void (word = -1)
    const start = performance.now()
    let frame = 0
    const loop = (t: number) => {
      const at = ((t - start) / 1000 / lasts()) * whole
      let sum = 0
      const i = long.findIndex((l) => (sum += l) > at)
      word = i < 0 ? said.length - 1 : i
      frame = requestAnimationFrame(loop)
    }
    frame = requestAnimationFrame(loop)
    return () => cancelAnimationFrame(frame)
  })
</script>

<main class="page plain">
  <Head title="Voices" fallback="/settings" />
  <p class="mut lead">Who reads your books.</p>
  <section>
    <button class="rnd" class:wait={voices.waiting === now.id} aria-label={on ? `Stop ${now.name}` : `Hear ${now.name}`} onclick={() => (on ? hush() : hear(now.id, now.service))}>{#if on}<Pause size={18} fill="currentColor" />{:else}<Play size={18} fill="currentColor" />{/if}</button>
    <div>
      <p><strong>{now.name}</strong> <span class="mut">{about}</span></p>
      <p class="lit says">{#each said as w, i (i)}<span class="w" class:now={i === word} class:soon={word >= 0 && i === word + 1} class:later={word >= 0 && i > word + 1}>{w}</span>{' '}{/each}</p>
    </div>
  </section>
  {#if data}
    <VoicePicker {data} current={now.id} service={now.service} {use} reload={load} manage />
    <button class="row more" onclick={() => go('/settings/models')}><span class="grow">{data.service ? 'Change your voice service' : 'Use voices from a service'}</span><ChevronRight size={17} /></button>
  {/if}
</main>

<style>
  section {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 18px 20px;
    margin-bottom: 26px;
    border-radius: 20px;
    background: var(--s1);
  }
  .rnd {
    background: var(--btn);
    color: var(--btnfg);
  }
  .wait {
    animation: wait 1.2s ease-in-out infinite;
  }
  @keyframes wait {
    50% {
      opacity: 0.55;
    }
  }
  strong {
    font-weight: 600;
    margin-right: 6px;
  }
  section .mut {
    font-size: var(--t-small);
  }
  .says {
    font-size: var(--t-large);
    line-height: 1.45;
    margin-top: 2px;
  }
  .more {
    margin-top: 20px;
    border-top: 1px solid var(--line);
  }
</style>
