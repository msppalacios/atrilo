<script lang="ts">
  // A book with text opens to read; a recording opens to listen.
  import { get } from '../lib/api'
  import { app, loadBooks } from '../lib/app.svelte'
  import { oops } from '../lib/toast.svelte'
  import Book from './Book.svelte'
  import Recording from './Recording.svelte'

  let { id, tab }: { id: number; tab: string } = $props()

  if (!app.books) loadBooks().catch(oops)
  let format = $derived(app.books?.find((b) => b.id === id)?.format)
</script>

{#if format === 'audio'}
  <Recording {id} />
{:else if app.books}
  <Book {id} {tab} />
{/if}
