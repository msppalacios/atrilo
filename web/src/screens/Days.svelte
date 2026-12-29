<script lang="ts">
  // Each line is a day; longer means more time read.
  import { get } from '../lib/api'
  import { set } from '../lib/app.svelte'
  import { duration, PLAIN, WPM } from '../lib/format'
  import { go } from '../lib/router.svelte'
  import { run, dayKey } from '../lib/days'
  import { oops } from '../lib/toast.svelte'
  import Head from '../ui/Head.svelte'

  type Day = { day: string; seconds: number; palette?: string[] }
  let data = $state<{ days: Day[]; finished: number } | null>(null)
  get<{ days: Day[]; finished: number }>('/reading-days').then((d) => (data = d)).catch(oops)

  let by = $derived(new Map((data?.days ?? []).map((d) => [d.day, d])))
  // The last five weeks, today at the top.
  let lines = $derived(Array.from({ length: 35 }, (_, i) => by.get(dayKey(i))))
  let longest = $derived(Math.max(600, ...lines.map((d) => d?.seconds ?? 0)))
  let month = $derived((data?.days ?? []).filter((d) => d.day.startsWith(dayKey(0).slice(0, 7))).reduce((a, d) => a + d.seconds, 0))
  let days = $derived(run(new Set(by.keys())))
  const spent = (s: number) => (s < 60 ? '0m' : duration((s / 60) * WPM))

  async function hide() {
    await set({ streaks: 'no' }).catch(oops)
    go('/', true)
  }
</script>

<main class="page plain">
  <Head fallback="/"><button class="mut" onclick={hide}>Hide this</button></Head>
  {#if data}
    <div class="art in" aria-hidden="true">
      {#each lines as d, i (i)}
        <i class:off={!d} style={d ? `width:${30 + (70 * d.seconds) / longest}%;--c:${(d.palette?.length === 5 ? d.palette : PLAIN)[2]}` : ''}></i>
      {/each}
    </div>
    <h1 class="disp">{days} {days === 1 ? 'day' : 'days'}</h1>
    <p class="mut">Each line is a day. Longer means you read longer. A day off each week never breaks the run.</p>
    <div class="totals">
      <p><strong>{spent(month)}</strong><span class="mut">this month</span></p>
      <p><strong>{data.finished} {data.finished === 1 ? 'book' : 'books'}</strong><span class="mut">finished this year</span></p>
    </div>
  {/if}
</main>

<style>
  .art {
    display: grid;
    gap: 7px;
    margin: 10px 0 26px;
  }
  i {
    height: 4px;
    border-radius: 2px;
    background: linear-gradient(90deg, color-mix(in srgb, var(--c) 30%, transparent), var(--c) 40%, transparent);
  }
  i.off {
    width: 3px;
    height: 3px;
    background: var(--s2);
  }
  h1 {
    font-size: 56px;
    line-height: 1.1;
  }
  .totals {
    display: flex;
    gap: 32px;
    margin-top: 22px;
  }
  .totals p {
    display: grid;
  }
  .totals strong {
    font-size: 20px;
    font-weight: 600;
  }
</style>
