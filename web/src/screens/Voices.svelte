<script lang="ts">
  import { downloadVoice, percent, type Amount } from '../lib/download'
  import { Search } from '@lucide/svelte'
  import { get, post } from '../lib/api'
  import { app, set } from '../lib/app.svelte'
  import { PLAIN } from '../lib/format'
  import { restart, setSpeed } from '../lib/player.svelte'
  import { go } from '../lib/router.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Voices } from '../lib/types'
  import MovingLines from '../ui/MovingLines.svelte'
  import Me from '../ui/Me.svelte'
  import TabBar from '../ui/TabBar.svelte'

  const MOBY = ['#032234', '#163c53', '#fe8a60', '#ffbe9e']
  let data = $state<Voices | null>(null)
  let busy = $state('')
  let amount = $state<Amount>({ done: 0, total: 0 })
  let searching = $state(false)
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
  let shown = $derived(list.filter((v) => (v.name + ' ' + v.about).toLowerCase().includes(query.toLowerCase())))
  let name = $derived(list.find((v) => v.id === current)?.name ?? current)

  async function pick(id: string) {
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

  function speed(v: string) {
    set({ speed: v }).catch(oops)
    setSpeed(Number(v))
  }
</script>

<main class="page tabs">
  <div class="head"><h1 class="disp title">Voices</h1><Me /></div>
  {#if name}
    <div class="lines"><MovingLines lines={[name]} pal={MOBY ?? PLAIN} size={84} height={128} weight={700} family="Bricolage Grotesque Variable" /></div>
  {/if}
  {#if data}
    {#if data.audioProblem}<p class="warn">{data.audioProblem}</p>{/if}
    {#if data.service}
      <div class="seg source"><button class:on={!service} onclick={() => source(false)}>Built in</button><button class:on={service} onclick={() => source(true)}>Your service</button></div>
    {/if}
    {#if !service && data.builtinProblem}<p class="warn">{data.builtinProblem}</p>{/if}
    {#if service && data.serviceProblem}<p class="warn">{data.serviceProblem}</p>{/if}
    {#if searching || list.length > 12}
      <label class="field"><span><Search size={14} /> Search voices</span><input bind:value={query} /></label>
    {/if}
    <div class="voices">
    {#each shown as v (v.id)}
      <button class="row voice" class:on={v.id === current} aria-pressed={v.id === current} disabled={!!busy || (!service && !!data.builtinProblem)} onclick={() => pick(v.id)}>
        <span class="grow disp">{v.name}</span>
        <span class="mut">{busy === v.id ? `Downloading ${percent(amount)}` : v.about || (!service && !data.installed[v.id] ? 'Tap to download' : '')}</span>
      </button>
    {/each}
    </div>
    <div class="column">
    {#if service && !list.length}
      <label class="field"><span>Voice name, as your service writes it</span><input value={current} onchange={(e) => pick(e.currentTarget.value.trim())} /></label>
    {/if}
    <div class="row">
      <span class="grow">Speed</span>
      <div class="seg">{#each ['0.8', '1', '1.2', '1.5', '2'] as s (s)}<button class:on={(app.settings.speed ?? '1') === s} onclick={() => speed(s)}>{s}×</button>{/each}</div>
    </div>
    {#if !data.service && app.user}
      <button class="row" onclick={() => go('/settings/services')}><span class="grow">Use a voice service</span><span class="mut">Add</span></button>
    {/if}
    </div>
  {/if}
</main>
<TabBar on="/voices" action={() => (searching = !searching)} />

<style>
  .lines {
    margin: 0 -20px 6px;
  }
  .source {
    margin-bottom: 8px;
    background: var(--s1);
  }
  .voice .disp {
    font-size: 26px;
  }
  .voice.on .disp {
    color: var(--acc);
  }
  .column {
    max-width: 560px;
  }
  @media (min-width: 900px) {
    .lines {
      margin: 8vh -56px 6vh;
    }
    .voices {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));
      column-gap: 34px;
      margin-bottom: 24px;
    }
    .voice {
      flex-direction: column;
      align-items: flex-start;
      justify-content: flex-start;
      gap: 6px;
      border-bottom: 0;
      border-top: 1px solid var(--line);
      text-align: left;
    }
    .voice .grow {
      flex: none;
    }
    .voice .mut {
      font-size: 14px;
    }
  }
  .warn {
    color: #ffb4a0;
    margin: 8px 0;
  }
  .row .seg {
    font-size: 13.5px;
  }
  .row .seg button {
    padding: 7px 10px;
  }
</style>
