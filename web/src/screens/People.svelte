<script lang="ts">
  import { Ellipsis, Trash2 } from '@lucide/svelte'
  import { base } from '../lib/base'
  import { copy } from '../lib/copy'
  import { del, get, patch, post } from '../lib/api'
  import { oops, say } from '../lib/toast.svelte'
  import type { User } from '../lib/types'
  import Avatar from '../ui/Avatar.svelte'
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

  async function send() {
    if (navigator.share) return void navigator.share({ url: link }).catch(() => {})
    say((await copy(link)) ? 'Copied' : 'Select the link and copy it.')
  }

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
</script>

{#snippet who(p: User, how: string)}
  <Avatar name={p.name} person={p} size={42} />
  <span class="grow">{p.name}</span>
  <span class="mut">{how}</span>
{/snippet}

<main class="page plain">
  <Head title="People" fallback="/settings" />
  <p class="mut">Everyone gets a private library, chats and notes.</p>
  {#each people as p (p.id)}
    {#if p.owner}
      <div class="row">{@render who(p, 'Owner')}</div>
    {:else}
      <button class="row" onclick={() => ((open = { ...p }), (sure = false))}>{@render who(p, p.mayShare ? 'Uses your models' : 'Uses own key')}<Ellipsis size={19} /></button>
    {/if}
  {/each}
  <button class="btn" style="width:100%;margin-top:30px" onclick={invite}>Invite someone</button>
</main>

{#if open}
  <Sheet close={() => (open = null)} title={open.name}>
    <div class="row"><span class="grow">May use your shared models</span><Toggle on={open.mayShare} label="May use your shared models" change={share} /></div>
    <button class="row bad" onclick={remove}><Trash2 size={20} /><span class="grow">{sure ? 'Delete their library and account' : 'Remove'}</span></button>
  </Sheet>
{/if}
{#if link}
  <Sheet close={() => (link = '')} title="Invite" kind="form">
    <p class="mut">The link works once, for three days.</p>
    {#if /\/\/(localhost|127\.0\.0\.1)[:/]/.test(link)}<p class="mut">This link only opens on this computer. To invite someone elsewhere, turn on phone access first.</p>{/if}
    <label class="field"><span>Link</span><input value={link} readonly onfocus={(e) => e.currentTarget.select()} /></label>
    <button class="btn" style="width:100%;margin-top:16px" onclick={send}>Send the link</button>
  </Sheet>
{/if}
