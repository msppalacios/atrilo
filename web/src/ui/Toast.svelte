<script lang="ts">
  import { toast } from '../lib/toast.svelte'
  import { fly } from 'svelte/transition'
</script>

<div role="status" aria-live="polite">
  {#if toast.show}
    <p class="gl" transition:fly={{ y: 12, duration: 260 }}>{toast.text}</p>
  {/if}
</div>

<style>
  div {
    position: fixed;
    left: 16px;
    right: 16px;
    bottom: calc(var(--bot) + 92px);
    display: flex;
    justify-content: center;
    pointer-events: none;
    z-index: 60;
  }
  p {
    padding: 13px 20px;
    border-radius: 24px;
    font-size: 15px;
    max-width: 420px;
    text-align: center;
  }
</style>
