<script lang="ts">
  // Bring your own model: a button to the key, then paste and check.
  import { ExternalLink } from '@lucide/svelte'
  import { del, get, post, put } from '../lib/api'
  import { app, set } from '../lib/app.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import type { Named, Provider, Service, Voices } from '../lib/types'
  import Head from '../ui/Head.svelte'
  import Sheet from '../ui/Sheet.svelte'
  import Toggle from '../ui/Toggle.svelte'

  type Kind = 'chat' | 'voice'
  let providers = $state<Provider[]>([])
  let services = $state<{ chat?: Service; voice?: Service }>({})
  let usage = $state<{ name: string; kind: string; amount: number }[]>([])
  let kind = $state<Kind | null>(null)
  let form = $state({ provider: '', url: '', key: '', shared: false })
  // A provider that does both jobs takes its key once, with a switch for each.
  let use = $state({ chat: false, voice: false })
  let model = $state({ chat: '', voice: '' })
  let models = $state<Named[]>([])
  let voices = $state<Named[]>([])
  let busy = $state(false)
  let checked = $state(false)
  let notes = $state<string[]>([])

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

  const KINDS = ['chat', 'voice'] as const
  const LABEL = { chat: 'Chat', voice: 'Voice' }
  const mine = (k: Kind) => (services[k]?.mine ? services[k] : undefined)
  const does = (k: Kind) => (k === 'chat' ? preset?.chat : preset?.voice)
  let both = $derived(!!preset?.chat && !!preset?.voice)
  let jobs = $derived(KINDS.filter((k) => does(k) && use[k]))
  let hasKey = $derived(KINDS.some((k) => mine(k)?.hasKey && mine(k)?.provider === form.provider))

  function open(k: Kind) {
    const s = mine(k)
    kind = k
    form = { provider: s?.provider ?? '', url: s?.url ?? '', key: '', shared: s?.shared ?? false }
    if (s) switches(s.provider)
    reset()
  }

  // The job you opened is on. The other joins it unless you gave it a service of its own.
  function switches(id: string) {
    const p = providers.find((p) => p.id === id)!
    for (const k of KINDS) {
      const s = mine(k)
      use[k] = (k === 'chat' ? p.chat : p.voice) && (k === kind || !s || s.provider === id)
      model[k] = s?.provider === id ? s.model : ((k === 'chat' ? p.model : p.voiceModel) ?? '')
    }
  }

  function reset() {
    models = []
    voices = []
    checked = false
    notes = []
  }

  function choose(id: string) {
    const p = providers.find((p) => p.id === id)!
    const saved = KINDS.map(mine).find((s) => s?.provider === id)
    form = { ...form, provider: id, url: saved?.url || p.url, key: '' }
    switches(id)
    reset()
  }

  const input = (k: Kind) => ({ ...form, model: model[k] })

  // Each job is tried on its own, with one very short request.
  async function check() {
    busy = true
    notes = []
    for (const k of jobs) {
      try {
        const out = await post<{ models: Named[] | null; voices?: Named[]; works?: boolean; message?: string }>('/services/check', { kind: k, ...input(k) })
        if (out.models?.length) models = out.models
        // Only one to choose from: take it, and try it.
        if (k === 'chat' && !model.chat && models.length === 1) {
          model.chat = models[0].id
          Object.assign(out, await post('/services/check', { kind: k, ...input(k) }))
        }
        if (out.voices) voices = out.voices
        checked = true
        notes.push(`${LABEL[k]}: ${out.works ? 'works.' : (out.message ?? 'not tried yet.')}`)
      } catch (e) {
        notes.push(`${LABEL[k]}: ${(e as Error).message}`)
      }
    }
    busy = false
  }

  async function save() {
    busy = true
    try {
      for (const k of KINDS) {
        const s = mine(k)
        if (jobs.includes(k)) {
          await put(`/services/${k}`, input(k))
          // A voice service just added is the one to read with.
          if (k === 'voice' && s?.provider !== form.provider) {
            const first = voices[0]?.id ?? (await get<Voices>('/voices')).serviceVoices?.[0]?.id
            if (first) await set({ useService: 'yes', serviceVoice: first })
          }
        } else if (does(k) && s?.provider === form.provider) {
          await del(`/services/${k}`) // switched off
        }
      }
      say('Saved')
      kind = null
    } catch (e) {
      notes = [(e as Error).message]
    } finally {
      busy = false
      load()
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
  <Sheet close={() => (kind = null)} title={both && jobs.length === 2 ? 'Chat and voices' : kind === 'chat' ? 'Chat model' : 'Voice service'}>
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
        <label class="field"><span>Key</span><input type="password" bind:value={form.key} placeholder={hasKey ? 'Saved' : 'Paste it here'} autocomplete="off" /></label>
      {/if}
      {#if both}
        {#each KINDS as k (k)}
          <div class="row">
            <span class="grow">Use it for {k === 'chat' ? 'chat' : 'voices'}{#if mine(k) && mine(k)!.provider !== form.provider}<br /><small class="mut">{use[k] ? 'Replaces' : 'Now'} {named(mine(k)!.provider)}</small>{/if}</span>
            <Toggle on={use[k]} label={`Use it for ${k}`} change={(v) => ((use[k] = v), (notes = []))} />
          </div>
        {/each}
      {/if}
      {#each jobs as k (k)}
        {#if checked || model[k]}
          <label class="field">
            <span>{LABEL[k]} model</span>
            <input bind:value={model[k]} list="models" autocapitalize="off" spellcheck="false" />
          </label>
        {/if}
      {/each}
      <datalist id="models">{#each models as m (m.id)}<option value={m.id}>{m.name}</option>{/each}</datalist>
      {#if app.user?.owner}
        <div class="row"><span class="grow">Let people you invite use it</span><Toggle on={form.shared} label="Share with people" change={(v) => (form.shared = v)} /></div>
      {/if}
      {#each notes as line (line)}<p class="hint" role="status">{line}</p>{/each}
      {#if checked && jobs.includes('chat') && !model.chat}<p class="mut hint">Pick a chat model{both ? ', or switch chat off' : ''}.</p>{/if}
      <div class="both">
        <button class="btn g" onclick={check} disabled={busy || !jobs.length}>{busy ? 'Working…' : 'Check'}</button>
        <button class="btn" onclick={save} disabled={busy || (jobs.includes('chat') && !model.chat)}>Save</button>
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
