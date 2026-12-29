<script lang="ts">
  // One paragraph: its words lit as they are spoken, and its underlines.
  type Props = { text: string; underlines: string[]; spoken: { from: number; to: number } | null }
  let { text, underlines, spoken }: Props = $props()

  let words = $derived(text.split(/\s+/).filter(Boolean))
  let marked = $derived.by(() => {
    const out = new Set<number>()
    const joined = words.join(' ')
    for (const u of underlines) {
      const at = joined.indexOf(u)
      if (at < 0) continue
      const first = joined.slice(0, at).split(' ').length - 1
      const n = u.split(' ').length
      for (let i = first; i < first + n; i++) out.add(i)
    }
    return out
  })
</script>

{#if spoken || marked.size}
  {#each words as w, i (i)}<span
      class="w"
      class:u={marked.has(i)}
      class:now={spoken && i >= spoken.from && i < spoken.to && spoken.to - spoken.from < 3}
      class:line={spoken && i >= spoken.from && i < spoken.to && spoken.to - spoken.from >= 3}
      class:later={spoken && i >= spoken.to}>{w}</span><span class:u={marked.has(i) && marked.has(i + 1)}>{' '}</span>{/each}
{:else}
  {text}
{/if}

<style>
  .w {
    border-radius: 6px;
    transition: color 0.2s, background-color 0.12s;
  }
  .now {
    background: var(--spk, var(--acc));
    color: var(--spkfg, #1c0500);
    box-shadow: 0 0 0 2px var(--spk, var(--acc));
  }
  /* A voice without word times lights the whole sentence. */
  .line {
    background: color-mix(in srgb, var(--acc) 26%, transparent);
  }
  .later {
    opacity: 0.45;
  }
  .u {
    text-decoration: underline;
    text-decoration-color: var(--ul);
    text-decoration-thickness: 3px;
    text-underline-offset: 5px;
    text-decoration-skip-ink: none;
  }
</style>
