<script lang="ts">
  // Bring your own model: one already on this computer, or one from a provider.
  import { ChevronRight } from '@lucide/svelte'
  import { del, get } from '../lib/api'
  import { app, wants } from '../lib/app.svelte'
  import { go } from '../lib/router.svelte'
  import { hosting } from '../lib/shell'
  import { oops } from '../lib/toast.svelte'
  import type { Provider, Service } from '../lib/types'
  import Head from '../ui/Head.svelte'
  import LocalModels from '../ui/LocalModels.svelte'
  import ProviderIcon from '../ui/ProviderIcon.svelte'
  import ServiceSheet from '../ui/ServiceSheet.svelte'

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
  let sound = $derived(app.settings.sound ? app.settings.sound[0].toUpperCase() + app.settings.sound.slice(1).replace('amp', 'amplight') : 'Off')
  let providers = $state<Provider[]>([])
  let services = $state<{ chat?: Service; voice?: Service }>({})
  let usage = $state<{ name: string; kind: string; amount: number }[]>([])
  let kind = $state<Kind | null>(null)

  const load = () => {
    get<{ providers: Provider[]; services: { chat?: Service; voice?: Service } }>('/services').then((s) => {
      providers = s.providers
      services = s.services
    }, oops)
    get<typeof usage>('/usage').then((u) => (usage = u), oops)
  }
  load()

  const named = (id: string) => providers.find((p) => p.id === id)?.name ?? id
</script>

<main class="page plain">
  <Head {title} fallback="/settings" />
  <p class="mut lead">{about}</p>
  {#if only === 'voice'}
    {#if wants.voice}
      <button class="row" onclick={() => go('/voices')}><span class="grow">Reading voice</span><span class="val">Choose<ChevronRight size={17} /></span></button>
      <button class="row" onclick={() => go('/sounds')}><span class="grow">Soundscape</span><span class="val">{sound}<ChevronRight size={17} /></span></button>
    {/if}
    {#if voiceBytes}
      <div class="row">
        <span class="grow">Built-in voice<br /><small class="mut">{Math.round(voiceBytes / 1e6)} MB on {hosting ? 'this computer' : 'this server'}</small></span>
        <button class="btn g s" onclick={removeVoice}>{sure ? 'Remove it' : 'Remove'}</button>
      </div>
    {/if}
  {/if}
  {#each kinds as [k, label] (k)}
    <button class="row" onclick={() => (kind = k)}>
      {#if services[k]}<ProviderIcon id={services[k]!.provider} />{:else}<ProviderIcon id={k === 'chat' ? 'chat' : 'voice'} />{/if}
      <span class="grow">{only ? 'Service' : label}<br /><small class="mut">{services[k] ? `${named(services[k]!.provider)}${services[k]!.model ? ', ' + services[k]!.model : ''}` : k === 'voice' ? 'Built-in voice' : 'Not set up'}</small></span>
      <span class="mut">{services[k] ? (services[k]!.mine ? 'Change' : 'Shared with you') : 'Add'}</span>
    </button>
  {/each}

  {#if providers.length && !services.chat && (!only || only === 'chat')}<LocalModels used={load} />{/if}

  {#if !only || only === 'spending'}
  <h2 class="mut">Sent this month</h2>
  {#each usage as u (u.name + u.kind)}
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
</style>
