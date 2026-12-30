<script lang="ts">
  import { app } from '../lib/app.svelte'
  import { go } from '../lib/router.svelte'
  import Avatar from './Avatar.svelte'
</script>

<button class="wide" aria-label="Settings" onclick={() => go('/settings')}><Avatar name={app.user!.name} person={app.user!} /></button>
