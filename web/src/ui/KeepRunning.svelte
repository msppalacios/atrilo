<script lang="ts">
  // The desktop app stops when it is closed, unless this is on.
  import { get, post } from '../lib/api'
  import { place } from '../lib/place'
  import { hosting, shell } from '../lib/shell'
  import { oops } from '../lib/toast.svelte'
  import Toggle from './Toggle.svelte'

  let on = $state(false)
  get<{ on: boolean }>('/background').then((b) => (on = b.on)).catch(() => {})
  const keep = (to: boolean) => post<{ on: boolean }>('/background', { on: to }).then((b) => (on = b.on)).catch(oops)
</script>

<div class="row">
  <span class="grow">Keep running when closed<br /><small class="mut">{on ? `Phones reach this ${place()} while it is awake.` : 'Off: Atrilo stops when closed, and phones cannot reach your library.'}</small></span>
  <Toggle {on} label="Keep running when closed" change={keep} />
</div>
<!-- The Mac has this in its menus. On Linux a closed window leaves nothing to quit from. -->
{#if on && hosting && shell?.ways && !shell.mac}<a class="row" href="atrilo://quit">Quit Atrilo</a>{/if}
