<script lang="ts">
  // One service: a button to the key, then paste and check.
  import { ExternalLink } from '@lucide/svelte'
  import { untrack } from 'svelte'
  import { del, get, post, put } from '../lib/api'
  import { app, set } from '../lib/app.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import type { Named, Provider, Service, Storage, Voices } from '../lib/types'
  import Fit from './Fit.svelte'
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
    quiet = false,
  }: { providers: Provider[]; services: { chat?: Service; voice?: Service }; kind: Kind; start?: string; close: () => void; saved: () => void; /** The page behind shows what was saved. */ quiet?: boolean } = $props()
  let form = $state({ provider: '', url: '', key: '', shared: false })
  // A provider that does both jobs takes its key once, with a switch for each.
  let use = $state({ chat: false, voice: false })
  let model = $state({ chat: '', voice: '' })
  let models = $state<Record<Kind, Named[]>>({ chat: [], voice: [] })
  let voices = $state<Named[]>([])
  // The voice to try, where a service cannot list the ones it has.
  let voice = $state('')
  let busy = $state(false)
  let checked = $state(false)
  let notes = $state<string[]>([])
  // What has been tried and works, so nothing is saved untried or tried twice.
  let passed = $state<string[]>([])
  let host = $state<Storage>()
  if (app.user?.owner) get<Storage>('/voices/storage').then((s) => (host = s)).catch(() => {})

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
    models = { chat: [], voice: [] }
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

  const input = (k: Kind) => ({ provider: form.provider, url: form.url, key: form.key.trim(), model: model[k], shared: form.shared })
  const mark = (k: Kind) => JSON.stringify([k, form.provider, form.url, form.key.trim(), model[k], k === 'voice' ? voice : ''])
  const works = (k: Kind) => passed.includes(mark(k)) && (k === 'voice' || !!model.chat)
  let ready = $derived(jobs.every(works) && (jobs.length > 0 || KINDS.some((k) => does(k) && mine(k)?.provider === form.provider)))
  let filled = $derived(!!preset && (preset.id !== 'cloudflare' || !!account) && (preset.id === 'ollama' || preset.id === 'lmstudio' || preset.id === 'other' || hasKey || !!form.key.trim()) && !!form.url)

  // Each job is tried on its own, with one very short request.
  async function check() {
    busy = true
    notes = []
    for (const k of jobs) {
      if (works(k) && models[k].length) continue
      try {
        const out = await post<{ models: Named[] | null; voices?: Named[]; works?: boolean; message?: string; model?: string }>('/services/check', { kind: k, ...input(k), ...(voice && k === 'voice' ? { voice } : {}) })
        if (out.models?.length) models[k] = out.models
        if (out.model) model[k] = out.model
        if (out.voices) voices = out.voices
        checked = true
        if (out.works) passed.push(mark(k))
        notes.push(`${LABEL[k]}: ${out.works ? 'works.' : (out.message ?? 'not tried yet.')}`)
      } catch (e) {
        notes.push(`${LABEL[k]}: ${(e as Error).message}`)
      }
    }
    busy = false
  }
  const plans = [['free', 'Free'], [undefined, 'Price not known'], ['paid', 'Paid']] as const
  const label = (m: Named) => m.name + (m.plan ? `, ${m.plan}` : '')

  async function save() {
    busy = true
    try {
      for (const k of KINDS) {
        const s = mine(k)
        if (jobs.includes(k)) {
          await put(`/services/${k}`, input(k))
          // A voice service just added is the one to read with.
          if (k === 'voice' && s?.provider !== form.provider) {
            const first = voice || voices[0]?.id || (await get<Voices>('/voices')).serviceVoices?.[0]?.id
            if (first) await set({ useService: 'yes', serviceVoice: first })
          }
        } else if (does(k) && s?.provider === form.provider) {
          await del(`/services/${k}`) // switched off
        }
      }
      if (!quiet) say('Saved')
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
    // What is saved has worked: sharing it, or switching a job off, needs no new try.
    for (const k of KINDS) if (mine(k)?.provider === id) passed.push(mark(k))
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
    {#if host && (preset.id === 'ollama' || preset.id === 'lmstudio')}<Fit on={host} what="chat" />{/if}
    {#if preset.keyPage}
      <a class="btn g s get" href={preset.keyPage} target="_blank" rel="noreferrer noopener">{preset.id === 'ollama' || preset.id === 'lmstudio' ? `Get ${preset.name}` : 'Get your key'}<ExternalLink size={16} /></a>
    {/if}
    {#if preset.id === 'cloudflare'}
      <label class="field"><span>Account ID</span><input value={account} oninput={(e) => setAccount(e.currentTarget.value)} placeholder="Paste it here" autocapitalize="off" autocomplete="off" spellcheck="false" /></label>
    {:else if preset.id === 'other' || preset.id === 'ollama' || preset.id === 'lmstudio'}
      <label class="field"><span>Address</span><input bind:value={form.url} autocapitalize="off" spellcheck="false" /></label>
    {/if}
    {#if preset.id !== 'ollama' && preset.id !== 'lmstudio'}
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
      {#if models[k].length}
        <label class="field">
          <span>{LABEL[k]} model</span>
          <select bind:value={() => model[k], (v) => ((model[k] = v), check())} disabled={busy}>
            <option value="" disabled>Choose one</option>
            {#if model[k] && !models[k].some((m) => m.id === model[k])}<option value={model[k]}>{model[k]}</option>{/if}
            {#if models[k].some((m) => m.plan)}
              {#each plans as [plan, title] (title)}
                {@const some = models[k].filter((m) => m.plan === plan)}
                {#if some.length}<optgroup label={title}>{#each some as m (m.id)}<option value={m.id}>{label(m)}</option>{/each}</optgroup>{/if}
              {/each}
            {:else}
              {#each models[k] as m (m.id)}<option value={m.id}>{m.name}</option>{/each}
            {/if}
          </select>
        </label>
      {:else if checked}
        <label class="field"><span>{LABEL[k]} model</span><input bind:value={model[k]} autocapitalize="off" spellcheck="false" /></label>
      {/if}
      {#if k === 'voice' && checked && !voices.length}
        <label class="field"><span>Name of a voice</span><input bind:value={voice} autocapitalize="off" spellcheck="false" /></label>
      {/if}
    {/each}
    {#if app.user?.owner}
      <div class="row"><span class="grow">Let people you invite use it</span><Toggle on={form.shared} label="Share with people" change={(v) => (form.shared = v)} /></div>
    {/if}
    <div class="end">
    {#each notes as line (line)}<p class="hint" role="status">{line}</p>{/each}
    {#if !ready && filled && !busy && !notes.length}<p class="mut hint">Check first, then save.</p>{/if}
    <div class="both">
      <button class="btn" class:g={ready} onclick={check} disabled={busy || !jobs.length || !filled}>{busy ? 'Checking…' : 'Check'}</button>
      <button class="btn" class:g={!ready} onclick={save} disabled={busy || !ready}>Save</button>
    </div>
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
  /* Always in reach, however long the form gets. */
  .end {
    position: sticky;
    bottom: 0;
    z-index: 1;
    padding: 6px 0 2px;
    background: linear-gradient(transparent, #161618 14px);
  }
  .both {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
    margin-top: 12px;
  }
</style>
