<script lang="ts">
  // How far a long transfer is. Without a known size the line just moves.
  import type { Amount } from '../lib/download'

  let { amount, label }: { amount: Amount; label: string } = $props()
  const mb = (n: number) => Math.round(n / 1e6)
</script>

<div class="progress" role="progressbar" aria-label={label} aria-valuemin="0" aria-valuemax={amount.total || undefined} aria-valuenow={amount.total ? amount.done : undefined}>
  <p>{label}<span>{amount.total ? `${mb(amount.done)} of ${mb(amount.total)} MB` : ''}</span></p>
  <div class="track"><i class:moving={!amount.total} style={amount.total ? `width:${(100 * amount.done) / amount.total}%` : ''}></i></div>
</div>

<style>
  .progress {
    display: grid;
    gap: 10px;
    padding: 6px 0;
  }
  p {
    display: flex;
    justify-content: space-between;
    margin: 0;
    font-size: var(--t-label);
  }
  span {
    color: rgba(255, 255, 255, 0.66);
    font-variant-numeric: tabular-nums;
  }
  .track {
    height: 3px;
    border-radius: 2px;
    background: rgba(255, 255, 255, 0.22);
    overflow: hidden;
  }
  i {
    display: block;
    height: 100%;
    background: #fff;
    transition: width 0.4s linear;
  }
  .moving {
    width: 30%;
    animation: along 1.4s ease-in-out infinite;
  }
  @keyframes along {
    from {
      transform: translateX(-100%);
    }
    to {
      transform: translateX(340%);
    }
  }
</style>
