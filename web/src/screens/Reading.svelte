<script lang="ts">
  import { RotateCcw } from '@lucide/svelte'
  import { app, set } from '../lib/app.svelte'
  import { looks, spacing, spacings } from '../lib/looks'
  import { oops } from '../lib/toast.svelte'
  import Head from '../ui/Head.svelte'
  import Setting from '../ui/Setting.svelte'
  import Toggle from '../ui/Toggle.svelte'

  const talking = [['both', 'Read and answer'], ['voice', 'Read only'], ['chat', 'Answer only'], ['neither', 'Neither']]
  let size = $derived(Number(app.settings.size ?? 20))
  let look = $derived(app.settings.theme ?? 'night')
  const save = (values: Record<string, string>) => set(values).catch(oops)
</script>

<main class="page plain">
  <Head title="Reading" fallback="/" />
  <p class="mut lead">How pages look and what Atrilo does while you read.</p>

  <h2>Page</h2>
  <Setting title="Text size" about="Applies to every book.">
    <span style="font-size:13px">A</span>
    <input type="range" min="15" max="32" step="1" value={size} aria-label="Text size"
      oninput={(e) => (app.settings.size = e.currentTarget.value)} onchange={(e) => save({ size: e.currentTarget.value })} />
    <span style="font-size:20px">A</span>
    <output class="mut">{size} px</output>
    <button class="mut reset" aria-label="Reset text size" title="Reset" disabled={size === 20} onclick={() => save({ size: '20' })}><RotateCcw size={16} /></button>
  </Setting>
  <Setting title="Line spacing" about="The room between lines.">
    <select value={spacing(app.settings.spacing).id} aria-label="Line spacing" onchange={(e) => save({ spacing: e.currentTarget.value })}>
      {#each spacings as o (o.id)}<option value={o.id}>{o.name}</option>{/each}
    </select>
  </Setting>
  <Setting title="Color" about="The page’s background and text.">
    {#each looks as l (l.id)}
      <button class="swatch" class:on={look === l.id} style="background:{l.page};color:{l.ink}" aria-label={l.name} aria-pressed={look === l.id} title={l.name} onclick={() => save({ theme: l.id })}>Aa</button>
    {/each}
  </Setting>

  <h2>While you read</h2>
  <Setting title="Talking" about="Read books aloud, answer questions about them, both or neither.">
    <select value={app.settings.talking ?? 'both'} aria-label="Talking" onchange={(e) => save({ talking: e.currentTarget.value })}>
      {#each talking as [id, name] (id)}<option value={id}>{name}</option>{/each}
    </select>
  </Setting>
  <Setting title="Shorter chapters" about="Offer “In short” on books that explain something.">
    <Toggle on={app.settings.short !== 'no'} label="Shorter chapters" change={(on) => save({ short: on ? 'yes' : 'no' })} />
  </Setting>
  <Setting title="Reading days" about="Count the days you reach your daily goal and show them in your library.">
    {#if app.settings.streaks !== 'no'}
      <select value={app.settings.goal ?? '10'} aria-label="Daily goal" onchange={(e) => save({ goal: e.currentTarget.value })}>
        {#each ['5', '10', '15', '20', '30', '45', '60', '90', '120'] as g (g)}<option value={g}>{g} min</option>{/each}
      </select>
    {/if}
    <Toggle on={app.settings.streaks !== 'no'} label="Reading days" change={(on) => save({ streaks: on ? 'yes' : 'no' })} />
  </Setting>
</main>

<style>
  h2 {
    font-size: 16px;
    font-weight: 600;
    padding: 26px 0 10px;
    border-bottom: 1px solid var(--line);
  }
  input {
    width: 180px;
    accent-color: var(--fg);
  }
  output {
    font-size: 13.5px;
    width: 40px;
  }
  .reset:disabled {
    opacity: 0.4;
  }
  .swatch {
    width: 34px;
    height: 34px;
    border-radius: 17px;
    font-size: 13px;
    box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.18);
  }
  .swatch.on {
    box-shadow: 0 0 0 2px var(--acc);
  }
  select {
    height: 36px;
    padding: 0 14px;
    border-radius: 9px;
    background: rgba(255, 255, 255, 0.07);
    font-size: 14.5px;
  }
  option {
    background: #111112;
  }
</style>
