<script lang="ts">
  import { ChevronRight } from '@lucide/svelte'
  import { get, patch } from '../lib/api'
  import { restart } from '../lib/player.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Named, Person } from '../lib/types'
  import Head from '../ui/Head.svelte'
  import Sheet from '../ui/Sheet.svelte'

  let { id }: { id: number } = $props()

  let people = $state<Person[] | null>(null)
  let voices = $state<Named[]>([])
  let open = $state<Person | null>(null)

  const load = () =>
    get<{ people: Person[]; voices: Named[] }>(`/books/${id}/cast`).then((c) => ((people = c.people), (voices = c.voices))).catch(oops)
  load()

  const name = (voice: string) => voices.find((v) => v.id === voice)?.name ?? ''

  async function pick(voice: string) {
    if (!open) return
    await patch(`/books/${id}/cast/${open.id}`, { voice }).catch(oops)
    open = null
    await load()
    restart()
  }
</script>

<main class="page">
  <Head title="Cast" fallback="/book/{id}/voice" />
  <p class="mut intro">People appear as you reach them.</p>
  {#if people}
    {#each people as p (p.id)}
      <button class="row" onclick={() => (open = p)}>
        <span class="grow"><b class="disp">{p.name}</b><br /><small class="mut">{p.about}</small></span>
        <span class="val">{name(p.voice)}<ChevronRight size={17} /></span>
      </button>
    {:else}
      <p class="mut">No one yet. Listen for a while.</p>
    {/each}
    {#if people.length}<p class="mut hint">Wrong voice on a line? Select the line and choose Voice.</p>{/if}
  {/if}
</main>

{#if open}
  <Sheet close={() => (open = null)} title={open.name}>
    {#each voices as v (v.id)}
      <button class="row" onclick={() => pick(v.id)}><span class="grow">{v.name}</span>{#if open.voice === v.id}<span class="mut">✓</span>{/if}</button>
    {/each}
  </Sheet>
{/if}

<style>
  .intro {
    margin-bottom: 16px;
  }
  b {
    font-size: 22px;
  }
  .val {
    display: flex;
    align-items: center;
    gap: 4px;
    color: var(--mut);
  }
  .hint {
    margin-top: 24px;
    font-size: 14.5px;
  }
</style>
