<script lang="ts">
  import { ChevronRight } from '@lucide/svelte'
  import { del, get, post } from '../lib/api'
  import type { Phone } from '../lib/types'
  import { app, set, wants } from '../lib/app.svelte'
  import { hosting } from '../lib/shell'
  import { go } from '../lib/router.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Updates } from '../lib/types'
  import { notices, type Notice } from '../lib/updates'
  import Avatar from '../ui/Avatar.svelte'
  import Head from '../ui/Head.svelte'
  import Toggle from '../ui/Toggle.svelte'

  let people = $state(0)
  let phone = $state('')
  if (app.user?.owner && hosting) get<Phone>('/phone').then((p) => (phone = p.step === 'ready' ? 'On' : p.step === 'off' ? 'Set up' : 'Finish setup')).catch(() => {})
  if (app.user?.owner) get<unknown[]>('/people').then((p) => (people = p.length)).catch(oops)

  // The desktop app stops when it is closed, unless this is on.
  let background = $state(false)
  if (app.user?.owner && hosting) get<{ on: boolean }>('/background').then((b) => (background = b.on)).catch(() => {})
  const keep = (on: boolean) => post<{ on: boolean }>('/background', { on }).then((b) => (background = b.on)).catch(oops)

  // What the built-in voice takes on disk, so it can be taken off again.
  let voiceBytes = $state(0)
  if (app.user?.owner) get<{ kept: number }>('/voices/storage').then((v) => (voiceBytes = v.kept)).catch(() => {})
  let sure = $state(false)
  async function removeVoice() {
    if (!sure) return void (sure = true)
    await del('/voices/download').then(() => (voiceBytes = 0), oops)
    sure = false
  }

  let updates = $state<Notice[]>([])
  get<Updates>('/updates').then((u) => (updates = notices(u))).catch(() => {})
  let checked = $state<'' | 'checking' | 'latest' | 'found' | 'failed'>('')
  async function check() {
    checked = 'checking'
    try {
      const u = await get<Updates>('/updates?now')
      updates = notices(u)
      checked = u.failed ? 'failed' : updates.length ? 'found' : 'latest'
    } catch {
      checked = 'failed'
    }
  }
  const CHECKED = { '': '', checking: 'Checking', latest: 'Up to date', found: 'See above', failed: 'Could not check. Try again later.' }

  const talking = [['both', 'Read and answer'], ['voice', 'Read only'], ['chat', 'Answer only'], ['neither', 'Neither']]
  let voice = $derived.by(() => {
    if (app.settings.useService === 'yes' && app.settings.serviceVoice) return app.settings.serviceVoice
    const id = app.settings.voice ?? 'af_heart'
    return id.slice(3, 4).toUpperCase() + id.slice(4)
  })
  let sound = $derived(app.settings.sound ? app.settings.sound[0].toUpperCase() + app.settings.sound.slice(1).replace('amp', 'amplight') : 'Off')
</script>

<main class="page plain">
  <Head />
  <button class="row me" onclick={() => go('/settings/profile')}>
    <Avatar name={app.user!.name} size={64} />
    <span class="grow"><strong class="disp">{app.user!.name}</strong><span class="mut">{app.user!.owner ? 'Owner' : 'Member'}</span></span>
    <ChevronRight size={18} />
  </button>

  {#each updates as n (n.title + n.how)}
    <div class="row">
      <span class="grow">{n.title}<br /><small class="mut">{n.how}</small></span>
      {#if n.action}<a class="val" href={n.action.href} target={n.action.href.startsWith("https:") ? "_blank" : undefined} rel="noreferrer noopener">{n.action.label}</a>{/if}
    </div>
  {/each}

  <h2 class="mut">Reading</h2>
  <label class="row">
    <span class="grow">Talking</span>
    <select value={app.settings.talking ?? 'both'} onchange={(e) => set({ talking: e.currentTarget.value }).catch(oops)}>
      {#each talking as [id, name] (id)}<option value={id}>{name}</option>{/each}
    </select>
  </label>
  {#if wants.voice}
    <button class="row" onclick={() => go('/voices')}><span class="grow">Voice</span><span class="val">{voice}<ChevronRight size={17} /></span></button>
    <button class="row" onclick={() => go('/sounds')}><span class="grow">Soundscape</span><span class="val">{sound}<ChevronRight size={17} /></span></button>
  {/if}
  <div class="row">
    <span class="grow">Reading days</span>
    <Toggle on={app.settings.streaks !== 'no'} label="Reading days" change={(on) => set({ streaks: on ? 'yes' : 'no' }).catch(oops)} />
  </div>

  <h2 class="mut">{app.user!.owner ? 'This server' : 'Your account'}</h2>
  {#if app.user!.owner}
    <button class="row" onclick={() => go('/settings/people')}><span class="grow">People</span><span class="val">{people || ''}<ChevronRight size={17} /></span></button>
  {/if}
  {#if voiceBytes}
    <div class="row">
      <span class="grow">Built-in voice<br /><small class="mut">{Math.round(voiceBytes / 1e6)} MB on {hosting ? 'this computer' : 'this server'}</small></span>
      <button class="mut" onclick={removeVoice}>{sure ? 'Remove it' : 'Remove'}</button>
    </div>
  {/if}
  <button class="row" onclick={() => go('/settings/services')}><span class="grow">Services and usage</span><ChevronRight size={17} /></button>
  {#if app.user!.owner}
    <button class="row" onclick={() => go('/settings/backup')}><span class="grow">Backup and moving</span><ChevronRight size={17} /></button>
  {/if}
  {#if hosting}
    {#if app.user!.owner}
      <button class="row" onclick={() => go('/settings/phone')}><span class="grow">Phone</span><span class="val">{phone}<ChevronRight size={17} /></span></button>
      <div class="row">
        <span class="grow">Keep running when closed<br /><small class="mut">{background ? 'Phones reach this computer while it is awake.' : 'Off: closing Atrilo stops it, and phones cannot reach it.'}</small></span>
        <Toggle on={background} label="Keep running when closed" change={keep} />
      </div>
    {/if}
  {:else}
    <div class="row"><span class="grow">Address</span><span class="val">{location.host}</span></div>
  {/if}

  <h2 class="mut">Updates</h2>
  <div class="row">
    <span class="grow">Atrilo {app.version}<br /><small class="mut" role="status">{CHECKED[checked]}</small></span>
    <button class="mut" disabled={checked === 'checking'} onclick={check}>Check for updates</button>
  </div>

  <footer>
    <button class="mut" onclick={() => go('/settings/credits')}>Credits</button>
  </footer>
</main>

<style>
  .me {
    padding: 8px 0 20px;
  }
  .me .grow {
    display: grid;
  }
  .me strong {
    font-size: 28px;
  }
  h2 {
    font-size: 13.5px;
    font-weight: 500;
    margin: 22px 0 2px;
  }
  select {
    color: #bdbab4;
    text-align: right;
    appearance: none;
  }
  option {
    background: #111112;
  }
  footer {
    display: grid;
    justify-items: center;
    gap: 6px;
    margin-top: 30px;
    font-size: 14px;
  }
</style>
