<script lang="ts">
  // Models already on this computer: used where they are, nothing downloaded.
  import { get, put } from '../lib/api'
  import { app } from '../lib/app.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import { computer, place } from '../lib/place'
  import type { Named } from '../lib/types'
  import Pick from './Pick.svelte'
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
      {p.name} is on {computer() ? `this ${place()}` : 'your server'}
      <span class="which"><Pick value={chosen[p.provider] ?? p.models[0].id} label="Model" options={p.models.map((m) => ({ value: m.id, label: m.name }))} change={(v) => (chosen[p.provider] = v)} /></span>
    </span>
    <button class="btn s" onclick={() => use(p)} disabled={!!busy}>{busy ? 'Trying…' : 'Use it'}</button>
  </div>
{/each}

<style>
  .which {
    display: block;
    font-size: var(--t-small);
    color: var(--mut);
  }
</style>
