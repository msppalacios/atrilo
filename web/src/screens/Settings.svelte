<script lang="ts">
  import { ChevronRight } from '@lucide/svelte'
  import { slide } from 'svelte/transition'
  import { get } from '../lib/api'
  import type { Phone } from '../lib/types'
  import { app, set, wants } from '../lib/app.svelte'
  import { GOALS } from '../lib/days'
  import { hosting } from '../lib/shell'
  import { go } from '../lib/router.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Updates } from '../lib/types'
  import { notices } from '../lib/updates'
  import { chosenVoice } from '../lib/voices.svelte'
  import Avatar from '../ui/Avatar.svelte'
  import Head from '../ui/Head.svelte'
  import KeepRunning from '../ui/KeepRunning.svelte'
  import Toggle from '../ui/Toggle.svelte'

  let people = $state(0)
  let phone = $state('')
  if (app.user?.owner && hosting) get<Phone>('/phone').then((p) => (phone = p.step === 'ready' ? 'On' : p.step === 'off' ? 'Set up' : 'Finish setup')).catch(() => {})
  if (app.user?.owner) get<unknown[]>('/people').then((p) => (people = p.length)).catch(oops)

  let ready = $state(false)
  get<Updates>('/updates').then((u) => (ready = notices(u).length > 0)).catch(() => {})

  const talking = [['both', 'Read and answer'], ['voice', 'Read only'], ['chat', 'Answer only'], ['neither', 'Neither']]
  let voice = $derived(chosenVoice(app.settings).name)
</script>

<main class="page plain">
  <Head />
  <button class="row me" onclick={() => go('/settings/profile')}>
    <Avatar name={app.user!.name} person={app.user!} size={64} />
    <span class="grow"><strong class="disp">{app.user!.name}</strong><span class="mut">{app.user!.owner ? 'Owner' : 'Member'}</span></span>
    <ChevronRight size={18} />
  </button>

  <h2 class="mut">Reading</h2>
  <label class="row">
    <span class="grow">Talking</span>
    <select value={app.settings.talking ?? 'both'} onchange={(e) => set({ talking: e.currentTarget.value }).catch(oops)}>
      {#each talking as [id, name] (id)}<option value={id}>{name}</option>{/each}
    </select>
  </label>
  {#if wants.voice}
    <button class="row" onclick={() => go('/settings/voice')}><span class="grow">Voice</span><span class="val">{voice}<ChevronRight size={17} /></span></button>
  {/if}
  <div class="row">
    <span class="grow">Reading days</span>
    <Toggle on={app.settings.streaks !== 'no'} label="Reading days" change={(on) => set({ streaks: on ? 'yes' : 'no' }).catch(oops)} />
  </div>
  {#if app.settings.streaks !== 'no'}
    <label class="row" transition:slide={{ duration: 220 }}>
      <span class="grow">Daily goal</span>
      <select value={app.settings.goal ?? '10'} onchange={(e) => set({ goal: e.currentTarget.value }).catch(oops)}>
        {#each GOALS as g (g)}<option value={String(g)}>{g} min</option>{/each}
      </select>
    </label>
  {/if}

  <h2 class="mut">{app.user!.owner ? 'This server' : 'Your account'}</h2>
  {#if app.user!.owner}
    <button class="row" onclick={() => go('/settings/people')}><span class="grow">People</span><span class="val">{people || ''}<ChevronRight size={17} /></span></button>
  {/if}
  <button class="row" onclick={() => go('/settings/services')}><span class="grow">Services and usage</span><ChevronRight size={17} /></button>
  {#if app.user!.owner}
    <button class="row" onclick={() => go('/settings/backup')}><span class="grow">Backup and moving</span><ChevronRight size={17} /></button>
  {/if}
  {#if hosting}
    {#if app.user!.owner}
      <button class="row" onclick={() => go('/settings/phone')}><span class="grow">Phone</span><span class="val">{phone}<ChevronRight size={17} /></span></button>
      <KeepRunning />
    {/if}
  {:else}
    <div class="row"><span class="grow">Address</span><span class="val">{location.host}</span></div>
  {/if}

  <button class="row" onclick={() => go('/settings/updates')}><span class="grow">Updates</span><span class="val">{ready ? 'Ready' : ''}<ChevronRight size={17} /></span></button>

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
