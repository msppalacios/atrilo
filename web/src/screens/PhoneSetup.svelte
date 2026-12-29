<script lang="ts">
  import Head from '../ui/Head.svelte'
  import PhoneAccess from '../ui/PhoneAccess.svelte'
</script>

<main class="page plain">
  <Head fallback="/settings" />
  <section><PhoneAccess /></section>
</main>

<style>
  section {
    display: grid;
    gap: 10px;
    max-width: 400px;
    margin: 0 auto;
  }
</style>
