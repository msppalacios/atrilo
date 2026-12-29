<script lang="ts">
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
      link = `${address ?? location.origin}/join#${invite}`
    } catch (e) {
      oops(e)
    }
  }

  async function copy() {
    if (navigator.share) return void navigator.share({ url: link }).catch(() => {})
    await navigator.clipboard?.writeText(link).then(() => say('Copied'), () => say('Select the link and copy it.'))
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

<main class="page plain">
  <Head title="People" fallback="/settings" />
  <p class="mut">Everyone gets a private library, chats and notes.</p>
  {#each people as p (p.id)}
    <button class="row" disabled={p.owner} onclick={() => ((open = { ...p }), (sure = false))}>
      <Avatar name={p.name} size={42} />
      <span class="grow">{p.name}</span>
      <span class="mut">{p.owner ? 'Owner' : p.mayShare ? 'Uses your models' : 'Uses own key'}</span>
    </button>
  {/each}
  <button class="btn" style="width:100%;margin-top:30px" onclick={invite}>Invite someone</button>
</main>

{#if open}
  <Sheet close={() => (open = null)} title={open.name}>
    <div class="row"><span class="grow">May use your shared models</span><Toggle on={open.mayShare} label="May use your shared models" change={share} /></div>
    <button class="btn g" style="width:100%;margin-top:18px" onclick={remove}>{sure ? 'Delete their library and account' : 'Remove'}</button>
  </Sheet>
{/if}
{#if link}
  <Sheet close={() => (link = '')} title="Invite">
    <p class="mut">The link works once, for three days.</p>
    {#if /\/\/(localhost|127\.0\.0\.1)[:/]/.test(link)}<p class="mut">This link only opens on this computer. To invite someone elsewhere, turn on phone access first.</p>{/if}
    {#if location.protocol !== 'https:'}<p class="mut">This address is not encrypted. Invite people from your https address.</p>{/if}
    <label class="field"><span>Link</span><input value={link} readonly onfocus={(e) => e.currentTarget.select()} /></label>
    <button class="btn" style="width:100%;margin-top:16px" onclick={copy}>Send the link</button>
  </Sheet>
{/if}
