<script lang="ts">
  // Every model in use in one place: who answers, who reads, what is on this
  // computer, and what was sent to each.
  import { del, get } from '../lib/api'
  import { app, set } from '../lib/app.svelte'
  import { size } from '../lib/format'
  import { hosting } from '../lib/shell'
  import { go, route } from '../lib/router.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Provider, Service, Usage as Used } from '../lib/types'
  import { chosenVoice } from '../lib/voices.svelte'
  import Head from '../ui/Head.svelte'
  import LocalModels from '../ui/LocalModels.svelte'
  import ProviderIcon from '../ui/ProviderIcon.svelte'
  import ServiceSheet from '../ui/ServiceSheet.svelte'
  import Toggle from '../ui/Toggle.svelte'
  import Usage from '../ui/Usage.svelte'

  // Addresses this page had before.
  if (route.path !== '/settings/models') go('/settings/models', true)

  type Kind = 'chat' | 'voice'
  let providers = $state<Provider[]>([])
  let services = $state<{ chat?: Service; voice?: Service }>({})
  let usage = $state<Used>()
  let kind = $state<Kind | null>(null)
  let loaded = $state(false)
  const load = () => {
    get<{ providers: Provider[]; services: { chat?: Service; voice?: Service } }>('/services').then((s) => {
      providers = s.providers
      services = s.services
      loaded = true
    }, oops)
    get<Used>('/usage').then((u) => (usage = u), oops)
  }
  load()

  // What the built-in voices take on disk, so they can be taken off again.
  let bytes = $state(0)
  if (app.user?.owner) get<{ kept: number }>('/voices/storage').then((v) => (bytes = v.kept)).catch(() => {})
  let sure = $state(false)
  async function clear() {
    if (!sure) return void (sure = true)
    await del('/voices/download').then(() => (bytes = 0), oops)
    sure = false
  }

  const here = hosting ? 'this computer' : 'this server'
  const local = (id: string) => id === 'ollama' || id === 'lmstudio'
  const named = (id: string) => providers.find((p) => p.id === id)?.name ?? id
  // A model's name as people say it: no path, no build tags.
  const said = (model: string) =>
    model
      .split('/')
      .at(-1)!
      .replace(/[-_:](it|instruct|chat|latest|fp8|fast|fp8-fast)(?=[-_:]|$)/gi, '')
      .replace(/[-_:]+/g, ' ')
      .replace(/^./, (c) => c.toUpperCase())

  // One provider that does both jobs is one line, not two.
  type Line = { id: string; name: string; jobs: { kind: Kind; model: string }[]; mine: boolean }
  let lines = $derived.by(() => {
    const out: Line[] = []
    for (const k of ['chat', 'voice'] as const) {
      const s = services[k]
      if (!s) continue
      const same = out.find((l) => l.id === s.provider && l.mine === s.mine)
      if (same) same.jobs.push({ kind: k, model: said(s.model) })
      else out.push({ id: s.provider, name: named(s.provider), jobs: [{ kind: k, model: said(s.model) }], mine: s.mine })
    }
    return out
  })
  let reads = $derived(chosenVoice(app.settings).service && !!services.voice) // the service's voice is the one in use
  let trains = $derived(lines.some((l) => !local(l.id)))

  type Plan = Used['plans'][number]
  const share = (p: Plan) => Math.min(100, Math.round((p.used / p.limit) * 100))
  const left = (p: Plan) =>
    p.unit === 'usd'
      ? `$${p.used.toFixed(2)} of $${p.limit.toFixed(2)} used`
      : `${share(p)}% used${p.resets ? `, resets ${new Date(p.resets * 1000).toLocaleDateString('en-US', { month: 'short', day: 'numeric' })}` : ''}`
  const flag = (key: 'warnNear' | 'stopAtLimit', on: boolean) => set({ [key]: on ? 'yes' : 'no' }).catch(oops)
</script>

<main class="page plain">
  <Head title="Models" fallback="/settings" />
  <p class="mut lead">What answers your questions and what reads aloud.</p>

  {#if loaded}
    <div class="list">
      {#each lines as l (l.id + l.mine)}
        {@const plans = l.mine ? (usage?.plans.filter((p) => p.provider === l.id) ?? []) : []}
        <div class="one in">
          <ProviderIcon id={l.id} size={24} />
          <div class="grow">
            <strong>{l.name}</strong>
            {#each l.jobs as j (j.kind)}<small class="mut">{j.kind === 'chat' ? 'Chat' : 'Voice'}{j.model ? `: ${j.model}` : ''}{j.kind === 'voice' && !reads ? ', not in use' : ''}</small>{/each}
            {#each plans as plan (plan.kind)}
              <span class="meter" role="meter" aria-label="{l.name} used" aria-valuemin="0" aria-valuemax="100" aria-valuenow={share(plan)}><i style="width:{share(plan)}%"></i></span>
              <small class="mut">{left(plan)}</small>
            {/each}
          </div>
          <button class="btn g s" onclick={() => (kind = l.jobs[0].kind)}>{l.mine ? 'Change' : 'Use my own'}</button>
        </div>
      {/each}
      {#if !services.chat}
        <div class="one in">
          <ProviderIcon id="chat" size={24} />
          <div class="grow"><strong>Chat</strong><small class="mut">No model yet. Several are free.</small></div>
          <button class="btn s" onclick={() => (kind = 'chat')}>Add</button>
        </div>
      {/if}
      <div class="one in">
        <ProviderIcon id="voice" size={24} />
        <div class="grow"><strong>Built-in voices</strong><small class="mut">{reads ? 'Not in use' : 'Voice'}, free, on {here}{bytes ? `, ${size(bytes)}` : ''}</small></div>
        {#if bytes && reads}<button class="btn g s" onclick={clear}>{sure ? 'Remove them' : 'Remove'}</button>{/if}
        {#if !services.voice}<button class="btn g s" onclick={() => (kind = 'voice')}>Use a service</button>{/if}
      </div>
    </div>
    {#if !local(services.chat?.provider ?? '')}<LocalModels used={load} />{/if}
    {#if trains}<p class="mut say">Keys stay on the server. Free services may train on what you send.</p>{/if}
  {/if}

  {#if usage?.sent.length}
    <h2>Usage</h2>
    <Usage {usage} />
  {/if}
  {#if usage?.plans.length}
    <h2>Limits</h2>
    <div class="row"><span class="grow">Tell me at 80%</span><Toggle on={app.settings.warnNear !== 'no'} label="Tell me at 80%" change={(v) => flag('warnNear', v)} /></div>
    <div class="row"><span class="grow">Stop at the limit</span><Toggle on={app.settings.stopAtLimit !== 'no'} label="Stop at the limit" change={(v) => flag('stopAtLimit', v)} /></div>
  {/if}
</main>

{#if kind}
  <ServiceSheet {providers} {services} {kind} close={() => (kind = null)} saved={load} />
{/if}

<style>
  .list {
    border-radius: 20px;
    background: var(--s1);
  }
  .one {
    display: flex;
    align-items: center;
    gap: 16px;
    min-height: 72px;
    padding: 14px 16px 14px 20px;
  }
  .one + .one {
    border-top: 1px solid var(--line);
  }
  .one .grow {
    flex: 1;
    min-width: 0;
    display: grid;
    gap: 1px;
  }
  .one .btn {
    flex: none;
  }
  strong {
    font-weight: 600;
  }
  small {
    font-size: var(--t-small);
    overflow-wrap: anywhere;
  }
  .meter {
    height: 4px;
    margin: 9px 0 4px;
    border-radius: 2px;
    overflow: hidden;
    background: var(--s2);
  }
  .meter i {
    display: block;
    height: 100%;
    border-radius: 2px;
    background: var(--fg);
  }
  .say {
    margin: 12px 2px 0;
    font-size: var(--t-small);
  }
</style>
