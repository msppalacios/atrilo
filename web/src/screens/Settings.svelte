<script lang="ts">
  import { ChevronRight } from '@lucide/svelte'
  import { slide } from 'svelte/transition'
  import { get } from '../lib/api'
  import type { Phone } from '../lib/types'
  import { app, set, wants } from '../lib/app.svelte'
  import { GOALS } from '../lib/days'
  import { computer, place } from '../lib/place'
  import { go } from '../lib/router.svelte'
  import { hosting } from '../lib/shell'
  import { oops } from '../lib/toast.svelte'
  import type { Updates } from '../lib/types'
  import { notices } from '../lib/updates'
  import { chosenVoice } from '../lib/voices.svelte'
  import Avatar from '../ui/Avatar.svelte'
  import Head from '../ui/Head.svelte'
  import KeepRunning from '../ui/KeepRunning.svelte'
  import Pick from '../ui/Pick.svelte'
  import Toggle from '../ui/Toggle.svelte'

  let people = $state(0)
  let phone = $state('')
  if (app.user?.owner && computer()) get<Phone>('/phone').then((p) => (phone = p.step === 'ready' ? 'On' : p.step === 'off' ? 'Set up' : 'Finish setup')).catch(() => {})
  if (app.user?.owner) get<unknown[]>('/people').then((p) => (people = p.length)).catch(oops)

  let ready = $state(false)
  get<Updates>('/updates').then((u) => (ready = notices(u).some((n) => n.yours))).catch(() => {})

  const talking = [['both', 'Read and answer'], ['voice', 'Read only'], ['chat', 'Answer only'], ['neither', 'Neither']]
  let voice = $derived(chosenVoice(app.settings).name)
</script>

<main class="page plain">
  <Head />
  <button class="row me" onclick={() => go('/settings/profile')}>
    <Avatar name={app.user!.name} person={app.user!} size={56} />
    <span class="grow"><strong class="disp">{app.user!.name}</strong><span class="mut">{app.user!.owner ? 'Owner' : 'Member'}</span></span>
    <ChevronRight size={18} />
  </button>

  <h2 class="mut">Reading</h2>
  <div class="row">
    <span class="grow">Talking</span>
    <span class="now"><Pick value={app.settings.talking ?? 'both'} label="Talking" options={talking.map(([value, label]) => ({ value, label }))} change={(talking) => set({ talking }).catch(oops)} /></span>
  </div>
  {#if wants.voice}
    <button class="row" onclick={() => go('/settings/voice')}><span class="grow">Voices</span><span class="val">{voice}<ChevronRight size={17} /></span></button>
  {/if}
  <button class="row" onclick={() => go('/settings/models')}><span class="grow">Models</span><ChevronRight size={17} /></button>
  <div class="row">
    <span class="grow">Reading days</span>
    <Toggle on={app.settings.streaks !== 'no'} label="Reading days" change={(on) => set({ streaks: on ? 'yes' : 'no' }).catch(oops)} />
  </div>
  {#if app.settings.streaks !== 'no'}
    <div class="row" transition:slide={{ duration: 220 }}>
      <span class="grow">Daily goal</span>
      <span class="now"><Pick value={app.settings.goal ?? '10'} label="Daily goal" options={GOALS.map((g) => ({ value: String(g), label: `${g} min` }))} change={(goal) => set({ goal }).catch(oops)} /></span>
    </div>
  {/if}

  <h2 class="mut">{app.user!.owner ? `This ${place()}` : 'Your account'}</h2>
  {#if app.user!.owner}
    <button class="row" onclick={() => go('/settings/people')}><span class="grow">People</span><span class="val">{people || ''}<ChevronRight size={17} /></span></button>
  {/if}
  {#if app.user!.owner}
    <button class="row" onclick={() => go('/settings/backup')}><span class="grow">Backup and moving</span><ChevronRight size={17} /></button>
  {/if}
  {#if computer() && app.user!.owner}
    <button class="row" onclick={() => go('/settings/phone')}><span class="grow">Phone</span><span class="val">{phone}<ChevronRight size={17} /></span></button>
    <KeepRunning />
  {:else if !hosting}
    <div class="row"><span class="grow">Address</span><span class="val">{location.host}</span></div>
  {/if}

  <button class="row" onclick={() => go('/settings/updates')}><span class="grow">Updates</span><span class="val">{ready ? 'Ready' : ''}<ChevronRight size={17} /></span></button>

  <footer>
    <button class="mut tap" onclick={() => go('/settings/credits')}>Credits</button>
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
    font-size: var(--t-sub);
  }
  h2 {
    font-size: var(--t-small);
    font-weight: 500;
    margin: 22px 0 2px;
  }
  .now {
    color: #bdbab4;
  }
  footer {
    display: grid;
    justify-items: center;
    gap: 6px;
    margin-top: 30px;
    font-size: var(--t-small);
  }
</style>
