<script lang="ts">
  // What went to services this month: the days, and what they add up to. A day
  // pointed at says its own.
  import { app } from '../lib/app.svelte'
  import { run } from '../lib/count'
  import { calm, OUT } from '../lib/motion'
  import type { Usage } from '../lib/types'

  let { usage }: { usage: Usage } = $props()
  const now = new Date()
  const month = now.toLocaleDateString('en-US', { month: 'long' })
  const last = new Date(now.getFullYear(), now.getMonth() + 1, 0).getDate()
  const today = now.getDate()

  let days = $derived(
    Array.from({ length: last }, (_, i) => {
      const of = (kind: string) => (usage.days ?? []).filter((d) => d.day === i + 1 && d.kind === kind).reduce((a, d) => a + d.amount, 0)
      return { n: i + 1, chat: of('chat'), voice: of('voice') }
    }),
  )
  let most = $derived(Math.max(1, ...days.map((d) => d.chat + d.voice)))
  const sum = (kind?: string) => usage.sent.filter((s) => !kind || s.kind === kind).reduce((a, s) => a + s.amount, 0)
  let picked = $state(0)
  let day = $derived(picked ? days[picked - 1] : null)
  let amount = $derived(day ? day.chat + day.voice : sum())

  let shown = $state(0)
  let from = 0
  $effect(() => run(amount, from, (n) => (from = shown = n), picked ? 260 : 900))

  // About 1,800 characters fill a page.
  const pages = (n: number) => {
    const p = Math.round(n / 1800)
    return p < 1 ? 'under a page' : `${p.toLocaleString('en-US')} ${p === 1 ? 'page' : 'pages'}`
  }
  const grow = (node: HTMLElement, i: number) => {
    if (!calm()) node.animate({ transform: ['scaleY(0)', 'none'] }, { duration: 620, delay: 120 + i * 14, easing: OUT, fill: 'backwards' })
  }
  let people = $derived.by(() => {
    const out = new Map<string, { chat: number; voice: number }>()
    for (const s of usage.sent) {
      const p = out.get(s.name) ?? { chat: 0, voice: 0 }
      p[s.kind as 'chat' | 'voice'] += s.amount
      out.set(s.name, p)
    }
    return [...out].map(([name, p]) => ({ name, ...p, all: p.chat + p.voice })).sort((a, b) => b.all - a.all)
  })
</script>

<div class="box">
  <div class="top">
    <div>
      <p class="mut">{day ? `${month} ${day.n}` : `Sent in ${month}`}</p>
      <p class="much"><strong>{pages(shown)}</strong> <span class="mut">{Math.round(shown).toLocaleString('en-US')} characters</span></p>
    </div>
    <div class="legend mut"><span><i class="chat"></i>Chat</span><span><i class="voice"></i>Voice</span></div>
  </div>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="days" onpointerleave={() => (picked = 0)}>
    {#each days as d, i (d.n)}
      <button class:on={picked === d.n} class:later={d.n > today} disabled={d.n > today} aria-label="{month} {d.n}: {(d.chat + d.voice).toLocaleString('en-US')} characters" onpointerenter={() => (picked = d.n > today ? 0 : d.n)} onfocus={() => (picked = d.n)} onblur={() => (picked = 0)}>
        <span class="bar" use:grow={i} style="height:{Math.max(d.chat + d.voice ? 6 : 3, ((d.chat + d.voice) / most) * 100)}%">{#if d.voice}<i class="voice" style="flex:{d.voice}"></i>{/if}{#if d.chat}<i class="chat" style="flex:{d.chat}"></i>{/if}</span>
      </button>
    {/each}
  </div>
  {#if app.user?.owner && people.length > 1}
    <div class="people">
      {#each people as p (p.name)}
        <div class="person"><span>{p.name}</span><span class="track"><i class="chat" style="width:{(p.chat / people[0].all) * 100}%"></i><i class="voice" style="width:{(p.voice / people[0].all) * 100}%"></i></span><span class="mut">{pages(p.all)}</span></div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .box {
    padding: 20px;
    border-radius: 20px;
    background: var(--s1);
  }
  .top {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 16px;
    font-size: var(--t-small);
  }
  .much {
    margin-top: 2px;
    font-variant-numeric: tabular-nums;
  }
  .much strong {
    margin-right: 6px;
    font-size: var(--t-head);
    font-weight: 600;
  }
  .much .mut {
    display: inline-block;
  }
  .days {
    display: flex;
    align-items: stretch;
    height: 88px;
    margin: 18px -2px 0;
  }
  .days button {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: flex-end;
    padding: 0 2px;
    cursor: default;
  }
  .bar {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 1px;
    border-radius: 3px;
    overflow: hidden;
    background: var(--s2);
    transform-origin: 0 100%;
    transition: opacity 0.2s;
  }
  .days:hover button:not(.on) .bar {
    opacity: 0.45;
  }
  .days button:disabled {
    opacity: 1;
  }
  i.chat {
    background: var(--fg);
  }
  i.voice {
    background: var(--acc);
  }
  .legend {
    display: flex;
    flex: none;
    gap: 14px;
  }
  .legend span {
    display: flex;
    align-items: center;
    gap: 7px;
  }
  .legend i {
    width: 8px;
    height: 8px;
    border-radius: 3px;
  }
  .people {
    margin-top: 18px;
    padding-top: 8px;
    border-top: 1px solid var(--line);
    font-size: var(--t-label);
  }
  .person {
    display: grid;
    grid-template-columns: minmax(70px, 120px) 1fr 84px;
    align-items: center;
    gap: 16px;
    min-height: 36px;
  }
  .person > span:first-child {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .person > .mut {
    font-size: var(--t-small);
    text-align: right;
  }
  .track {
    display: flex;
    gap: 1px;
    height: 6px;
  }
  .track i {
    border-radius: 3px;
    transition: width 0.6s var(--ease-out);
  }
</style>
