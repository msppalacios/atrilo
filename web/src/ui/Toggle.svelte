<script lang="ts">
  let { on, label, change }: { on: boolean; label: string; change: (on: boolean) => void } = $props()
</script>

<button role="switch" aria-checked={on} aria-label={label} class:on onclick={() => change(!on)}><i></i></button>

<style>
  button {
    width: 52px;
    height: 32px;
    border-radius: 16px;
    background: color-mix(in srgb, var(--fg) 18%, transparent);
    position: relative;
    flex: none;
    transition: background 0.25s;
  }
  i {
    position: absolute;
    top: 3px;
    left: 3px;
    width: 26px;
    height: 26px;
    border-radius: 13px;
    background: #fff;
    transition: transform 0.42s cubic-bezier(0.3, 1.35, 0.5, 1), width 0.2s var(--ease-out);
  }
  .on {
    background: var(--acc);
  }
  .on i {
    transform: translateX(20px);
  }
  /* It gives under the finger. */
  button:active i {
    width: 32px;
  }
  .on:active i {
    transform: translateX(14px);
  }
</style>
