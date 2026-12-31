<script lang="ts">
  // What stands at the place held on the bar: the dot itself, swollen upward into
  // a drop that holds the words and goes where the dot goes.
  import type { Snippet } from 'svelte'
  import { cubicOut } from 'svelte/easing'
  import { Spring, Tween } from 'svelte/motion'
  import { calm, clamp, mix, spring } from '../lib/motion'

  // on while the dot is held, part how far along the bar it is, bar how long that is.
  let { on, part, bar, children }: { on: boolean; part: number; bar: number; children: Snippet } = $props()

  const DOT = 9 // the dot's radius while it is held, and 6 when it is not
  const HIGH = 28 // from the dot up to the drop
  const END = 22 // as near as its neck comes to either end
  const grown = new Tween(0)
  let k = $derived(grown.current)
  $effect(() => void grown.set(on ? 1 : 0, calm() ? { duration: 0 } : on ? { duration: 420, easing: spring } : { duration: 200, easing: cubicOut }))
  let wide = $state(0)
  let tall = $state(0)
  let x = $derived(6 + part * (bar - 12))
  // As far left as the dot is right: at either end it stays on the screen.
  let goal = $derived(Math.max(x + END + DOT - wide, Math.min(part * (bar - wide), x - END - DOT)))

  // It hangs behind the dot a little, as something soft would.
  const left = new Spring(0, { stiffness: 0.22, damping: 0.72 })
  const top = new Spring(0, { stiffness: 0.3, damping: 0.8 })
  let settled = false
  $effect(() => {
    if (!wide || !tall) return void (settled = false)
    const instant = !settled || calm()
    left.set(goal, { instant })
    top.set(tall, { instant })
    settled = true
  })
  let l = $derived(Math.max(x + END + DOT - wide, Math.min(left.current, x - END - DOT)) - x)

  // Drawn around the middle of the dot.
  let shape = $derived.by(() => {
    const c = clamp(k)
    const L = mix(-DOT, l, c)
    const R = L + mix(2 * DOT, wide, c)
    const low = mix(DOT, -HIGH, c)
    const up = low - Math.max(2 * DOT, mix(2 * DOT, top.current, k))
    const round = mix(DOT, 20, c)
    const head = `M${L + round} ${up}H${R - round}A${round} ${round} 0 0 1 ${R} ${up + round}`
    const tail = `V${up + round}A${round} ${round} 0 0 1 ${L + round} ${up}Z`
    if (low > -DOT) return `${head}V${low - round}A${round} ${round} 0 0 1 ${R - round} ${low}H${L + round}A${round} ${round} 0 0 1 ${L} ${low - round}${tail}`
    const flare = DOT + 16 * c
    const jr = Math.min(R - round * 0.6, flare)
    const jl = Math.max(L + round * 0.6, -flare)
    const rr = Math.min(round, R - jr)
    const rl = Math.min(round, jl - L)
    const waist = mix(DOT, 5, c)
    const side = (j: number, s: number) => [`${s * waist + (j - s * waist) * 0.25} ${low}`, `${s * waist} ${low * 0.82}`, `${s * waist} ${low * 0.62}`, `${s * waist} ${low * 0.48}`, `${s * DOT * 0.5} ${-DOT * 1.12}`, `${s * DOT * 0.83} ${-DOT * 0.56}`]
    const a = side(jr, 1)
    const b = side(jl, -1)
    return `${head}V${low - rr}A${rr} ${rr} 0 0 1 ${R - rr} ${low}H${jr}C${a[0]} ${a[1]} ${a[2]}C${a[3]} ${a[4]} ${a[5]}A${DOT} ${DOT} 0 1 1 ${b[5]}C${b[4]} ${b[3]} ${b[2]}C${b[1]} ${b[0]} ${jl} ${low}H${L + rl}A${rl} ${rl} 0 0 1 ${L} ${low - rl}${tail}`
  })
</script>

{#if on || k > 0}
<div class="peek" style="left:{x}px">
  <svg width="1" height="1" aria-hidden="true"><path d={shape} /></svg>
  <div class="held" bind:offsetWidth={wide} bind:offsetHeight={tall} style="left:{l}px;bottom:{HIGH}px;opacity:{clamp((k - 0.75) / 0.25)}">{@render children()}</div>
</div>
{/if}

<style>
  .peek {
    position: absolute;
    top: 50%;
    z-index: 1;
    pointer-events: none;
  }
  svg {
    position: absolute;
    overflow: visible;
    filter: drop-shadow(0 10px 24px rgba(0, 0, 0, 0.45));
  }
  path {
    fill: var(--fg);
  }
  .held {
    position: absolute;
    width: max-content;
    max-width: 290px;
    padding: 12px 16px;
    white-space: normal;
    color: var(--page, #141416);
  }
</style>
