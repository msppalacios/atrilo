<script lang="ts">
  import { markOf } from '../lib/marks'

  // One paragraph: its words lit as they are spoken, and its underlines.
  type Props = { text: string; underlines: { id: number; text: string; color?: string }[]; spoken: { from: number; to: number } | null; /** The underline whose menu is open. */ picked?: number }
  let { text, underlines, spoken, picked = 0 }: Props = $props()

  const ink = (id?: number) => (id ? markOf(underlines.find((u) => u.id === id)?.color) : undefined)
  let words = $derived(text.split(/\s+/).filter(Boolean))
  // A voice without word times, or words gone to: the whole sentence, in one stroke.
  let lit = $derived(!!spoken && spoken.to - spoken.from >= 3)
  let marked = $derived.by(() => {
    const out = new Map<number, number>() // word -> its underline
    const joined = words.join(' ')
    for (const u of underlines) {
      const at = joined.indexOf(u.text)
      if (at < 0) continue
      const first = joined.slice(0, at).split(' ').length - 1
      const n = u.text.split(' ').length
      for (let i = first; i < first + n; i++) out.set(i, u.id)
    }
    return out
  })
</script>

{#if spoken || marked.size}
  {#each words as w, i (i)}<span
      class="w"
      class:u={marked.has(i)}
      class:picked={picked && marked.get(i) === picked}
      data-u={marked.get(i)}
      style:--ul={ink(marked.get(i))}
      class:now={spoken && i >= spoken.from && i < spoken.to}
      class:line={lit}
      class:soon={spoken && i === spoken.to}
      class:later={spoken && i > spoken.to}
      style:--i={lit && spoken && i >= spoken.from && i < spoken.to ? i - spoken.from : undefined}>{w}</span><span class:u={marked.has(i) && marked.get(i) === marked.get(i + 1)} class:picked={picked && marked.get(i) === picked && marked.get(i + 1) === picked} data-u={marked.get(i) === marked.get(i + 1) ? marked.get(i) : undefined} style:--ul={ink(marked.get(i))}>{' '}</span>{/each}
{:else}
  {text}
{/if}

<style>
  .u {
    text-decoration: underline;
    text-decoration-color: var(--ul);
    text-decoration-thickness: 3px;
    text-underline-offset: 5px;
    text-decoration-skip-ink: none;
    transition: background-color 0.16s, text-decoration-color 0.2s;
  }
  .picked {
    background: color-mix(in srgb, var(--ul) 34%, transparent);
    border-radius: 0;
  }
</style>
