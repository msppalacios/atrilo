<script lang="ts">
  import { del, get, post } from '../lib/api'
  import { app, loadBooks } from '../lib/app.svelte'
  import { keep, last } from '../lib/seen'
  import { oops, say } from '../lib/toast.svelte'
  import type { Kept, Sent } from '../lib/types'
  import KeptList from '../ui/KeptList.svelte'
  import Me from '../ui/Me.svelte'
  import TabBar from '../ui/TabBar.svelte'

  let kept = $state(last<Kept[]>('/kept'))
  let query = $state('')
  const reload = () => get<Kept[]>('/kept').then((k) => (kept = keep('/kept', k))).catch(oops)
  reload()
  if (!app.books) loadBooks().catch(oops)

  // Lines other people here sent over.
  let sent = $state<Sent[]>([])
  const loadSent = () => get<Sent[]>('/sent').then((s) => (sent = s)).catch(oops)
  loadSent()
  const want = (s: Sent) => post(`/sent/${s.id}/want`).then(() => say('On Want to read, unless you have it already.'), oops)
  const drop = (s: Sent) => del(`/sent/${s.id}`).then(loadSent, oops)
  let shown = $derived((kept ?? []).filter((k) => (k.text + ' ' + k.note + ' ' + (k.question ?? '') + ' ' + k.title).toLowerCase().includes(query.toLowerCase())))
</script>

<main class="page tabs">
  <div class="head"><h1 class="disp title">Kept</h1><Me /></div>
  {#if sent.length && !query}
    <section>
      <h2 class="mut">Sent to you</h2>
      {#each sent as s (s.id)}
        <article class="in">
          <p class="lit">{s.text}</p>
          <p class="mut from">{s.from}: {s.title}{s.author ? `, ${s.author}` : ''}{s.kind === 'echo' ? ', answered by AI' : s.short ? ', shortened by AI' : ''}</p>
          <div>
            <button class="btn g s" onclick={() => want(s)}>Want to read</button>
            <button class="mut" onclick={() => drop(s)}>Remove</button>
          </div>
        </article>
      {/each}
    </section>
  {/if}
  {#if kept}<KeptList kept={shown} books={app.books ?? []} changed={reload} />{/if}
</main>
<TabBar on="/kept" bind:query />

<style>
  section {
    margin-bottom: 24px;
    max-width: 640px;
  }
  h2 {
    font-size: 13.5px;
    font-weight: 500;
  }
  article {
    padding: 16px 0;
    border-bottom: 1px solid var(--line);
  }
  article .lit {
    font-size: 19px;
    line-height: 30px;
  }
  .from {
    font-size: 14px;
    margin-top: 10px;
  }
  article div {
    display: flex;
    gap: 18px;
    margin-top: 12px;
  }
</style>
