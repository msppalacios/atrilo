<script lang="ts">
  import { app } from '../lib/app.svelte'
  import { computer } from '../lib/place'
  import Head from '../ui/Head.svelte'
  import KeepRunning from '../ui/KeepRunning.svelte'
  import PhoneAccess from '../ui/PhoneAccess.svelte'
</script>

<main class="page plain">
  <Head fallback="/settings" />
  <PhoneAccess />
  <section>
    {#if computer() && app.user?.owner}<KeepRunning />{/if}
  </section>
</main>

<style>
  section {
    max-width: 380px;
    margin: 28px auto 0;
  }
</style>
