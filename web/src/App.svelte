<script lang="ts">
  import Backup from './screens/Backup.svelte'
  import Days from './screens/Days.svelte'
  import Finished from './screens/Finished.svelte'
  import SettingsNav from './ui/SettingsNav.svelte'
  import { onSignedOut } from './lib/api'
  import { app, boot, signedOut } from './lib/app.svelte'
  import { route } from './lib/router.svelte'
  import { quiet } from './lib/ambient.svelte'
  import { stop } from './lib/player.svelte'
  import { enter, leave } from './lib/motion'
  import Adding from './ui/Adding.svelte'
  import Toast from './ui/Toast.svelte'
  import Gate from './screens/Gate.svelte'
  import Onboarding from './screens/Onboarding.svelte'
  import Library from './screens/Library.svelte'
  import Opened from './screens/Opened.svelte'
  import Chats from './screens/Chats.svelte'
  import Kept from './screens/Kept.svelte'
  import Sounds from './screens/Sounds.svelte'
  import Settings from './screens/Settings.svelte'
  import Reading from './screens/Reading.svelte'
  import { screen } from './lib/wide.svelte'
  import Profile from './screens/Profile.svelte'
  import People from './screens/People.svelte'
  import Models from './screens/Models.svelte'
  import Voices from './screens/Voices.svelte'
  import Credits from './screens/Credits.svelte'
  import Updates from './screens/Updates.svelte'
  import PhoneSetup from './screens/PhoneSetup.svelte'

  let offline = $state(false)

  onSignedOut(() => {
    quiet()
    stop()
    signedOut()
  })
  // The page in place before this script has gone; a failure is shown, never a black screen.
  boot().catch(() => (offline = true))

  // A screen on its way out still asks which book it was: the last answer stands.
  function match(re: RegExp) {
    const now = $derived(re.exec(route.path))
    let last: RegExpExecArray | null = null
    return { get on() { return !!now }, get id() { return (last = now ?? last)?.[1] ?? '' }, get tab() { return (last = now ?? last)?.[2] } }
  }
  const finished = match(/^\/book\/(\d+)\/finished$/)
  const kept = match(/^\/kept\/(\d+)$/)
  const book = match(/^\/book\/(\d+)(?:\/(chat|kept|voice|cast))?$/)
</script>

{#if offline}
  <div class="page plain"><h1 class="disp title">Atrilo cannot be reached</h1><p class="mut" style="margin:12px 0 24px">Check that it is running, then try again.</p><button class="btn" onclick={() => location.reload()}>Try again</button></div>
{:else if !app.ready}
  <div class="opening" role="status"><i></i><span>Opening Atrilo</span></div>
{:else if !app.user}
  <Gate />
{:else if !app.settings.onboarded}
  <Onboarding />
{:else if finished.on}
  {#key finished.id}<Finished id={Number(finished.id)} />{/key}
{:else if route.path === '/days'}
  <Days />
{:else if book.on}
  {#key book.id}<Opened id={Number(book.id)} tab={book.tab === 'chat' || book.tab === 'kept' ? book.tab : 'read'} />{/key}
{:else if route.path === '/chats'}
  <Chats />
{:else if route.path === '/kept'}
  <Kept />
{:else if kept.on}
  {#key kept.id}<Kept id={Number(kept.id)} />{/key}
{:else if route.path === '/sounds'}
  <Sounds />
{:else if route.path.startsWith('/settings')}
  <div class="settings" in:enter|global out:leave|global>
    <SettingsNav />
    {#if route.path === '/settings/reading'}
      <Reading />
    {:else if route.path === '/settings/profile'}
      <Profile />
    {:else if route.path === '/settings/phone'}
      <PhoneSetup />
    {:else if route.path === '/settings/people'}
      <People />
    {:else if route.path === '/settings/voice'}
      <Voices />
    {:else if ['/settings/models', '/settings/services', '/settings/chat', '/settings/spending'].includes(route.path)}
      <Models />
    {:else if route.path === '/settings/backup'}
      <Backup />
    {:else if route.path === '/settings/updates'}
      <Updates />
    {:else if route.path === '/settings/credits'}
      <Credits />
    {:else}
      {#if screen.wide}<Profile />{:else}<Settings />{/if}
    {/if}
  </div>
{:else}
  <Library />
{/if}
<Adding />
<Toast />
