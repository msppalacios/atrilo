<script lang="ts">
  // Puts a computer's library on a phone: sign in once, scan the code.
  import { Smartphone } from '@lucide/svelte'
  import { get, post } from '../lib/api'
  import { at } from '../lib/base'
  import { shell } from '../lib/shell'
  import { oops } from '../lib/toast.svelte'
  import type { Phone } from '../lib/types'

  let { done }: { done?: () => void } = $props()
  let phone = $state<Phone | null>(null)
  const computer = shell?.mac ? 'Mac' : 'computer'

  const read = () => get<Phone>('/phone').then((p) => (phone = p))
  const turn = (on: boolean) => post<Phone>('/phone', { on }).then((p) => (phone = p)).catch(oops)

  $effect(() => {
    read().catch(oops)
    // Coming back from the browser asks at once: a window behind another is slowed down.
    const look = () => document.hidden || read().catch(() => {})
    const timer = setInterval(look, 1500)
    addEventListener('focus', look)
    document.addEventListener('visibilitychange', look)
    return () => {
      clearInterval(timer)
      removeEventListener('focus', look)
      document.removeEventListener('visibilitychange', look)
    }
  })
</script>

<div class="phone" class:big={phone?.step === 'ready'} class:within={!done}>
  <div class="words stack">
    <h1 class="disp">Take it with you</h1>
    {#if !phone}
      <p class="sub">One moment.</p>
    {:else if phone.step === 'off'}
      <p class="sub">Read and listen on your phone, at home or away.</p>
      <p class="sub">It uses a free Tailscale account, and your browser opens once to sign in. The address is public, and only your accounts can get in.</p>
      <button class="btn" onclick={() => turn(true)}>Set up my phone</button>
    {:else if phone.step === 'signin'}
      <p class="sub">Step 1 of 3: sign in to Tailscale, or make a free account. Come back here when it says you are connected.</p>
      <a class="btn" href={phone.link} target="_blank" rel="noreferrer">Sign in to Tailscale</a>
      <p class="sub waiting" role="status">Waiting for you to sign in</p>
    {:else if phone.step === 'allow'}
      <p class="sub">Step 2 of 3: allow Tailscale to give this {computer} a web address. Turn on what the page asks for.</p>
      <a class="btn" href={phone.link} target="_blank" rel="noreferrer">Open Tailscale</a>
      <p class="sub waiting" role="status">Waiting for permission</p>
    {:else if phone.step === 'starting'}
      <p class="sub waiting" role="status">Getting your address</p>
    {:else if phone.step === 'opening'}
      <p class="sub">Step 3 of 3: the address is being opened to the internet. The first time takes a few minutes. The code appears here once a phone can use it.</p>
      <p class="sub waiting" role="status">Trying the address</p>
    {:else if phone.step === 'ready'}
      <ol class="sub">
        <li>Scan the code with your phone's camera.</li>
        <li>Sign in with your name and password.</li>
        <li>Add Atrilo to your home screen.</li>
      </ol>
      <p class="sub">It works while this {computer} is awake and Atrilo is open. To keep it reachable after closing, turn on Keep running when closed in Settings, under Phone.</p>
      {#if phone.error}<p class="sub warn">{phone.error}</p>{/if}
    {:else}
      <p class="sub">The address could not be set up: {phone.error}</p>
      <button class="btn" onclick={() => turn(true)}>Try again</button>
    {/if}
    {#if done}
      <button class="btn g" onclick={done}>{phone?.step === 'ready' ? 'Done' : 'Skip'}</button>
    {:else if phone && phone.step !== 'off'}
      <button class="btn g" onclick={() => turn(false)}>Turn off</button>
    {/if}
  </div>
  <div class="side">
    {#if phone?.step === 'ready'}
      <img class="code" src={at('/api/phone/qr')} alt="Code for {phone.address}" />
      <p class="sub address">{phone.address}</p>
    {:else}
      <!-- Where the code will be. -->
      <div class="code none" class:waiting={phone && phone.step !== 'off' && phone.step !== 'error'} aria-hidden="true"><Smartphone size={54} strokeWidth={1.2} /></div>
    {/if}
  </div>
</div>

<style>
  .words {
    align-content: center;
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
  .code.none {
    background: none;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.14);
    color: rgba(255, 255, 255, 0.4);
  }
  /* On a phone's width the code comes first once there is one. */
  .big .side {
    order: -1;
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
    .big .side {
      order: 0;
    }
    .phone .code {
      display: grid;
      width: 320px;
      height: 320px;
      border-radius: 32px;
    }
    .phone h1 {
      font-size: clamp(40px, 3.8vw, 52px);
      line-height: 1.04;
    }
    /* In Settings there is less room beside the menu. */
    .within {
      grid-template-columns: minmax(0, 1fr) auto;
      gap: 56px;
    }
    .within h1 {
      font-size: 40px;
    }
    .within .code {
      width: 270px;
      height: 270px;
    }
    .phone .sub {
      font-size: 17px;
      max-width: 520px;
    }
    .phone .btn {
      justify-self: start;
      min-width: 220px;
    }
  }
  h1 {
    font-size: 36px;
    margin-bottom: 8px;
  }
  .sub {
    color: rgba(255, 255, 255, 0.66);
    font-size: 15px;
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
  .address {
    text-align: center;
    overflow-wrap: anywhere;
    user-select: text;
  }
</style>
