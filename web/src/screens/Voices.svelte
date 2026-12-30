<script lang="ts">
  import { downloadVoice, percent, type Amount } from '../lib/download'
  import { untrack } from 'svelte'
  import times from '../assets/voices/times.json'
  import { get, post } from '../lib/api'
  import { app, set } from '../lib/app.svelte'
  import { player, restart } from '../lib/player.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Voices } from '../lib/types'
  import MovingLines from '../ui/MovingLines.svelte'
  import Me from '../ui/Me.svelte'
  import TabBar from '../ui/TabBar.svelte'

  const MOBY = ['#032234', '#163c53', '#fe8a60', '#ffbe9e']
  let data = $state<Voices | null>(null)
  let busy = $state('')
  let amount = $state<Amount>({ done: 0, total: 0 })
  let query = $state('')
  const load = () => get<Voices>('/voices').then((v) => (data = v)).catch(oops)
  load()

  let service = $derived(app.settings.useService === 'yes' && !!data?.service)
  let current = $derived(service ? (app.settings.serviceVoice ?? '') : (app.settings.voice ?? 'af_heart'))
  let list = $derived(
    service
      ? (data?.serviceVoices ?? []).map((v) => ({ id: v.id, name: v.name, about: '' }))
      : (data?.builtin ?? []),
  )
  let width = $state(innerWidth)
  addEventListener('resize', () => (width = innerWidth))
  let big = $derived(width >= 900 ? Math.round(Math.min(230, width / 6.2, innerHeight / 4)) : 100)
  let shown = $derived(list.filter((v) => (v.name + ' ' + v.about).toLowerCase().includes(query.toLowerCase())))
  let name = $derived(list.find((v) => v.id === current)?.name ?? current)
  // The one in use is the big name; the rest wait below it.
  let others = $derived(shown.filter((v) => v.id !== current))

  // Each built-in voice has a sentence ready to hear, with when each word is
  // said, so it can be heard before it is downloaded.
  const SENTENCE = 'Call me Ishmael. Some years ago, never mind how long precisely.'.split(' ')
  const clips = import.meta.glob<string>('../assets/voices/*.mp3', { eager: true, query: '?url', import: 'default' })
  const sample = new Audio()
  let said = $state(-1)
  let frame = 0
  function hear(id: string) {
    const clip = clips[`../assets/voices/${id}.mp3`]
    if (!clip || player.playing) return
    sample.src = clip
    sample.playbackRate = Number(app.settings.speed ?? '1')
    const words = (times as Record<string, { s: number; e: number }[]>)[id]
    const follow = () => {
      said = words.findLastIndex((w) => w.s <= sample.currentTime)
      if (!sample.paused) frame = requestAnimationFrame(follow)
      else said = -1
    }
    cancelAnimationFrame(frame)
    sample.play().then(follow, () => {})
  }
  $effect(() => () => untrack(() => (sample.pause(), cancelAnimationFrame(frame))))

  async function pick(id: string) {
    if (!service) hear(id)
    try {
      if (service) await set({ serviceVoice: id })
      else {
        if (data && !data.installed[id]) {
          busy = id
          amount = { done: 0, total: 0 }
          await downloadVoice(id, (a) => (amount = a))
          await load()
        }
        await set({ voice: id })
      }
      restart()
    } catch (e) {
      oops(e)
    } finally {
      busy = ''
    }
  }

  async function source(remote: boolean) {
    await set({ useService: remote ? 'yes' : 'no' }).catch(oops)
    restart()
  }

</script>

<main class="page tabs">
  <div class="head"><h1 class="disp title">Voices</h1><Me /></div>
  {#if name}
    <button class="now" aria-label="Hear {name}" onclick={() => hear(current)} disabled={service}>
      <span class="lines"><MovingLines lines={[name]} pal={MOBY} size={big} height={Math.round(big * 1.35)} weight={700} family="Bricolage Grotesque Variable" /></span>
      {#if !service}
        <span class="sample lit">{#each SENTENCE as word, i (i)}<span class:past={i < said} class:is={i === said}>{word}</span>{' '}{/each}</span>
      {/if}
    </button>
  {/if}
  {#if data}
    {#if data.audioProblem}<p class="warn">{data.audioProblem}</p>{/if}
    {#if data.service}
      <div class="seg source"><button class:on={!service} onclick={() => source(false)}>Built in</button><button class:on={service} onclick={() => source(true)}>Your service</button></div>
    {/if}
    {#if !service && data.builtinProblem}<p class="warn">{data.builtinProblem}</p>{/if}
    {#if service && data.serviceProblem}<p class="warn">{data.serviceProblem}</p>{/if}
    {#if list.length > 12}
      <label class="field find"><span>Search voices</span><input bind:value={query} /></label>
    {/if}
    <div class="voices">
    {#each others as v (v.id)}
      <button class="row voice" disabled={!!busy || (!service && !!data.builtinProblem)} onclick={() => pick(v.id)}>
        <span class="grow disp">{v.name}</span>
        <span class="mut">{busy === v.id ? `Downloading ${percent(amount)}` : v.about}</span>
      </button>
    {/each}
    </div>
    {#if service && !list.length}
      <label class="field find"><span>Voice name, as your service writes it</span><input value={current} onchange={(e) => pick(e.currentTarget.value.trim())} /></label>
    {/if}
  {/if}
</main>
<TabBar on="/voices" />

<style>
  .now {
    display: block;
    width: 100%;
    text-align: left;
    margin-bottom: 18px;
    opacity: 1;
    cursor: pointer;
  }
  .now:disabled {
    cursor: default;
  }
  .lines {
    display: block;
    margin: 0 -20px;
  }
  .sample {
    display: block;
    font-size: 20px;
    line-height: 1.7;
    margin-top: 10px;
  }
  .sample span {
    color: #6b6863;
    border-radius: 6px;
    padding: 2px 3px;
  }
  .sample .past {
    color: var(--fg);
  }
  .sample .is {
    background: var(--acc);
    color: #0b0b0b;
  }
  .source {
    margin-bottom: 8px;
    background: var(--s1);
    align-self: flex-start;
  }
  .find {
    max-width: 420px;
    margin-bottom: 12px;
  }
  .voice .disp {
    font-size: 26px;
  }
  .warn {
    color: #ffb4a0;
    margin: 8px 0;
  }
  /* In a window: the name large, the others along the bottom. */
  @media (min-width: 900px) {
    main {
      display: flex;
      flex-direction: column;
    }
    .now {
      margin: auto 0;
      padding: 20px 0;
    }
    .lines {
      margin: 0 -56px;
    }
    .sample {
      font-size: 30px;
    }
    .voices {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
      column-gap: 34px;
    }
    .voice {
      flex-direction: column;
      align-items: flex-start;
      justify-content: flex-start;
      gap: 6px;
      border-bottom: 0;
      border-top: 1px solid var(--line);
      text-align: left;
      padding: 22px 0;
    }
    .voice .grow {
      flex: none;
      font-size: 31px;
    }
    .voice .mut {
      font-size: 15px;
    }
  }
</style>
