<script lang="ts">
  // Models already on this computer: used where they are, nothing downloaded.
  import { get, put } from '../lib/api'
  import { app } from '../lib/app.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import { hosting } from '../lib/shell'
  import type { Named } from '../lib/types'
  import ProviderIcon from './ProviderIcon.svelte'

  let { used, quiet = false, found = $bindable([]) }: { used: () => void; quiet?: boolean; found?: string[] } = $props()
  type Program = { provider: string; name: string; models: Named[] }
  let programs = $state<Program[]>([])
  let chosen = $state<Record<string, string>>({})
  let busy = $state('')

  // Ones that only turn text into numbers cannot chat.
  const chats = (models: Named[]) => models.filter((m) => !/embed/i.test(m.id))

  if (app.user?.owner)
    get<Program[]>('/local')
      .then((all) => {
        programs = all.map((p) => ({ ...p, models: chats(p.models) })).filter((p) => p.models.length)
        found = programs.map((p) => p.provider)
      })
      .catch(() => {})

  async function use(p: Program) {
    busy = p.provider
    try {
      await put('/services/chat', { provider: p.provider, model: chosen[p.provider] ?? p.models[0].id })
      if (!quiet) say('Saved')
      used()
    } catch (e) {
      oops(e)
    } finally {
      busy = ''
    }
  }
</script>

{#each programs as p (p.provider)}
  <div class="row in">
    <ProviderIcon id={p.provider} />
    <span class="grow">
      {p.name} is on {hosting ? 'this computer' : 'your server'}
      <select aria-label="Model" bind:value={() => chosen[p.provider] ?? p.models[0].id, (v) => (chosen[p.provider] = v)}>
        {#each p.models as m (m.id)}<option value={m.id}>{m.name}</option>{/each}
      </select>
    </span>
    <button class="btn s" onclick={() => use(p)} disabled={!!busy}>{busy ? 'Trying…' : 'Use it'}</button>
  </div>
{/each}

<style>
  select {
    display: block;
    max-width: 100%;
    font-size: 13.5px;
    color: var(--mut);
    appearance: auto;
  }
  option {
    background: #111112;
  }
</style>
