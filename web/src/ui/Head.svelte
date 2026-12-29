<script lang="ts">
  import { ChevronLeft } from '@lucide/svelte'
  import type { Snippet } from 'svelte'
  import { back } from '../lib/router.svelte'

  let { title, fallback = '/', children }: { title?: string; fallback?: string; children?: Snippet } = $props()
</script>

<div class="head">
  <button class="rnd gl" aria-label="Back" onclick={() => back(fallback)}><ChevronLeft size={22} /></button>
  {@render children?.()}
</div>
{#if title}<h1 class="disp title" style="margin-bottom:12px">{title}</h1>{/if}
