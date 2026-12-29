<script lang="ts">
  let { on, label, change }: { on: boolean; label: string; change: (on: boolean) => void } = $props()
</script>

<button role="switch" aria-checked={on} aria-label={label} class:on onclick={() => change(!on)}><i></i></button>

<style>
  button {
    width: 52px;
    height: 32px;
    border-radius: 16px;
    background: rgba(255, 255, 255, 0.18);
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
    transition: transform 0.25s var(--ease-out);
  }
  .on {
    background: var(--acc);
  }
  .on i {
    transform: translateX(20px);
  }
</style>
