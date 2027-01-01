<script lang="ts">
  // Puts a computer's library on a phone: sign in once, scan the code.
  import { Check, Copy, Smartphone } from '@lucide/svelte'
  import { fade, scale } from 'svelte/transition'
  import { copy } from '../lib/copy'
  import { clock } from '../lib/format'
  import { get, post } from '../lib/api'
  import { at } from '../lib/base'
  import { place } from '../lib/place'
  import { oops, say } from '../lib/toast.svelte'
  import type { Phone } from '../lib/types'

  let { done }: { done?: () => void } = $props()
  let phone = $state<Phone | null>(null)
  const computer = place()

  const STAGES = [
    ['Making it secure', 'Secure'],
    ['Telling the internet your address', 'Known on the internet'],
    ['Checking that a phone gets through', 'A phone gets through'],
  ] as const
  let shown = $derived((phone?.address ?? '').replace(/^https?:\/\//, ''))
  const take = async () => say((await copy(`https://${shown}`)) ? 'Address copied' : 'Could not copy.')
  let now = $state(Date.now() / 1000)
  let waited = $derived(Math.max(0, Math.floor(now - (phone?.since ?? now))))

  // Squares laid out like a code. They fill in from the middle.
  const DOTS = Array.from({ length: 441 }, (_, i) => ({ x: i % 21, y: Math.floor(i / 21) }))
    .filter(({ x, y }) => {
      const eye = (a: number, b: number) => x >= a && x < a + 7 && y >= b && y < b + 7 && !((x === a + 1 || x === a + 5 || y === b + 1 || y === b + 5) && x > a && x < a + 6 && y > b && y < b + 6)
      const near = (a: number, b: number) => x >= a - 1 && x < a + 8 && y >= b - 1 && y < b + 8
      if (near(0, 0) || near(14, 0) || near(0, 14)) return eye(0, 0) || eye(14, 0) || eye(0, 14)
      return ((x * 7 + y * 13 + x * y * 3) % 11) < 5
    })
    .map((d) => {
      const far = Math.hypot(d.x - 10, d.y - 10) / 14.2
      return { ...d, third: Math.min(2, Math.floor(far * 3)), delay: Math.round(far * 24) / 10 }
    })

  const read = () => get<Phone>('/phone').then((p) => (phone = p))
  const turn = (on: boolean) => post<Phone>('/phone', { on }).then((p) => (phone = p)).catch(oops)
  // Turned off from the address it gives, there is no way back from here.
  let sure = $state(false)
  const off = () => {
    if (!sure && location.host === shown) return void (sure = true)
    sure = false
    turn(false)
  }

  $effect(() => {
    read().catch(oops)
    // Coming back from the browser asks at once: a window behind another is slowed down.
    const look = () => document.hidden || read().catch(() => {})
    const timer = setInterval(look, 1500)
    const tick = setInterval(() => (now = Date.now() / 1000), 1000)
    addEventListener('focus', look)
    document.addEventListener('visibilitychange', look)
    return () => {
      clearInterval(timer)
      clearInterval(tick)
      removeEventListener('focus', look)
      document.removeEventListener('visibilitychange', look)
    }
  })
</script>

{#snippet skip()}{#if done}<button class="btn g" onclick={done}>{phone?.step === 'ready' ? 'Done' : 'Skip'}</button>{/if}{/snippet}

<div class="phone" class:big={phone?.step === 'ready'} class:within={!done}>
  <div class="words stack">
    {#if !done && phone}<p class="live" class:on={phone.step === 'ready'}>{phone.step === 'ready' ? 'On: your phone can reach your library' : phone.step === 'off' ? 'Off' : 'Setting up'}</p>{/if}
    <h1 class="disp">Take it with you</h1>
    {#if !phone}
      <p class="sub">One moment.</p>
    {:else if phone.step === 'off'}
      <p class="sub">Read and listen on your phone, at home or away.</p>
      <p class="sub">It uses a free Tailscale account, and your browser opens once to sign in. The address is public, and only your accounts can get in.</p>
      <div class="acts"><button class="btn" class:s={!done} onclick={() => turn(true)}>Set up my phone</button>{@render skip()}</div>
    {:else if phone.step === 'signin'}
      <p class="sub">Step 1 of 3: sign in to Tailscale, or make a free account. Come back here when it says you are connected.</p>
      <div class="acts"><a class="btn" class:s={!done} href={phone.link} target="_blank" rel="noreferrer">Sign in to Tailscale</a>{@render skip()}</div>
      <p class="sub waiting" role="status">Waiting for you to sign in</p>
    {:else if phone.step === 'allow'}
      <p class="sub">Step 2 of 3: allow Tailscale to give this {computer} a web address. Turn on what the page asks for.</p>
      <div class="acts"><a class="btn" class:s={!done} href={phone.link} target="_blank" rel="noreferrer">Open Tailscale</a>{@render skip()}</div>
      <p class="sub waiting" role="status">Waiting for permission</p>
    {:else if phone.step === 'starting'}
      <p class="sub waiting" role="status">Getting your address</p>
    {:else if phone.step === 'opening'}
      <p class="sub">Step 3 of 3: your address is being opened. The first time can take up to 10 minutes. Your code appears here by itself.</p>
      <ol class="stages" role="status">
        {#each STAGES as [doing, did], i (doing)}
          {@const s = (phone.stage ?? 1) - 1}
          <li class:did={i < s} class:doing={i === s}><i>{#if i < s}<span in:scale={{ start: 0.4, duration: 260 }}><Check size={14} strokeWidth={3} /></span>{/if}</i><span>{i < s ? did : doing}</span>{#if i === s}<time>{clock(waited)}</time>{/if}</li>
        {/each}
      </ol>
    {:else if phone.step === 'ready'}
      {#if !done}
        <ol class="how">
          <li><i>1</i>Scan the code with your phone</li>
          <li><i>2</i>Sign in with your name and password</li>
          <li><i>3</i>Add Atrilo to your home screen</li>
        </ol>
      {:else}
        <ol class="sub">
          <li>Scan the code with your phone's camera.</li>
          <li>Sign in with your name and password.</li>
          <li>Add Atrilo to your home screen.</li>
        </ol>
        <p class="sub">It works while this {computer} is awake and Atrilo is open. To keep it reachable after closing, turn on Keep running when closed in Settings, under Phone.</p>
      {/if}
      {#if phone.error}<p class="sub warn">{phone.error}</p>{/if}
    {:else}
      <p class="sub">The address could not be set up: {phone.error}</p>
      <div class="acts"><button class="btn" class:s={!done} onclick={() => turn(true)}>Try again</button>{@render skip()}</div>
    {/if}
    {#if done}
      <!-- Where a step has its own button, this one stands beside it. -->
      {#if !phone || ['starting', 'opening', 'ready'].includes(phone.step)}{@render skip()}{/if}
    {:else if phone && phone.step !== 'off'}
      <button class="btn g s" onclick={off}>{sure ? 'Turn off and disconnect this page' : 'Turn off'}</button>
    {/if}
  </div>
  <div class="side">
    {#if phone?.step === 'ready'}
      <img class="code" src={at('/api/phone/qr')} alt="Code for {phone.address}" />
      {#if done}<p class="sub address">{phone.address}</p>{:else}<button class="link" onclick={take}>{shown}<Copy size={15} /></button>{/if}
    {:else}
      <!-- Where the code will be. While the address opens, its squares come on, a third for each thing done. -->
      <div class="code none" class:coming={phone?.step === 'opening'} class:waiting={phone && !['off', 'error', 'opening'].includes(phone.step)} aria-hidden="true">
        {#if phone?.step === 'opening'}
          <svg viewBox="0 0 21 21" in:fade={{ duration: 400 }}>
            {#each DOTS as d (d.x + d.y * 21)}<rect x={d.x + 0.09} y={d.y + 0.09} width="0.82" height="0.82" rx="0.2" class:on={d.third < (phone.stage ?? 1) - 1} class:next={d.third === (phone.stage ?? 1) - 1} style="--d:{d.delay}s" />{/each}
          </svg>
        {:else}<Smartphone size={54} strokeWidth={1.2} />{/if}
      </div>
    {/if}
  </div>
</div>

<style>
  .words {
    align-content: center;
  }
  .live {
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: var(--t-label);
    color: rgba(255, 255, 255, 0.74);
  }
  .live:before {
    content: '';
    width: 9px;
    height: 9px;
    border-radius: 5px;
    background: rgba(255, 255, 255, 0.4);
  }
  .live.on:before {
    background: #8ee0a4;
    animation: near 2.4s ease-out infinite;
  }
  @keyframes near {
    from {
      box-shadow: 0 0 0 0 rgba(142, 224, 164, 0.55);
    }
    to {
      box-shadow: 0 0 0 12px rgba(142, 224, 164, 0);
    }
  }
  /* Three steps, one line each. */
  .how {
    list-style: none;
    padding: 0;
    margin: 6px 0;
    line-height: 1.3;
  }
  .how li {
    display: flex;
    align-items: center;
    gap: 16px;
    min-height: 48px;
    font-size: var(--t-text);
    border-bottom: 1px solid var(--line);
  }
  .how i {
    flex: none;
    width: 24px;
    height: 24px;
    display: grid;
    place-items: center;
    border-radius: 12px;
    background: var(--s2);
    font-style: normal;
    font-size: var(--t-small);
    font-weight: 600;
  }
  .link {
    display: flex;
    align-items: center;
    gap: 9px;
    max-width: 280px;
    min-height: 44px;
    margin-top: 6px;
    font-size: var(--t-label);
    text-align: left;
    overflow-wrap: anywhere;
    color: var(--mut);
    transition: color 0.2s;
  }
  .link:hover {
    color: var(--fg);
  }
  .side {
    display: grid;
    justify-items: center;
    align-content: center;
  }
  ol {
    padding-left: 20px;
    line-height: 1.8;
  }
  .warn {
    color: #ffb4a0;
  }
  .none {
    display: none;
    place-items: center;
  }
  .stages {
    list-style: none;
    padding: 6px 0 2px;
    line-height: 1.3;
    font-size: var(--t-text);
  }
  .stages li {
    display: flex;
    align-items: center;
    gap: 13px;
    min-height: 42px;
    color: rgba(255, 255, 255, 0.42);
    transition: color 0.4s;
  }
  .stages i {
    flex: none;
    width: 24px;
    height: 24px;
    border-radius: 12px;
    display: grid;
    place-items: center;
    box-shadow: inset 0 0 0 1.5px rgba(255, 255, 255, 0.22);
    transition: background 0.4s;
  }
  .stages i span {
    display: grid;
  }
  .did {
    color: rgba(255, 255, 255, 0.72);
  }
  .did i {
    background: #fff;
    color: #000;
  }
  .stages .doing {
    color: #fff;
  }
  .doing i {
    box-shadow: none;
    background: conic-gradient(from 90deg, transparent, #ffbe9e);
    -webkit-mask: radial-gradient(closest-side, transparent calc(100% - 3px), #000 calc(100% - 2.5px));
    mask: radial-gradient(closest-side, transparent calc(100% - 3px), #000 calc(100% - 2.5px));
    animation: around 1.1s linear infinite;
  }
  @keyframes around {
    to {
      transform: rotate(1turn);
    }
  }
  .stages time {
    margin-left: auto;
    font-variant-numeric: tabular-nums;
    color: rgba(255, 255, 255, 0.66);
  }
  .none svg {
    width: 84%;
    height: 84%;
  }
  rect {
    fill: #f4f1ec;
    opacity: 0.09;
    transition: opacity 0.9s var(--d);
  }
  rect.on {
    opacity: 1;
  }
  rect.next {
    animation: glow 2.6s var(--d) ease-in-out infinite;
  }
  @keyframes glow {
    50% {
      opacity: 0.5;
    }
  }
  .code.none.coming {
    display: grid;
    box-shadow: none;
  }
  .code.none {
    background: none;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.14);
    color: rgba(255, 255, 255, 0.4);
  }
  .acts {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
  }
  .acts > :global(.btn) {
    flex: 1 1 0;
  }
  .within .acts {
    justify-content: center;
  }
  .within .acts > :global(.btn) {
    flex: none;
  }
  /* On a phone's width the code comes first once there is one. In a window it keeps
     the place its frame had. */
  @media (max-width: 899px) {
    .big:not(.within) .side {
      order: -1;
    }
  }
  .phone {
    display: grid;
    gap: 18px;
  }
  @media (min-width: 900px) {
    .phone {
      grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
      gap: clamp(48px, 6vw, 84px);
      align-items: center;
    }
    .phone .code {
      display: grid;
      width: 280px;
      height: 280px;
    }
    .phone h1 {
      font-size: var(--t-long);
      line-height: 1.04;
    }
    .stages {
      max-width: 420px;
    }
    .phone .sub {
      font-size: var(--t-text);
      max-width: 520px;
    }
    .phone .btn {
      justify-self: start;
      min-width: 220px;
    }
    .phone:not(.within) .acts > :global(.btn) {
      flex: 0 0 auto;
    }
  }
  h1 {
    font-size: var(--t-title);
    margin-bottom: 8px;
  }
  .sub {
    color: rgba(255, 255, 255, 0.66);
    font-size: var(--t-label);
  }
  a.btn {
    display: flex;
    align-items: center;
    justify-content: center;
    text-decoration: none;
  }
  .waiting {
    animation: breathe 1.4s ease-in-out infinite;
  }
  @keyframes breathe {
    50% {
      opacity: 0.45;
    }
  }
  .code {
    width: 232px;
    height: 232px;
    justify-self: center;
    border-radius: 24px;
    background: #f4f1ec;
    image-rendering: pixelated;
    margin: 8px 0;
  }
  /* In Settings: one small column in the middle, the code between its title and its steps. */
  .phone.within {
    grid-template-columns: minmax(0, 1fr);
    justify-items: center;
    gap: 10px;
    max-width: 380px;
    margin: 0 auto;
    text-align: center;
  }
  .within .words {
    display: contents;
  }
  .within h1 {
    font-size: var(--t-title);
    margin: 0;
  }
  .within .side {
    order: 0;
  }
  .within .words > :not(h1, .live) {
    order: 1;
  }
  .within .code {
    width: 184px;
    height: 184px;
    border-radius: 20px;
    margin: 12px 0 0;
  }
  .within .code.none:not(.coming) {
    display: none;
  }
  .within .btn {
    justify-self: center;
    min-width: 0;
    margin-top: 10px;
  }
  .within :is(.how, .stages) {
    width: 100%;
    text-align: left;
  }
  .within .link {
    margin: 0;
    text-align: center;
  }
  .address {
    text-align: center;
    overflow-wrap: anywhere;
    user-select: text;
  }
</style>
