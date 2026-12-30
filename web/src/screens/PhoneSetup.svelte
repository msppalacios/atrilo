<script lang="ts">
  import { app } from '../lib/app.svelte'
  import { hosting } from '../lib/shell'
  import Head from '../ui/Head.svelte'
  import KeepRunning from '../ui/KeepRunning.svelte'
  import PhoneAccess from '../ui/PhoneAccess.svelte'
</script>

<main class="page plain">
  <Head fallback="/settings" />
  <section>
    <PhoneAccess />
    {#if hosting && app.user?.owner}<KeepRunning />{/if}
  </section>
</main>

<style>
  section {
    display: grid;
    gap: 10px;
    max-width: 400px;
    margin: 0 auto;
  }
</style>
