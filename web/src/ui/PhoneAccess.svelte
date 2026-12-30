<script lang="ts">
  // Puts a computer's library on a phone: sign in once, scan the code.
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
    const timer = setInterval(() => read().catch(() => {}), 1500)
    return () => clearInterval(timer)
  })
</script>

<h1 class="disp">Take it<br />with you</h1>
{#if !phone}
  <p class="sub">One moment.</p>
{:else if phone.step === 'off'}
  <p class="sub">Read and listen on your phone, at home or away. It uses a free Tailscale account, and your browser opens once to sign in. The address is public, and only your accounts can get in.</p>
  <button class="btn" onclick={() => turn(true)}>Set up my phone</button>
{:else if phone.step === 'signin'}
  <p class="sub">Step 1 of 2: sign in to Tailscale, or make a free account. Come back here when it says you are connected.</p>
  <a class="btn" href={phone.link} target="_blank" rel="noreferrer">Sign in to Tailscale</a>
  <p class="sub waiting" role="status">Waiting for you to sign in</p>
{:else if phone.step === 'allow'}
  <p class="sub">Step 2 of 2: allow Tailscale to give this {computer} a web address. Turn on what the page asks for.</p>
  <a class="btn" href={phone.link} target="_blank" rel="noreferrer">Open Tailscale</a>
  <p class="sub waiting" role="status">Waiting for permission</p>
{:else if phone.step === 'starting'}
  <p class="sub waiting" role="status">Getting your address</p>
{:else if phone.step === 'ready'}
  <p class="sub">Scan this with your phone's camera, sign in, then add Atrilo to your home screen. It works while this {computer} is awake and Atrilo is open. To keep it reachable after closing, turn on Keep running when closed in Settings, under Phone.</p>
  <img class="code" src={at('/api/phone/qr')} alt="Code for {phone.address}" />
  <p class="sub address">{phone.address}</p>
{:else}
  <p class="sub">The address could not be set up: {phone.error}</p>
  <button class="btn" onclick={() => turn(true)}>Try again</button>
{/if}
{#if done}
  <button class="btn g" onclick={done}>{phone?.step === 'ready' ? 'Done' : 'Skip'}</button>
{:else if phone && phone.step !== 'off'}
  <button class="btn g" onclick={() => turn(false)}>Turn off</button>
{/if}

<style>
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
