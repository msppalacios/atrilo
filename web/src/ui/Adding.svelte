<script lang="ts">
  // The books being added: how far along they are, and each of them on request.
  import { Check, ChevronDown, FileText, RotateCw, X } from '@lucide/svelte'
  import { cubicOut } from 'svelte/easing'
  import { fade, fly, slide } from 'svelte/transition'
  import { again, clear, join, queue, type Item } from '../lib/adding.svelte'
  import { app } from '../lib/app.svelte'
  import { route } from '../lib/router.svelte'
  import Cover from './Cover.svelte'

  let open = $state(false)
  const all = $derived(queue.items)
  const count = (...of: Item['state'][]) => all.filter((i) => of.includes(i.state)).length
  let ended = $derived(count('done', 'had', 'failed'))
  let failed = $derived(count('failed'))
  let busy = $derived(ended < all.length)
  let asks = $derived(all.some((i) => i.match))
  // Each book counts for its share, and for what has been sent of it.
  let far = $derived(all.reduce((n, i) => n + (['done', 'had', 'failed'].includes(i.state) ? 1 : i.state === 'adding' ? 0.9 : i.state === 'sending' ? (parseInt(i.how) || 0) / 112 : 0), 0) / Math.max(1, all.length))
  let latest = $derived(all.findLast((i) => i.book)?.book)
  let doing = $derived(all.find((i) => i.state === 'adding') ?? all.find((i) => i.state === 'sending'))
  const name = (i: Item) => i.book?.title ?? i.file.name.replace(/\.[^.]+$/, '')
  const books = (n: number) => `${n} ${n === 1 ? 'book' : 'books'}`
  let title = $derived(
    busy ? (all.length === 1 ? 'Adding a book' : `Adding ${Math.min(all.length, ended + 1)} of ${all.length}`)
    : failed === all.length ? `${books(failed)} could not be added`
    : failed ? `${all.length - failed} added, ${failed} could not be`
    : `${books(all.length)} added`,
  )
  let line = $derived(busy ? (doing ? name(doing) : '') : all.length === 1 ? (failed ? all[0].how : name(all[0])) : asks ? 'Some are recordings of books you have' : failed ? 'See which' : 'In your library')
  const says = (i: Item) => ({ waiting: 'Waiting', sending: i.how ? `Sending, ${i.how}` : 'Sending', adding: 'Reading the file', done: i.book?.author || 'Added', had: 'Already in your library', failed: i.how })[i.state]

  // A setup of one book says how it goes itself; an open book is left in peace.
  let shown = $derived(all.length > 0 && (app.settings.onboarded ? !/^\/book\//.test(route.path) : all.length > 1))

  // Gone by itself once everything is in and there is nothing to decide.
  $effect(() => {
    if (busy || failed || asks || open || !all.length) return
    const timer = setTimeout(clear, 5000)
    return () => clearTimeout(timer)
  })
  // The list keeps to what is being added.
  let list = $state<HTMLElement>()
  $effect(() => {
    const at = doing ?? all.find((i) => i.state === 'failed')
    const row = open && at && list?.querySelector<HTMLElement>(`[data-key="${at.key}"]`)
    if (row) list!.scrollTo({ top: row.offsetTop - 60, behavior: 'smooth' })
  })
</script>

{#if shown}
  <section class="adding" aria-label="Books being added" transition:fly={{ y: 24, duration: 260, easing: cubicOut }}>
    {#if open}
      <div class="list" bind:this={list} transition:slide={{ duration: 260, easing: cubicOut }}>
        {#each all as i (i.key)}
          <div class="item" class:quiet={i.state === 'waiting'} data-key={i.key}>
            <span class="slot">{#if i.book}<span in:fade={{ duration: 260 }}><Cover book={i.book} width={30} /></span>{:else}<FileText size={19} />{/if}</span>
            <span class="words"><b>{name(i)}</b><small class:bad={i.state === 'failed'}>{says(i)}</small>
              {#if i.match}<button class="ask" onclick={() => join(i)}>Put together with {i.match.title}</button>{/if}</span>
            {#if i.state === 'sending' || i.state === 'adding'}<span class="turning" aria-hidden="true"></span>
            {:else if i.state === 'done' || i.state === 'had'}<span class="end" in:fade={{ duration: 200 }}><Check size={17} /></span>
            {:else if i.state === 'failed' && i.how !== 'Not an EPUB, PDF, MP3 or M4B'}<button class="end" aria-label="Try {name(i)} again" title="Try again" onclick={() => again(i)}><RotateCw size={16} /></button>{/if}
          </div>
        {/each}
      </div>
    {/if}
    <div class="top">
      <button class="sum" aria-expanded={open} onclick={() => (open = !open)}>
        <span class="slot big">{#key latest?.id}<span in:fade={{ duration: 160 }}>{#if latest}<Cover book={latest} width={34} />{:else}<FileText size={22} />{/if}</span>{/key}</span>
        <span class="words"><b role="status">{title}</b><small>{line}</small></span>
        <span class="chevron" class:open><ChevronDown size={19} /></span>
      </button>
      {#if !busy}<button class="end" aria-label="Close" onclick={clear}><X size={19} /></button>{/if}
    </div>
    <i class="bar" class:full={!busy}><i style="transform:scaleX({far})"></i></i>
  </section>
{/if}

<style>
  .adding {
    position: fixed;
    z-index: 12;
    left: 16px;
    right: 16px;
    bottom: calc(var(--rest) + 76px);
    max-width: 460px;
    margin: 0 auto;
    border-radius: 24px;
    overflow: hidden;
    background: rgba(27, 27, 29, 0.97);
    box-shadow:
      inset 0 0 0 1px rgba(255, 255, 255, 0.09),
      0 18px 50px rgba(0, 0, 0, 0.55);
  }
  @media (min-width: 900px) {
    .adding {
      left: auto;
      right: 28px;
      bottom: 28px;
      width: 380px;
    }
  }
  .top {
    display: flex;
    align-items: center;
    padding-right: 8px;
  }
  .sum {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 13px;
    padding: 12px 8px 14px 14px;
    text-align: left;
  }
  .slot {
    flex: none;
    display: grid;
    place-items: center;
    width: 30px;
    height: 44px;
    color: var(--mut);
  }
  .slot > :global(*) {
    grid-area: 1 / 1;
  }
  .big {
    width: 34px;
    height: 50px;
  }
  .words {
    flex: 1;
    min-width: 0;
    display: grid;
    gap: 1px;
  }
  .words b,
  .words small {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  b {
    font-weight: 500;
    font-size: var(--t-label);
    font-variant-numeric: tabular-nums;
  }
  small {
    font-size: var(--t-small);
    color: var(--mut);
    font-variant-numeric: tabular-nums;
  }
  small.bad {
    color: #ffb4a0;
    white-space: normal;
  }
  .ask {
    justify-self: start;
    max-width: 100%;
    margin-top: 6px;
    padding: 6px 12px;
    border-radius: 15px;
    font-size: var(--t-small);
    text-align: left;
    background: rgba(255, 255, 255, 0.1);
  }
  .chevron {
    display: flex;
    color: var(--mut);
    transform: rotate(180deg);
    transition: transform 0.26s var(--ease-out);
  }
  .chevron.open {
    transform: none;
  }
  .end {
    flex: none;
    width: 36px;
    height: 36px;
    display: grid;
    place-items: center;
    color: var(--mut);
  }
  .list {
    position: relative;
    max-height: min(50dvh, 400px);
    overflow: auto;
    border-bottom: 1px solid var(--line);
    padding: 6px 8px 6px 16px;
  }
  .item {
    display: flex;
    align-items: center;
    gap: 14px;
    min-height: 58px;
    padding: 6px 0;
    transition: opacity 0.3s;
    content-visibility: auto;
    contain-intrinsic-size: auto 58px;
  }
  .quiet {
    opacity: 0.5;
  }
  .turning {
    flex: none;
    width: 18px;
    height: 18px;
    margin: 9px;
    border-radius: 9px;
    background: conic-gradient(transparent, var(--fg));
    -webkit-mask: radial-gradient(closest-side, transparent calc(100% - 2.5px), #000 calc(100% - 2px));
    mask: radial-gradient(closest-side, transparent calc(100% - 2.5px), #000 calc(100% - 2px));
    animation: around 1s linear infinite;
  }
  @keyframes around {
    to {
      transform: rotate(1turn);
    }
  }
  .bar {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    height: 3px;
    background: rgba(255, 255, 255, 0.08);
    transition: opacity 0.5s 0.5s;
  }
  .bar i {
    display: block;
    height: 100%;
    background: var(--fg);
    transform-origin: 0 0;
    transition: transform 0.5s var(--ease-out);
  }
  .bar.full {
    opacity: 0;
  }
</style>
