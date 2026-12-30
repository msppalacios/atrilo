<script lang="ts">
  // The desktop app stops when it is closed, unless this is on.
  import { get, post } from '../lib/api'
  import { oops } from '../lib/toast.svelte'
  import Toggle from './Toggle.svelte'

  let on = $state(false)
  get<{ on: boolean }>('/background').then((b) => (on = b.on)).catch(() => {})
  const keep = (to: boolean) => post<{ on: boolean }>('/background', { on: to }).then((b) => (on = b.on)).catch(oops)
</script>

<div class="row">
  <span class="grow">Keep running when closed<br /><small class="mut">{on ? 'Phones reach this computer while it is awake.' : 'Off: closing Atrilo stops it, and phones cannot reach it.'}</small></span>
  <Toggle {on} label="Keep running when closed" change={keep} />
</div>
