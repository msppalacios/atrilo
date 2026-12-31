<script lang="ts">
  import { toast } from '../lib/toast.svelte'
  import { fly } from 'svelte/transition'
</script>

<div role="status" aria-live="polite">
  {#if toast.show}
    <p class="gl" class:acts={toast.action} transition:fly={{ y: 12, duration: 260 }}>
      {toast.text}
      {#if toast.action}
        <button onclick={() => ((toast.show = false), toast.action!.run())}>{toast.action.label}</button>
      {/if}
    </p>
  {/if}
</div>

<style>
  p.acts {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 6px 6px 6px 20px;
    pointer-events: auto;
  }
  button {
    height: 40px;
    padding: 0 16px;
    border-radius: 20px;
    background: rgba(255, 255, 255, 0.12);
    font-weight: 500;
    white-space: nowrap;
  }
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
  /* Above the player, never over it. */
  :global(body:has(.dock)) div {
    bottom: calc(var(--bot) + 196px);
  }
  p {
    padding: 13px 20px;
    border-radius: 24px;
    font-size: var(--t-label);
    max-width: 420px;
    text-align: center;
  }
</style>
