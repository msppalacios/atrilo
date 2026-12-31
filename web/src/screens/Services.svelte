<script lang="ts">
  // Bring your own model: one already on this computer, or one from a provider.
  import { del, get } from '../lib/api'
  import { app, set, wants } from '../lib/app.svelte'
  import { restart } from '../lib/player.svelte'
  import { hosting } from '../lib/shell'
  import { oops } from '../lib/toast.svelte'
  import type { Provider, Service, Usage, Voices } from '../lib/types'
  import { chosenVoice } from '../lib/voices.svelte'
  import Head from '../ui/Head.svelte'
  import LocalModels from '../ui/LocalModels.svelte'
  import ProviderIcon from '../ui/ProviderIcon.svelte'
  import ServiceSheet from '../ui/ServiceSheet.svelte'
  import Toggle from '../ui/Toggle.svelte'
  import VoicePicker from '../ui/VoicePicker.svelte'

  type Kind = 'chat' | 'voice'
  // Settings shows one part at a time in a wide window, and all of them on a phone.
  let { only }: { only?: Kind | 'spending' } = $props()
  const PAGES = {
    all: ['Services and usage', 'Use a model from any provider. Keys stay on the server. Free model services may train on what you send.'],
    voice: ['Voice', 'Who reads to you. The built-in voice is free and nothing leaves the server.'],
    chat: ['Chat', 'The model that answers questions about your books. Free services may train on what you send.'],
    spending: ['Spending', 'What has gone to paid or free services this month.'],
  }
  let [title, about] = $derived(PAGES[only ?? 'all'])
  let kinds = $derived(([['chat', 'Chat'], ['voice', 'Voice']] as const).filter(([k]) => !only || only === k))

  // What the built-in voice takes on disk, so it can be taken off again.
  let voiceBytes = $state(0)
  if (app.user?.owner) get<{ kept: number }>('/voices/storage').then((v) => (voiceBytes = v.kept)).catch(() => {})
  let sure = $state(false)
  async function removeVoice() {
    if (!sure) return void (sure = true)
    await del('/voices/download').then(() => (voiceBytes = 0), oops)
    sure = false
  }

  // The voice for every book that has none of its own.
  let data = $state<Voices | null>(null)
  const loadVoices = () => get<Voices>('/voices').then((v) => (data = v)).catch(oops)
  let now = $derived(chosenVoice(app.settings, data))
  async function use(id: string, built: boolean) {
    await set(built ? { useService: 'no', voice: id } : { useService: 'yes', serviceVoice: id }).catch(oops)
    restart()
  }
  let providers = $state<Provider[]>([])
  let services = $state<{ chat?: Service; voice?: Service }>({})
  let usage = $state<Usage>({ sent: [], plans: [] })
  let kind = $state<Kind | null>(null)

  const load = () => {
    get<{ providers: Provider[]; services: { chat?: Service; voice?: Service } }>('/services').then((s) => {
      providers = s.providers
      services = s.services
    }, oops)
    if (only === 'voice') loadVoices()
    get<Usage>('/usage').then((u) => (usage = u), oops)
  }
  load()

  const named = (id: string) => providers.find((p) => p.id === id)?.name ?? id

  type Plan = Usage['plans'][number]
  const share = (p: Plan) => Math.min(100, Math.round((p.used / p.limit) * 100))
  const count = (n: number) => Math.max(0, Math.round(n)).toLocaleString('en-US')
  const taken = (p: Plan) => (p.unit === 'usd' ? `$${p.used.toFixed(2)} of $${p.limit.toFixed(2)}` : `${share(p)}%`)
  const rest = (p: Plan) =>
    p.unit === 'usd'
      ? 'The limit set on this key'
      : `${count(p.limit - p.used)} characters left${p.resets ? `, resets ${new Date(p.resets * 1000).toLocaleDateString('en-US', { month: 'long', day: 'numeric' })}` : ''}`
  const flag = (key: 'warnNear' | 'stopAtLimit', on: boolean) => set({ [key]: on ? 'yes' : 'no' }).catch(oops)
</script>

<main class="page plain">
  <Head {title} fallback="/settings" />
  <p class="mut lead">{about}</p>
  {#each kinds as [k, label] (k)}
    <button class="row" onclick={() => (kind = k)}>
      {#if services[k]}<ProviderIcon id={services[k]!.provider} />{:else}<ProviderIcon id={k === 'chat' ? 'chat' : 'voice'} />{/if}
      <span class="grow">{only ? 'Service' : label}<br /><small class="mut">{services[k] ? `${named(services[k]!.provider)}${services[k]!.model ? ', ' + services[k]!.model : ''}` : k === 'voice' ? 'Built-in voice' : 'Not set up'}</small></span>
      <span class="mut">{services[k] ? (services[k]!.mine ? 'Change' : 'Shared with you') : 'Add'}</span>
    </button>
  {/each}
  {#if only === 'voice'}
    {#if wants.voice && data}
      <h2 class="reads">Reads your books: <b>{now.name}</b></h2>
      <VoicePicker {data} current={now.id} service={now.service} {use} reload={loadVoices} />
    {/if}
    {#if voiceBytes}
      <div class="row files">
        <span class="grow">Built-in voices<br /><small class="mut">{Math.round(voiceBytes / 1e6)} MB on {hosting ? 'this computer' : 'this server'}</small></span>
        <button class="btn g s" onclick={removeVoice}>{sure ? 'Remove it' : 'Remove'}</button>
      </div>
    {/if}
  {/if}

  {#if providers.length && !services.chat && (!only || only === 'chat')}<LocalModels used={load} />{/if}

  {#if !only || only === 'spending'}
  {#each usage.plans as p (p.kind + p.provider)}
    <div class="plan">
      <div class="top"><span>{named(p.provider)}</span><span>{taken(p)}</span></div>
      <div class="meter" role="meter" aria-label={named(p.provider)} aria-valuemin="0" aria-valuemax="100" aria-valuenow={share(p)}><i style="width:{share(p)}%"></i></div>
      <small class="mut">{rest(p)}</small>
    </div>
  {/each}
  <div class="row"><span class="grow">Built-in voice<br /><small class="mut">Runs on {hosting ? 'this computer' : 'the server'}, nothing to pay</small></span><span class="val">Free</span></div>
  {#if usage.plans.length}
    <div class="row"><span class="grow">Tell me at 80%</span><Toggle on={app.settings.warnNear !== 'no'} label="Tell me at 80%" change={(v) => flag('warnNear', v)} /></div>
    <div class="row"><span class="grow">Stop paid services at the limit</span><Toggle on={app.settings.stopAtLimit !== 'no'} label="Stop paid services at the limit" change={(v) => flag('stopAtLimit', v)} /></div>
  {/if}
  <h2 class="mut">Sent this month</h2>
  {#each usage.sent as u (u.name + u.kind)}
    <div class="row"><span class="grow">{u.name}, {u.kind}</span><span class="val">{u.amount.toLocaleString('en-US')} characters</span></div>
  {:else}
    <p class="empty">Nothing has been sent to a service.</p>
  {/each}
  {/if}
</main>

{#if kind}
  <ServiceSheet {providers} {services} {kind} close={() => (kind = null)} saved={load} />
{/if}

<style>
  h2 {
    font-size: 13.5px;
    font-weight: 500;
    margin: 30px 0 2px;
  }
  .files {
    margin-top: 22px;
    border-top: 1px solid var(--line);
  }
  .reads {
    font-size: 16px;
    color: var(--mut);
    margin: 30px 0 14px;
  }
  .reads b {
    font-weight: 600;
    color: var(--fg);
  }
  .plan {
    padding: 16px 0;
    border-bottom: 1px solid var(--line);
  }
  .top {
    display: flex;
    justify-content: space-between;
    gap: 16px;
  }
  .meter {
    height: 3px;
    border-radius: 2px;
    background: var(--s2);
    margin: 12px 0 8px;
  }
  .meter i {
    display: block;
    height: 100%;
    border-radius: 2px;
    background: var(--fg);
  }
</style>
