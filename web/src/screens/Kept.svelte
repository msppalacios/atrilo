<script lang="ts">
  import { get } from '../lib/api'
  import { app, loadBooks } from '../lib/app.svelte'
  import { keep, last } from '../lib/seen'
  import { oops } from '../lib/toast.svelte'
  import type { Kept } from '../lib/types'
  import KeptList from '../ui/KeptList.svelte'
  import Me from '../ui/Me.svelte'
  import TabBar from '../ui/TabBar.svelte'

  let kept = $state(last<Kept[]>('/kept'))
  let query = $state('')
  const reload = () => get<Kept[]>('/kept').then((k) => (kept = keep('/kept', k))).catch(oops)
  reload()
  if (!app.books) loadBooks().catch(oops)
  let shown = $derived((kept ?? []).filter((k) => (k.text + ' ' + k.note + ' ' + k.title).toLowerCase().includes(query.toLowerCase())))
</script>

<main class="page tabs">
  <div class="head"><h1 class="disp title">Kept</h1><Me /></div>
  {#if kept}<KeptList kept={shown} books={app.books ?? []} changed={reload} />{/if}
</main>
<TabBar on="/kept" bind:query />
