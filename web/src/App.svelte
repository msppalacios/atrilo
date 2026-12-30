<script lang="ts">
  import Backup from './screens/Backup.svelte'
  import Days from './screens/Days.svelte'
  import Finished from './screens/Finished.svelte'
  import SettingsNav from './ui/SettingsNav.svelte'
  import { onSignedOut } from './lib/api'
  import { app, boot, signedOut } from './lib/app.svelte'
  import { route } from './lib/router.svelte'
  import { stop } from './lib/player.svelte'
  import Toast from './ui/Toast.svelte'
  import Gate from './screens/Gate.svelte'
  import Onboarding from './screens/Onboarding.svelte'
  import Library from './screens/Library.svelte'
  import Opened from './screens/Opened.svelte'
  import Chats from './screens/Chats.svelte'
  import Kept from './screens/Kept.svelte'
  import Voices from './screens/Voices.svelte'
  import BookVoice from './screens/BookVoice.svelte'
  import Cast from './screens/Cast.svelte'
  import Sounds from './screens/Sounds.svelte'
  import Settings from './screens/Settings.svelte'
  import Reading from './screens/Reading.svelte'
  import { screen } from './lib/wide.svelte'
  import Profile from './screens/Profile.svelte'
  import People from './screens/People.svelte'
  import Services from './screens/Services.svelte'
  import Credits from './screens/Credits.svelte'
  import Updates from './screens/Updates.svelte'
  import PhoneSetup from './screens/PhoneSetup.svelte'

  let offline = $state(false)

  onSignedOut(() => {
    stop()
    signedOut()
  })
  boot().catch(() => (offline = true))

  let reading = $derived(/^\/book\/(\d+)\/(voice|cast)$/.exec(route.path))
  let finished = $derived(/^\/book\/(\d+)\/finished$/.exec(route.path))
  let book = $derived(/^\/book\/(\d+)(?:\/(chat|kept))?$/.exec(route.path))
</script>

{#if offline}
  <div class="page plain"><h1 class="disp title">Atrilo cannot be reached</h1><p class="mut" style="margin:12px 0 24px">Check that it is running, then try again.</p><button class="btn" onclick={() => location.reload()}>Try again</button></div>
{:else if !app.ready}
  <div></div>
{:else if !app.user}
  <Gate />
{:else if !app.settings.onboarded}
  <Onboarding />
{:else if finished}
  {#key finished[1]}<Finished id={Number(finished[1])} />{/key}
{:else if route.path === '/days'}
  <Days />
{:else if reading}
  {#key reading[1]}
    {#if reading[2] === 'voice'}<BookVoice id={Number(reading[1])} />{:else}<Cast id={Number(reading[1])} />{/if}
  {/key}
{:else if book}
  {#key book[1]}<Opened id={Number(book[1])} tab={book[2] ?? 'read'} />{/key}
{:else if route.path === '/chats'}
  <Chats />
{:else if route.path === '/kept'}
  <Kept />
{:else if route.path === '/voices'}
  <Voices />
{:else if route.path === '/sounds'}
  <Sounds />
{:else if route.path.startsWith('/settings')}
  <div class="settings">
    <SettingsNav />
    {#if route.path === '/settings/profile'}
      <Profile />
    {:else if route.path === '/settings/phone'}
      <PhoneSetup />
    {:else if route.path === '/settings/people'}
      <People />
    {:else if route.path === '/settings/services'}
      <Services />
    {:else if route.path === '/settings/voice'}
      <Services only="voice" />
    {:else if route.path === '/settings/chat'}
      <Services only="chat" />
    {:else if route.path === '/settings/spending'}
      <Services only="spending" />
    {:else if route.path === '/settings/backup'}
      <Backup />
    {:else if route.path === '/settings/updates'}
      <Updates />
    {:else if route.path === '/settings/credits'}
      <Credits />
    {:else}
      {#if screen.wide}<Reading />{:else}<Settings />{/if}
    {/if}
  </div>
{:else}
  <Library />
{/if}
<Toast />
