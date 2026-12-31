<script lang="ts">
  // The waves of the soundscape button. They roll while anything is heard, and rest
  // where they are when it stops.
  let { moving, size = 22 }: { moving: boolean; size?: number } = $props()
</script>

<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" class:moving aria-hidden="true">
  {#each [7, 13, 19] as y, i (y)}<path d="M-15.5 {y}{'c2.5 0 2.5-2 5-2s2.5 2 5 2'.repeat(4)}" style="animation-duration:{2.6 + i * 0.7}s" />{/each}
</svg>

<style>
  svg {
    display: block;
    mask-image: linear-gradient(90deg, transparent 6%, #000 20%, #000 80%, transparent 94%);
  }
  path {
    animation: roll linear infinite paused;
  }
  .moving path {
    animation-play-state: running;
  }
  @keyframes roll {
    to {
      transform: translateX(10px);
    }
  }
  /* Where the system asks for less movement, they glow slowly instead. */
  @keyframes glow {
    50% {
      opacity: 0.35;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    path {
      animation-name: glow;
      animation-timing-function: ease-in-out;
      animation-iteration-count: infinite !important;
    }
  }
</style>
