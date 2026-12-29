<script lang="ts">
  // Bring your own model: one already on this computer, or one from a provider.
  import { get } from '../lib/api'
  import { oops } from '../lib/toast.svelte'
  import type { Provider, Service } from '../lib/types'
  import Head from '../ui/Head.svelte'
  import LocalModels from '../ui/LocalModels.svelte'
  import ProviderIcon from '../ui/ProviderIcon.svelte'
  import ServiceSheet from '../ui/ServiceSheet.svelte'

  type Kind = 'chat' | 'voice'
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
  <Head title="Services and usage" fallback="/settings" />
  <p class="mut">Use a model from any provider. Keys stay on the server. Free model services may train on what you send.</p>
  {#each [['chat', 'Chat'], ['voice', 'Voice']] as const as [k, label] (k)}
    <button class="row" onclick={() => (kind = k)}>
      {#if services[k]}<ProviderIcon id={services[k]!.provider} />{:else}<ProviderIcon id={k === 'chat' ? 'chat' : 'voice'} />{/if}
      <span class="grow">{label}<br /><small class="mut">{services[k] ? `${named(services[k]!.provider)}${services[k]!.model ? ', ' + services[k]!.model : ''}` : k === 'voice' ? 'Built-in voice' : 'Not set up'}</small></span>
      <span class="mut">{services[k] ? (services[k]!.mine ? 'Change' : 'Shared with you') : 'Add'}</span>
    </button>
  {/each}

  {#if providers.length && !services.chat}<LocalModels used={load} />{/if}

  <h2 class="mut">Sent this month</h2>
  {#each usage as u (u.name + u.kind)}
    <div class="row"><span class="grow">{u.name}, {u.kind}</span><span class="val">{u.amount.toLocaleString('en-US')} characters</span></div>
  {:else}
    <p class="empty">Nothing has been sent to a service.</p>
  {/each}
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
