<script lang="ts">
  // The size of the words on the page: a slider that stops at each size.
  import { RotateCcw } from '@lucide/svelte'
  import { app } from '../lib/app.svelte'

  let { save }: { save: (size: string) => void } = $props()
  const SIZES = [15, 16, 18, 20, 22, 24, 26, 28, 30, 32]
  let size = $derived(Number(app.settings.size ?? 20))
  // A size chosen before there were stops sits at the nearest one.
  let at = $derived(SIZES.reduce((best, s, i) => (Math.abs(s - size) < Math.abs(SIZES[best] - size) ? i : best), 0))
</script>

<div class="size">
  <span class="a" aria-hidden="true">A</span>
  <div class="track" style="--at:{at / (SIZES.length - 1)}">
    {#each SIZES as s, i (s)}<i class:past={i <= at} style="--i:{i / (SIZES.length - 1)}"></i>{/each}
    <input type="range" min="0" max={SIZES.length - 1} step="1" value={at} aria-label="Text size" aria-valuetext="{size} px"
      oninput={(e) => (app.settings.size = String(SIZES[Number(e.currentTarget.value)]))} onchange={(e) => save(String(SIZES[Number(e.currentTarget.value)]))} />
  </div>
  <span class="a big" aria-hidden="true">A</span>
  <button class="tap" aria-label="Reset text size" title="Reset" onclick={() => save('20')} disabled={size === 20}><RotateCcw size={18} /></button>
</div>

<style>
  .size {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 4px 8px 4px 18px;
    border-radius: 28px;
    background: rgba(255, 255, 255, 0.07);
  }
  .a {
    font-size: 14px;
  }
  .big {
    font-size: 23px;
  }
  /* The handle's middle runs from half a handle in to half a handle short. */
  .track {
    --knob: 28px;
    position: relative;
    flex: 1;
    min-width: 0;
    height: 48px;
  }
  .track:before,
  .track:after {
    content: '';
    position: absolute;
    top: 22px;
    left: calc(var(--knob) / 2);
    height: 4px;
    border-radius: 2px;
    width: calc(100% - var(--knob));
    background: rgba(255, 255, 255, 0.18);
  }
  .track:after {
    width: calc((100% - var(--knob)) * var(--at));
    background: var(--fg);
  }
  i {
    position: absolute;
    top: 20px;
    left: calc(var(--knob) / 2 - 4px + (100% - var(--knob)) * var(--i));
    width: 8px;
    height: 8px;
    border-radius: 4px;
    background: #5a5a5f;
  }
  i.past {
    background: var(--fg);
  }
  input {
    position: relative;
    z-index: 1;
    width: 100%;
    height: 48px;
    margin: 0;
    appearance: none;
    background: none;
  }
  input::-webkit-slider-thumb {
    appearance: none;
    width: var(--knob);
    height: var(--knob);
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.45);
  }
  input::-moz-range-thumb {
    width: var(--knob);
    height: var(--knob);
    border: 0;
    border-radius: 50%;
    background: #fff;
  }
  button {
    flex: none;
    width: 40px;
    height: 40px;
    display: grid;
    place-items: center;
  }
  button:disabled {
    opacity: 0.35;
  }
</style>
