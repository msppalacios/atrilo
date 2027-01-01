<script lang="ts">
  // Whether the computer that holds the library can run a model, said before it is downloaded.
  import { computer, place } from '../lib/place'
  import type { Storage } from '../lib/types'

  let { on, what }: { on: Storage; what: 'voice' | 'chat' } = $props()
  const here = computer() ? `This ${place()}` : 'Your server'
  const gb = (n: number) => `${n < 10 * 2 ** 30 ? Math.round((n / 2 ** 30) * 10) / 10 : Math.round(n / 2 ** 30)} GB`
  let full = $derived(what === 'voice' && !!on.host?.free && on.host.free < on.needed * 2 ** 20 + 2 ** 28)
  let verdict = $derived(
    what === 'voice'
      ? { well: `${here} can run this voice well.`, slowly: `${here} can run this voice, with some waits.`, not: full ? `${here} does not have room for this voice.` : `${here} has too little memory for this voice.` }[on.voice]
      : { well: `${here} can run a chat model.`, slowly: `${here} can run a small chat model, slowly.`, not: `${here} has too little memory for a chat model.` }[on.chat],
  )
</script>

<p class="fit" class:no={on[what] === 'not'} class:so={on[what] === 'slowly'}>
  <i></i><span>{verdict}{#if on.host}<small>{on.host.cpus} {on.host.cpus === 1 ? 'processor' : 'processors'}{on.host.memory ? `, ${gb(on.host.memory)} memory` : ''}{on.host.free ? `, ${gb(on.host.free)} free` : ''}</small>{/if}</span>
</p>

<style>
  .fit {
    display: flex;
    gap: 11px;
    font-size: var(--t-label);
    margin: 10px 0;
    text-align: left;
  }
  i {
    flex: none;
    width: 8px;
    height: 8px;
    margin-top: 6px;
    border-radius: 4px;
    background: #7fd6a4;
  }
  .so i {
    background: #ffcf6b;
  }
  .no i {
    background: #ff8a63;
  }
  small {
    display: block;
    font-size: var(--t-small);
    opacity: 0.66;
    margin-top: 2px;
  }
</style>
