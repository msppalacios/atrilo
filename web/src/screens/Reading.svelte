<script lang="ts">
  import { RotateCcw } from '@lucide/svelte'
  import { app, set } from '../lib/app.svelte'
  import { GOALS } from '../lib/days'
  import { looks, spacing, spacings } from '../lib/looks'
  import { oops } from '../lib/toast.svelte'
  import Head from '../ui/Head.svelte'
  import LivePage from '../ui/LivePage.svelte'
  import Setting from '../ui/Setting.svelte'
  import Pick from '../ui/Pick.svelte'
  import Toggle from '../ui/Toggle.svelte'

  const talking = [['both', 'Read and answer'], ['voice', 'Read only'], ['chat', 'Answer only'], ['neither', 'Neither']]
  let size = $derived(Number(app.settings.size ?? 20))
  let look = $derived(app.settings.theme ?? 'night')
  let from = $state<HTMLElement>()
  const save = (values: Record<string, string>) => set(values).catch(oops)
</script>

<main class="page plain both">
  <Head fallback="/settings" />
  <div class="live"><LivePage {from} /></div>
  <div class="set">
  <h1 class="disp title" style="margin-bottom:12px">Reading</h1>
  <p class="mut lead">How pages look and what Atrilo does while you read.</p>

  <h2>Page</h2>
  <Setting title="Text size" about="Applies to every book.">
    <span style="font-size:13px">A</span>
    <input type="range" min="15" max="32" step="1" value={size} aria-label="Text size"
      oninput={(e) => (app.settings.size = e.currentTarget.value)} onchange={(e) => save({ size: e.currentTarget.value })} />
    <span style="font-size:20px">A</span>
    <output class="mut">{size} px</output>
    <button class="mut reset tap" aria-label="Reset text size" title="Reset" disabled={size === 20} onclick={() => save({ size: '20' })}><RotateCcw size={16} /></button>
  </Setting>
  <Setting title="Line spacing" about="The room between lines.">
    <span class="now"><Pick value={spacing(app.settings.spacing).id} label="Line spacing" options={spacings.map((o) => ({ value: o.id, label: o.name }))} change={(spacing) => save({ spacing })} /></span>
  </Setting>
  <Setting title="Color" about="The page’s background and text.">
    {#each looks as l (l.id)}
      <button class="swatch tap" class:on={look === l.id} style="background:{l.page};color:{l.ink}" aria-label={l.name} aria-pressed={look === l.id} title={l.name} onclick={(e) => ((from = e.currentTarget), save({ theme: l.id }))}>Aa</button>
    {/each}
  </Setting>

  <h2>While you read</h2>
  <Setting title="Talking" about="Read books aloud, answer questions about them, both or neither.">
    <span class="now"><Pick value={app.settings.talking ?? 'both'} label="Talking" options={talking.map(([value, label]) => ({ value, label }))} change={(talking) => save({ talking })} /></span>
  </Setting>
  <Setting title="Shorter chapters" about="Offer “In short” on books that explain something.">
    <Toggle on={app.settings.short !== 'no'} label="Shorter chapters" change={(on) => save({ short: on ? 'yes' : 'no' })} />
  </Setting>
  <Setting title="Reading days" about="Count the days you reach your daily goal and show them in your library.">
    {#if app.settings.streaks !== 'no'}
      <span class="now"><Pick value={app.settings.goal ?? '10'} label="Daily goal" options={GOALS.map((g) => ({ value: String(g), label: `${g} min` }))} change={(goal) => save({ goal })} /></span>
    {/if}
    <Toggle on={app.settings.streaks !== 'no'} label="Reading days" change={(on) => save({ streaks: on ? 'yes' : 'no' })} />
  </Setting>
  </div>
</main>

<style>
  main > :global(.head) {
    position: relative;
    z-index: 3;
  }
  .live {
    position: sticky;
    top: calc(var(--top) + 4px);
    z-index: 2;
    height: 270px;
    margin-bottom: 18px;
    border-radius: 26px;
    background: #000;
    box-shadow: 0 0 0 30px #000;
    clip-path: inset(-30px 0 0);
  }
  @media (min-width: 900px) {
    .live {
      margin-top: -44px;
    }
  }
  @media (min-width: 1180px) {
    :global(.settings) > .both {
      display: grid;
      grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
      gap: 56px;
      padding: 0 28px 60px 316px;
    }
    .live {
      order: 2;
      top: 28px;
      height: calc(100vh - 56px);
      margin: 28px 0 0;
      box-shadow: none;
      clip-path: none;
    }
    .set {
      padding-top: calc(var(--top) + 72px);
      max-width: 640px;
    }
  }
  h2 {
    font-size: var(--t-head);
    font-weight: 600;
    letter-spacing: -0.02em;
    padding: 26px 0 10px;
    border-bottom: 1px solid var(--line);
  }
  input {
    width: 180px;
    accent-color: var(--fg);
  }
  @media (pointer: coarse) {
    input {
      height: 44px;
      margin: -14px 0;
    }
  }
  output {
    font-size: var(--t-small);
    width: 40px;
  }
  .swatch {
    width: 34px;
    height: 34px;
    border-radius: 17px;
    font-size: var(--t-note);
    box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.18);
  }
  .swatch.on {
    box-shadow: 0 0 0 2px var(--acc);
  }
  .now {
    display: flex;
    align-items: center;
    height: 36px;
    padding: 0 12px 0 14px;
    border-radius: 9px;
    background: rgba(255, 255, 255, 0.07);
    font-size: var(--t-small);
  }
</style>
