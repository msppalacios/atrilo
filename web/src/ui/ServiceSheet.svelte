<script lang="ts">
  // One service: a button to the key, then paste and check.
  import { ExternalLink } from '@lucide/svelte'
  import { untrack } from 'svelte'
  import { del, get, post, put } from '../lib/api'
  import { app, set } from '../lib/app.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import type { Named, Provider, Service, Voices } from '../lib/types'
  import Sheet from './Sheet.svelte'
  import Toggle from './Toggle.svelte'

  type Kind = 'chat' | 'voice'
  let {
    providers,
    services,
    kind,
    start = '',
    close,
    saved,
  }: { providers: Provider[]; services: { chat?: Service; voice?: Service }; kind: Kind; start?: string; close: () => void; saved: () => void } = $props()
  let form = $state({ provider: '', url: '', key: '', shared: false })
  // A provider that does both jobs takes its key once, with a switch for each.
  let use = $state({ chat: false, voice: false })
  let model = $state({ chat: '', voice: '' })
  let models = $state<Named[]>([])
  let voices = $state<Named[]>([])
  let busy = $state(false)
  let checked = $state(false)
  let notes = $state<string[]>([])

  // Cloudflare shows an account ID and a token; the address is made from the ID.
  const CLOUDFLARE = /accounts\/([^/]+)\/ai/
  let account = $state('')
  function setAccount(typed: string) {
    // The whole address, or a dashboard link, holds the ID too.
    account = typed.match(/[0-9a-f]{32}/i)?.[0] ?? typed.trim()
    form.url = `https://api.cloudflare.com/client/v4/accounts/${account || 'ACCOUNT_ID'}/ai/v1`
    reset()
  }
  const idIn = (url: string) => {
    const id = url.match(CLOUDFLARE)?.[1] ?? ''
    return id === 'ACCOUNT_ID' ? '' : id
  }

  let preset = $derived(providers.find((p) => p.id === form.provider))
  const named = (id: string) => providers.find((p) => p.id === id)?.name ?? id

  const KINDS = ['chat', 'voice'] as const
  const LABEL = { chat: 'Chat', voice: 'Voice' }
  const mine = (k: Kind) => (services[k]?.mine ? services[k] : undefined)
  const does = (k: Kind) => (k === 'chat' ? preset?.chat : preset?.voice)
  let both = $derived(!!preset?.chat && !!preset?.voice)
  let jobs = $derived(KINDS.filter((k) => does(k) && use[k]))
  let hasKey = $derived(KINDS.some((k) => mine(k)?.hasKey && mine(k)?.provider === form.provider))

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
    account = idIn(form.url)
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
      saved()
      close()
    } catch (e) {
      notes = [(e as Error).message]
    } finally {
      busy = false
    }
  }

  async function remove() {
    await del(`/services/${kind}`).catch(oops)
    saved()
    close()
  }

  // Opened from the service already set up, or from the one tapped.
  untrack(() => {
    const s = mine(kind)
    const id = start || s?.provider
    if (!id) return
    if (start && start !== s?.provider) return choose(start)
    form = { provider: id, url: s?.url ?? '', key: '', shared: s?.shared ?? false }
    account = idIn(form.url)
    switches(id)
  })
</script>

<Sheet {close} kind="form" title={both && jobs.length === 2 ? 'Chat and voices' : kind === 'chat' ? 'Chat model' : 'Voice service'}>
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
    {#if preset.id === 'cloudflare'}
      <label class="field"><span>Account ID</span><input value={account} oninput={(e) => setAccount(e.currentTarget.value)} placeholder="Paste it here" autocapitalize="off" autocomplete="off" spellcheck="false" /></label>
    {:else if preset.id === 'other' || preset.id === 'ollama'}
      <label class="field"><span>Address</span><input bind:value={form.url} autocapitalize="off" spellcheck="false" /></label>
    {/if}
    {#if preset.id !== 'ollama'}
      <label class="field"><span>{preset.id === 'cloudflare' ? 'API token' : 'API key'}</span><input type="password" bind:value={form.key} placeholder={hasKey ? 'Saved' : 'Paste it here'} autocomplete="off" /></label>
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
          {#if k === 'chat' && models.length}
            <select bind:value={model.chat}>
              <option value="" disabled>Choose one</option>
              {#if model.chat && !models.some((m) => m.id === model.chat)}<option value={model.chat}>{model.chat}</option>{/if}
              {#each models as m (m.id)}<option value={m.id}>{m.name}</option>{/each}
            </select>
          {:else}
            <input bind:value={model[k]} autocapitalize="off" spellcheck="false" />
          {/if}
        </label>
      {/if}
    {/each}
    {#if app.user?.owner}
      <div class="row"><span class="grow">Let people you invite use it</span><Toggle on={form.shared} label="Share with people" change={(v) => (form.shared = v)} /></div>
    {/if}
    {#each notes as line (line)}<p class="hint" role="status">{line}</p>{/each}
    {#if checked && jobs.includes('chat') && !model.chat}<p class="mut hint">Pick a chat model{both ? ', or switch chat off' : ''}.</p>{/if}
    <div class="both">
      <button class="btn g" onclick={check} disabled={busy || !jobs.length || (preset.id === 'cloudflare' && !account)}>{busy ? 'Working…' : 'Check'}</button>
      <button class="btn" onclick={save} disabled={busy || (jobs.includes('chat') && !model.chat) || (preset.id === 'cloudflare' && !account)}>Save</button>
    </div>
    {#if services[kind]?.mine}<button class="row" onclick={remove}><span class="grow mut">Remove this service</span></button>{/if}
  {/if}
</Sheet>

<style>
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
