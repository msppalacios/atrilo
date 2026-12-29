<script lang="ts">
  // Bring your own model: a button to the key, then paste and check.
  import { ExternalLink } from '@lucide/svelte'
  import { del, get, post, put } from '../lib/api'
  import { app } from '../lib/app.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import type { Named, Provider, Service } from '../lib/types'
  import Head from '../ui/Head.svelte'
  import Sheet from '../ui/Sheet.svelte'
  import Toggle from '../ui/Toggle.svelte'

  type Kind = 'chat' | 'voice'
  let providers = $state<Provider[]>([])
  let services = $state<{ chat?: Service; voice?: Service }>({})
  let usage = $state<{ name: string; kind: string; amount: number }[]>([])
  let kind = $state<Kind | null>(null)
  let form = $state({ provider: '', url: '', key: '', model: '', shared: false })
  let models = $state<Named[]>([])
  let busy = $state(false)
  let checked = $state(false)
  let note = $state('')

  const load = () => {
    get<{ providers: Provider[]; services: { chat?: Service; voice?: Service } }>('/services').then((s) => {
      providers = s.providers
      services = s.services
    }, oops)
    get<typeof usage>('/usage').then((u) => (usage = u), oops)
  }
  load()

  let preset = $derived(providers.find((p) => p.id === form.provider))
  const named = (id: string) => providers.find((p) => p.id === id)?.name ?? id

  function open(k: Kind) {
    const s = services[k]?.mine ? services[k] : undefined
    kind = k
    form = { provider: s?.provider ?? '', url: s?.url ?? '', key: '', model: s?.model ?? '', shared: s?.shared ?? false }
    models = []
    checked = false
    note = ''
  }

  function choose(id: string) {
    const p = providers.find((p) => p.id === id)!
    form = { ...form, provider: id, url: p.url, key: '', model: (kind === 'chat' ? p.model : p.voiceModel) ?? '' }
    models = []
    checked = false
    note = ''
  }

  async function check() {
    busy = true
    note = ''
    try {
      const out = await post<{ models: Named[] | null; warning?: string }>('/services/check', { kind, ...form })
      models = out.models ?? []
      checked = true
      note = out.warning ?? 'It answers.'
      if (!form.model && models.length === 1) form.model = models[0].id
    } catch (e) {
      note = (e as Error).message
    } finally {
      busy = false
    }
  }

  async function save() {
    busy = true
    try {
      await put(`/services/${kind}`, form)
      say('Saved')
      kind = null
      load()
    } catch (e) {
      note = (e as Error).message
    } finally {
      busy = false
    }
  }

  async function remove() {
    await del(`/services/${kind}`).catch(oops)
    kind = null
    load()
  }
</script>

<main class="page plain">
  <Head title="Services and usage" fallback="/settings" />
  <p class="mut">Use a model from any provider. Keys stay on the server. Free model services may train on what you send.</p>
  {#each [['chat', 'Chat'], ['voice', 'Voice']] as const as [k, label] (k)}
    <button class="row" onclick={() => open(k)}>
      <span class="grow">{label}<br /><small class="mut">{services[k] ? `${named(services[k]!.provider)}${services[k]!.model ? ', ' + services[k]!.model : ''}` : k === 'voice' ? 'Built-in voice' : 'Not set up'}</small></span>
      <span class="mut">{services[k] ? (services[k]!.mine ? 'Change' : 'Shared with you') : 'Add'}</span>
    </button>
  {/each}

  <h2 class="mut">Sent this month</h2>
  {#each usage as u (u.name + u.kind)}
    <div class="row"><span class="grow">{u.name}, {u.kind}</span><span class="val">{u.amount.toLocaleString('en-US')} characters</span></div>
  {:else}
    <p class="empty">Nothing has been sent to a service.</p>
  {/each}
</main>

{#if kind}
  <Sheet close={() => (kind = null)} title={kind === 'chat' ? 'Chat model' : 'Voice service'}>
    <label class="field">
      <span>Service</span>
      <select value={form.provider} onchange={(e) => choose(e.currentTarget.value)}>
        <option value="" disabled>Choose one</option>
        {#each providers.filter((p) => (kind === 'chat' ? p.chat : p.voice)) as p (p.id)}<option value={p.id}>{p.name}</option>{/each}
      </select>
    </label>
    {#if preset}
      {#if preset.note}<p class="mut hint">{preset.note}</p>{/if}
      {#if preset.keyPage}
        <a class="btn g s get" href={preset.keyPage} target="_blank" rel="noreferrer noopener">{preset.id === 'ollama' ? 'Get Ollama' : 'Get your key'}<ExternalLink size={16} /></a>
      {/if}
      {#if preset.id === 'other' || preset.id === 'cloudflare' || preset.id === 'ollama'}
        <label class="field"><span>Address</span><input bind:value={form.url} autocapitalize="off" spellcheck="false" /></label>
      {/if}
      {#if preset.id !== 'ollama'}
        <label class="field"><span>Key</span><input type="password" bind:value={form.key} placeholder={services[kind]?.hasKey && services[kind]?.provider === form.provider ? 'Saved' : 'Paste it here'} autocomplete="off" /></label>
      {/if}
      {#if checked || form.model}
        <label class="field">
          <span>Model</span>
          <input bind:value={form.model} list="models" autocapitalize="off" spellcheck="false" />
          <datalist id="models">{#each models as m (m.id)}<option value={m.id}>{m.name}</option>{/each}</datalist>
        </label>
      {/if}
      {#if app.user?.owner}
        <div class="row"><span class="grow">Let people you invite use it</span><Toggle on={form.shared} label="Share with people" change={(v) => (form.shared = v)} /></div>
      {/if}
      {#if note}<p class="hint" role="status">{note}</p>{/if}
      <div class="both">
        <button class="btn g" onclick={check} disabled={busy}>{busy ? 'Checking…' : 'Check'}</button>
        <button class="btn" onclick={save} disabled={busy || (kind === 'chat' && !form.model)}>Save</button>
      </div>
      {#if services[kind]?.mine}<button class="row" onclick={remove}><span class="grow mut">Remove this service</span></button>{/if}
    {/if}
  </Sheet>
{/if}

<style>
  h2 {
    font-size: 13.5px;
    font-weight: 500;
    margin: 30px 0 2px;
  }
  .hint {
    font-size: 14.5px;
    margin: 10px 0;
  }
  .get {
    margin: 6px 0;
  }
  .both {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
    margin-top: 16px;
  }
</style>
