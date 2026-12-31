<script lang="ts">
  import type { Snippet } from 'svelte'

  let { title, about, children }: { title: string; about?: string; children: Snippet } = $props()
</script>

<div class="setting">
  <div><strong>{title}</strong>{#if about}<p class="mut">{about}</p>{/if}</div>
  <div class="control">{@render children()}</div>
</div>

<style>
  .setting {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 32px;
    min-height: 72px;
    padding: 14px 0;
  }
  strong {
    font-size: var(--t-label);
    font-weight: 500;
  }
  p {
    font-size: var(--t-small);
    line-height: 1.45;
    margin-top: 4px;
    max-width: 420px;
  }
  .control {
    flex: none;
    display: flex;
    align-items: center;
    gap: 10px;
  }
  /* On a phone, wide controls go under their words. */
  @media (max-width: 560px) {
    .setting {
      flex-wrap: wrap;
      gap: 12px 24px;
    }
    .setting > div:first-child {
      flex: 1 1 200px;
    }
    .control {
      max-width: 100%;
    }
  }
</style>
