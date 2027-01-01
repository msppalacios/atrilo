<script lang="ts">
  import { Check, Link, Plus, Share2, Trash2 } from '@lucide/svelte'
  import { base } from '../lib/base'
  import { copy } from '../lib/copy'
  import { del, get, patch, post } from '../lib/api'
  import { oops, say } from '../lib/toast.svelte'
  import type { User } from '../lib/types'
  import Avatar from '../ui/Avatar.svelte'
  import { app } from '../lib/app.svelte'
  import { lightOf } from '../lib/face'
  import { calm, OUT } from '../lib/motion'
  import { computer } from '../lib/place'
  import Gradient from '../ui/Gradient.svelte'
  import Head from '../ui/Head.svelte'
  import Sheet from '../ui/Sheet.svelte'
  import Toggle from '../ui/Toggle.svelte'

  let people = $state<User[]>([])
  let open = $state<User | null>(null)
  let link = $state('')
  let sure = $state(false)
  const load = () => get<User[]>('/people').then((p) => (people = p)).catch(oops)
  load()

  async function invite() {
    try {
      const { invite, address } = await post<{ invite: string; address?: string }>('/invites')
      link = `${address ?? location.origin}${base}/join#${invite}`
    } catch (e) {
      oops(e)
    }
  }

  // The invitation is in the light of who sends it.
  let pal = $state<string[]>()
  let bright = $state(false)
  $effect(() => void lightOf(app.user!).then((p) => (pal = p)))
  let copied = $state(false)
  // The link itself is shown only where it cannot be copied for them.
  let bare = $state(false)
  async function take() {
    if (!(await copy(link))) return void (bare = true)
    copied = true
    setTimeout(() => (copied = false), 2400)
  }
  const canShare = !!navigator.share
  const send = () => navigator.share({ url: link }).catch(() => {})

  async function share(on: boolean) {
    if (!open) return
    open.mayShare = on
    await patch(`/people/${open.id}`, { mayShare: on }).catch(oops)
    load()
  }

  async function remove() {
    if (!sure) return void (sure = true)
    if (open) await del(`/people/${open.id}`).catch(oops)
    open = null
    load()
  }

  const come = (node: HTMLElement, i: number) => {
    if (!calm()) node.animate({ opacity: [0, 1], transform: ['translateX(-46px) scale(.8)', 'none'] }, { duration: 620, delay: 120 + Math.min(i, 9) * 60, easing: OUT, fill: 'backwards' })
  }
</script>

<main class="page plain">
  <Head title="People" fallback="/settings" />
  <p class="mut lead">Everyone gets a private library, chats and notes.</p>
  <div class="faces">
    {#each people as p, i (p.id)}
      {#if p.owner}
        <div class="one" use:come={i}><Avatar name={p.name} person={p} size={92} /><strong>{p.name}</strong><small class="mut">Owner</small></div>
      {:else}
        <button class="one" use:come={i} onclick={() => ((open = { ...p }), (sure = false))}><Avatar name={p.name} person={p} size={92} /><strong>{p.name}</strong><small class="mut">{p.mayShare ? 'Uses your models' : 'Uses own models'}</small></button>
      {/if}
    {/each}
    {#if people.length}<button class="one add" use:come={people.length} onclick={invite}><b><Plus size={30} /></b><strong>Invite</strong><small class="mut">Send a link</small></button>{/if}
  </div>
</main>

{#if open}
  <Sheet close={() => (open = null)}>
    <div class="row"><span class="grow">May use your shared models</span><Toggle on={open.mayShare} label="May use your shared models" change={share} /></div>
    <button class="row bad" onclick={remove}><Trash2 size={20} /><span class="grow">{sure ? 'Delete their library and account' : 'Remove'}</span></button>
  </Sheet>
{/if}
{#if link}
  <Sheet close={() => (link = '')} title="Invite" kind="form">
    <div class="card" class:bright>
      {#if pal}<Gradient {pal} seed={2} onpale={(p) => (bright = p)} />{/if}
      <div><Avatar name={app.user!.name} person={app.user!} size={64} /><p class="disp">{app.user!.name} saved you a seat in the library</p><small>One person, for three days</small></div>
    </div>
    {#if /\/\/(localhost|127\.0\.0\.1)[:/]/.test(link)}<p class="mut only">This link opens on this computer only. {computer() ? 'To invite someone elsewhere, turn on phone access first.' : 'To invite someone elsewhere, open Atrilo at the server’s own address first.'}</p>{/if}
    {#if bare}<label class="field"><span>Select the link and copy it</span><input value={link} readonly onfocus={(e) => e.currentTarget.select()} /></label>{/if}
    <div class="ways">
      <button class="btn" onclick={take}>{#if copied}<Check size={19} />Copied{:else}<Link size={19} />Copy link{/if}</button>
      {#if canShare}<button class="btn g" onclick={send}><Share2 size={19} />Share</button>{/if}
    </div>
  </Sheet>
{/if}

<style>
  .faces {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
    gap: 40px 16px;
    margin-top: 34px;
  }
  .one {
    display: grid;
    justify-items: center;
    align-content: start;
    gap: 3px;
    min-width: 0;
    text-align: center;
    border-radius: 24px;
  }
  .one strong {
    max-width: 100%;
    margin-top: 12px;
    font-size: var(--t-text);
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .one small {
    font-size: var(--t-small);
  }
  .one :global(:is(img, .disp)),
  .one b {
    transition: transform 0.35s var(--ease-out);
  }
  .one b {
    width: 92px;
    height: 92px;
    display: grid;
    place-items: center;
    border-radius: 46px;
    background: var(--s2);
  }
  button.one:active :global(:is(img, .disp, b)) {
    transform: scale(0.95);
  }
  @media (hover: hover) {
    button.one:hover :global(:is(img, .disp, b)) {
      transform: translateY(-5px);
    }
  }
  .card {
    position: relative;
    overflow: hidden;
    border-radius: 22px;
    margin: 4px 0 16px;
  }
  .card.bright {
    color: #1c1710;
  }
  .card > div:last-child {
    position: relative;
    padding: 24px;
  }
  .card p {
    font-size: var(--t-sub);
    line-height: 1.1;
    margin: 46px 0 8px;
    max-width: 11em;
  }
  .card small {
    font-size: var(--t-small);
    opacity: 0.8;
  }
  .only {
    font-size: var(--t-label);
    margin: 0 2px;
  }
  .ways {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
    gap: 10px;
    margin-top: 18px;
  }
  @media (max-width: 899px) {
    .faces {
      grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
      gap: 30px 10px;
      margin-top: 24px;
    }
  }
</style>
