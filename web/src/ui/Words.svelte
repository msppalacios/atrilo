<script lang="ts">
  // A line that is said rather than shown: its words come up one after another, and
  // when another line takes its place the old one goes first.
  import { calm, OUT } from '../lib/motion'

  let { text, delay = 0 }: { text: string; delay?: number } = $props()
  const parts = (t: string) => t.split(/\s+/).filter(Boolean)

  function come(node: HTMLElement) {
    if (calm()) return { duration: 200, css: (t: number) => `opacity:${t}` }
    const els = [...node.children] as HTMLElement[]
    // A long line takes no longer than a short one.
    const step = Math.min(38, 620 / els.length)
    els.forEach((el, i) => el.animate({ opacity: [0, 1], transform: ['translateY(.42em)', 'none'] }, { duration: 620, delay: delay + 120 + i * step, easing: OUT, fill: 'backwards' }))
    return { duration: 0 }
  }
  const go = (_node: Element) => ({ duration: calm() ? 1 : 180, css: (t: number) => `opacity:${t}` })
</script>

<span class="words">
  {#key text}<span class="set" in:come|global out:go>{#each parts(text) as w, i (i)}<span>{w + " "}</span>{/each}</span>{/key}
</span>

<style>
  .words {
    display: grid;
  }
  .set {
    grid-area: 1 / 1;
  }
  .set > span {
    display: inline-block;
    white-space: pre;
  }
</style>
