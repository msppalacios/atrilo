<script lang="ts">
  // Tap a voice to hear it. Using or downloading it is a button of its own, so
  // nothing is downloaded by looking around.
  import { ArrowDownToLine, Check } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app, set } from '../lib/app.svelte'
  import { percent } from '../lib/download'
  import { restart } from '../lib/player.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Voices } from '../lib/types'
  import { fetchVoice, hear, hush, SENTENCE, voices } from '../lib/voices.svelte'
  import MovingLines from '../ui/MovingLines.svelte'
  import Me from '../ui/Me.svelte'
  import TabBar from '../ui/TabBar.svelte'

  const MOBY = ['#032234', '#163c53', '#fe8a60', '#ffbe9e']
  let data = $state<Voices | null>(null)
  let query = $state('')
  let trying = $state('') // the voice shown large, if not the one in use
  const load = () => get<Voices>('/voices').then((v) => (data = v)).catch(oops)
  load()
  $effect(() => hush)

  let service = $derived(app.settings.useService === 'yes' && !!data?.service)
  let current = $derived(service ? (app.settings.serviceVoice ?? '') : (app.settings.voice ?? 'af_heart'))
  let list = $derived(
    service
      ? (data?.serviceVoices ?? []).map((v) => ({ id: v.id, name: v.name, about: '' }))
      : (data?.builtin ?? []),
  )
  let width = $state(innerWidth)
  let big = $derived(width >= 900 ? Math.round(Math.min(230, width / 6.2, innerHeight / 4)) : 100)
  let shown = $derived(list.filter((v) => (v.name + ' ' + v.about).toLowerCase().includes(query.toLowerCase())))
  let front = $derived(list.find((v) => v.id === (trying || current)) ?? (current ? { id: current, name: service ? current : '', about: '' } : undefined))
  let have = $derived(!!data && (service || !!data.installed[front?.id ?? '']))
  let any = $derived(Object.values(data?.installed ?? {}).some(Boolean))

  function tap(id: string) {
    if (service) return use(id)
    trying = id
    hear(id)
  }

  async function use(id: string) {
    try {
      await set(service ? { serviceVoice: id } : { voice: id })
      trying = ''
      restart()
    } catch (e) {
      oops(e)
    }
  }

  async function download(id: string) {
    try {
      await fetchVoice(id)
      await load()
      if ((trying || current) === id) await use(id)
    } catch (e) {
      oops(e)
    }
  }

  async function source(remote: boolean) {
    trying = ''
    await set({ useService: remote ? 'yes' : 'no' }).catch(oops)
    restart()
  }
</script>

<svelte:window onresize={() => (width = innerWidth)} />

<main class="page tabs">
  <div class="head"><h1 class="disp title">Voices</h1><Me /></div>
  {#if front?.name && data}
    <div class="now">
      <button class="big" aria-label="Hear {front.name}" onclick={() => hear(front!.id)} disabled={service}>
        <span class="lines"><MovingLines lines={[front.name]} pal={MOBY} size={big} height={Math.round(big * 1.35)} weight={700} family="Bricolage Grotesque Variable" centered /></span>
        {#if !service}
          <span class="sample lit">{#each SENTENCE as word, i (i)}<span class:past={voices.heard === front.id && i < voices.word} class:is={voices.heard === front.id && i === voices.word}>{word}</span>{' '}{/each}</span>
        {/if}
      </button>
      {#if !data.builtinProblem || service}
        <div class="act">
          {#if voices.getting === front.id}
            <p role="status">Downloading {percent(voices.amount)}</p>
          {:else if !have}
            <button class="btn s" disabled={!!voices.getting} onclick={() => download(front!.id)}><ArrowDownToLine size={17} />Download, {any ? 'under 1 MB' : 'about 130 MB'}</button>
          {:else if front.id === current}
            <p><Check size={17} />Reading your books</p>
          {:else}
            <button class="btn s" onclick={() => use(front!.id)}>Use {front.name}</button>
          {/if}
        </div>
      {/if}
    </div>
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
      {#each shown as v (v.id)}
        <button class="voice" class:on={front?.id === v.id} class:away={!service && !data.installed[v.id]} aria-pressed={front?.id === v.id} onclick={() => tap(v.id)}>
          <span class="disp">{v.name}</span>
          {#if v.about}<span class="mut">{v.about}</span>{/if}
          <small class="mut">
            {#if v.id === current}In use{:else if service}{:else if voices.getting === v.id}Downloading {percent(voices.amount)}{:else if data.installed[v.id]}<Check size={14} />Downloaded{:else}<ArrowDownToLine size={14} />Not downloaded{/if}
          </small>
        </button>
      {/each}
    </div>
    {#if service && !list.length}
      <label class="field find"><span>Voice name, as your service writes it</span><input value={current} onchange={(e) => use(e.currentTarget.value.trim())} /></label>
    {/if}
  {/if}
</main>
<TabBar on="/voices" />

<style>
  main {
    display: flex;
    flex-direction: column;
    text-align: center;
  }
  .head {
    text-align: left;
  }
  .now {
    margin-bottom: 26px;
  }
  .big {
    display: block;
    width: 100%;
    opacity: 1;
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
    transition: color 0.2s;
  }
  .sample .past {
    color: var(--fg);
  }
  .sample .is {
    background: var(--acc);
    color: #0b0b0b;
  }
  /* One height for every state, so nothing below it moves. */
  .act {
    display: grid;
    place-items: center;
    height: 44px;
    margin-top: 18px;
  }
  .act p {
    display: flex;
    align-items: center;
    gap: 7px;
    font-size: 15px;
    color: #bdbab4;
    font-variant-numeric: tabular-nums;
  }
  .source {
    margin: 0 auto 14px;
    background: var(--s1);
  }
  .find {
    width: 100%;
    max-width: 420px;
    margin: 0 auto 12px;
    text-align: left;
  }
  .voices {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 6px;
  }
  .voice {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
    padding: 16px 8px;
    border-radius: 22px;
    transition: background 0.25s;
  }
  .voice.on {
    background: rgba(255, 255, 255, 0.07);
  }
  .voice .disp {
    font-size: 26px;
    line-height: 1.15;
    transition: opacity 0.25s;
  }
  .voice.away:not(.on) .disp {
    opacity: 0.6;
  }
  .voice .mut {
    font-size: 14px;
  }
  .voice small {
    display: flex;
    align-items: center;
    gap: 5px;
    min-height: 20px;
    margin-top: 3px;
  }
  .warn {
    color: #ffb4a0;
    margin: 8px 0;
  }
  @media (hover: hover) {
    .voice:hover:not(.on) {
      background: rgba(255, 255, 255, 0.04);
    }
  }
  /* In a window: the name large, the voices along the bottom. */
  @media (min-width: 900px) {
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
      display: flex;
      flex-wrap: wrap;
      justify-content: center;
    }
    .voice {
      flex: 0 1 158px;
      min-width: 140px;
      padding: 20px 8px;
    }
    .voice .disp {
      font-size: 29px;
    }
  }
</style>
