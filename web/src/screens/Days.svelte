<script lang="ts">
  // Each line is a day; longer means more time read. A day counts once the
  // person has read for as long as they set out to.
  import { Minus, Plus } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app, set } from '../lib/app.svelte'
  import { duration, PLAIN, WPM } from '../lib/format'
  import { go } from '../lib/router.svelte'
  import { run, dayKey } from '../lib/days'
  import { oops } from '../lib/toast.svelte'
  import Head from '../ui/Head.svelte'

  type Day = { day: string; seconds: number; reached: boolean; palette?: string[] }
  type Data = { days: Day[]; finished: number; goal: number }
  let data = $state<Data | null>(null)
  get<Data>('/reading-days').then((d) => (data = d)).catch(oops)

  let by = $derived(new Map((data?.days ?? []).map((d) => [d.day, d])))
  let goal = $derived(Number(app.settings.goal ?? data?.goal ?? 10))
  let today = $derived(by.get(dayKey(0))?.seconds ?? 0)
  // The last five weeks, today at the top.
  let lines = $derived(Array.from({ length: 35 }, (_, i) => by.get(dayKey(i))))
  let longest = $derived(Math.max(600, goal * 60, ...lines.map((d) => d?.seconds ?? 0)))
  let month = $derived((data?.days ?? []).filter((d) => d.day.startsWith(dayKey(0).slice(0, 7))).reduce((a, d) => a + d.seconds, 0))
  // Today is measured against the goal as it is now; past days keep theirs.
  let counted = $derived(new Set((data?.days ?? []).filter((d) => (d.day === dayKey(0) ? d.seconds >= goal * 60 : d.reached)).map((d) => d.day)))
  let days = $derived(run(counted))
  const spent = (s: number) => (s < 60 ? '0m' : duration((s / 60) * WPM))

  const GOALS = [5, 10, 15, 20, 30, 45, 60, 90, 120]
  function step(by: 1 | -1) {
    const to = by > 0 ? GOALS.find((g) => g > goal) : GOALS.findLast((g) => g < goal)
    if (to) set({ goal: String(to) }).catch(oops)
  }

  async function hide() {
    await set({ streaks: 'no' }).catch(oops)
    go('/', true)
  }
</script>

<main class="page plain">
  <Head fallback="/"><button class="mut" onclick={hide}>Hide this</button></Head>
  {#if data}
    <div class="sheet in">
      <div class="said">
        <h1 class="disp">{days} {days === 1 ? 'day' : 'days'}</h1>
        <p class="mut">A day counts once you have read for your goal. A day off each week never breaks the run.</p>
        <div class="goal">
          <div class="set">
            <span>Daily goal</span>
            <button class="rnd" aria-label="Shorter goal" disabled={goal <= GOALS[0]} onclick={() => step(-1)}><Minus size={18} /></button>
            <output>{goal} min</output>
            <button class="rnd" aria-label="Longer goal" disabled={goal >= GOALS.at(-1)!} onclick={() => step(1)}><Plus size={18} /></button>
          </div>
          <div class="bar" role="img" aria-label="{Math.floor(today / 60)} of {goal} minutes today"><i style="width:{Math.min(100, (100 * today) / (goal * 60))}%"></i></div>
          <p class="mut">{today >= goal * 60 ? 'Done for today' : `${Math.floor(today / 60)} of ${goal} minutes today`}</p>
        </div>
        <div class="totals">
          <p><strong>{spent(month)}</strong><span class="mut">this month</span></p>
          <p><strong>{data.finished} {data.finished === 1 ? 'book' : 'books'}</strong><span class="mut">finished this year</span></p>
        </div>
      </div>
      <div class="art" aria-hidden="true">
        {#each lines as d, i (i)}
          <i class:off={!d} class:less={d && !counted.has(d.day)} style={d ? `width:${8 + (92 * d.seconds) / longest}%;--c:${(d.palette?.length === 5 ? d.palette : PLAIN)[2]}` : ''}></i>
        {/each}
      </div>
    </div>
  {/if}
</main>

<style>
  .art {
    display: grid;
    gap: 7px;
    margin: 30px 0 26px;
  }
  .art i {
    height: 4px;
    border-radius: 2px;
    background: linear-gradient(90deg, color-mix(in srgb, var(--c) 30%, transparent), var(--c) 40%, transparent);
    transition: opacity 0.3s;
  }
  .art i.less {
    opacity: 0.38;
  }
  .art i.off {
    width: 3px;
    height: 3px;
    background: var(--s2);
  }
  h1 {
    font-size: 56px;
    line-height: 1.1;
  }
  .goal {
    margin-top: 26px;
    padding: 18px 20px;
    border-radius: 24px;
    background: var(--s1);
  }
  .set {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .set span {
    flex: 1;
    font-weight: 500;
  }
  .set .rnd {
    width: 40px;
    height: 40px;
    background: rgba(255, 255, 255, 0.07);
  }
  output {
    min-width: 66px;
    text-align: center;
    font-variant-numeric: tabular-nums;
  }
  .bar {
    height: 4px;
    border-radius: 2px;
    margin: 16px 0 10px;
    background: rgba(255, 255, 255, 0.1);
    overflow: hidden;
  }
  .bar i {
    display: block;
    height: 100%;
    border-radius: 2px;
    background: var(--fg);
    transition: width 0.4s var(--ease-out);
  }
  .goal p {
    font-size: 14.5px;
  }
  .totals {
    display: flex;
    gap: 32px;
    margin-top: 26px;
  }
  .totals p {
    display: grid;
  }
  .totals strong {
    font-size: 20px;
    font-weight: 600;
  }
  /* In a window: the run and the goal beside the five weeks. */
  @media (min-width: 900px) {
    main {
      max-width: 1180px;
      padding: calc(var(--top) + 6px) 56px 40px;
      display: flex;
      flex-direction: column;
    }
    .sheet {
      flex: 1;
      display: grid;
      grid-template-columns: 360px minmax(0, 1fr);
      gap: clamp(56px, 8vw, 120px);
      align-items: center;
    }
    h1 {
      font-size: 88px;
    }
    .art {
      margin: 0;
      gap: 10px;
    }
    .art i {
      height: 5px;
      border-radius: 3px;
    }
    .art i.off {
      height: 3px;
    }
  }
</style>
