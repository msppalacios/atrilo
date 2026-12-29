<script lang="ts">
  // First visit of an account: what to do with books, then the voice.
  import { ArrowRight } from '@lucide/svelte'
  import { get } from '../lib/api'
  import { app, loadBooks, set, wants } from '../lib/app.svelte'
  import { oops } from '../lib/toast.svelte'
  import type { Voices } from '../lib/types'
  import { downloadVoice, type Amount } from '../lib/download'
  import Progress from '../ui/Progress.svelte'
  import { hosting } from '../lib/shell'
  import PhoneAccess from '../ui/PhoneAccess.svelte'
  import AddBook from '../ui/AddBook.svelte'
  import Gradient from '../ui/Gradient.svelte'

  const MOBY = ['#032234', '#163c53', '#fe8a60', '#ffbe9e']
  const ways = [
    ['both', 'Listen and ask', 'Books read aloud, and a chat about them.'],
    ['voice', 'Listen', 'Books read aloud.'],
    ['chat', 'Ask', 'Read yourself, and chat about the book.'],
    ['neither', 'Just read', 'No voices or chat. Nothing to set up.'],
  ]
  let step = $state(0)
  let voices = $state<Voices | null>(null)
  let downloading = $state(false)
  let amount = $state<Amount>({ done: 0, total: 0 })

  async function pick(way: string) {
    await set({ talking: way }).catch(oops)
    if (wants.voice) {
      voices = await get<Voices>('/voices').catch(() => null)
      const v = voices
      if (v && !v.builtinProblem && !v.installed.af_heart) return void (step = 1)
    }
    step = 2
  }

  async function download() {
    downloading = true
    try {
      amount = { done: 0, total: 0 }
      await downloadVoice('af_heart', (a) => (amount = a))
      step = 2
    } catch (e) {
      oops(e)
    } finally {
      downloading = false
    }
  }

  // The computer keeping the library is where a phone is added.
  const keeper = hosting && !!app.user?.owner

  async function added() {
    await loadBooks().catch(oops)
    if (keeper) step = 3
    else await finish()
  }

  async function finish() {
    await set({ onboarded: 'yes' }).catch(oops)
    await loadBooks().catch(oops)
  }
</script>

<div class="on">
  <Gradient pal={MOBY} setup />
  <div class="body">
    <div class="steps">{#each keeper ? [0, 1, 2, 3] : [0, 1, 2] as i (i)}<i class:done={i <= step}></i>{/each}</div>
    {#if step === 0}
      <section class="in">
        <h1 class="disp">How do you want<br />your books?</h1>
        {#each ways as [id, title, line] (id)}
          <button class="row" onclick={() => pick(id)}>
            <span class="grow"><strong>{title}</strong><span class="sub">{line}</span></span>
            <ArrowRight size={20} />
          </button>
        {/each}
        <p class="sub note">You can change this later in Settings.</p>
      </section>
    {:else if step === 1}
      <section class="in">
        <h1 class="disp">Get the voice</h1>
        <p class="sub">A voice that runs on your server, free and private. It is a download of about 100 MB, once.</p>
        {#if downloading}
          <Progress {amount} label="Downloading" />
        {:else}
          <button class="btn" onclick={download}>Download</button>
        {/if}
        <button class="btn g" onclick={() => (step = 2)} disabled={downloading}>Not now</button>
      </section>
    {:else if step === 2}
      <section class="in">
        <h1 class="disp">Add your<br />first book</h1>
        <p class="sub">EPUB or PDF.</p>
        <AddBook done={added}>{#snippet children(pick, busy, status)}<button class="btn" onclick={pick} disabled={busy}>{busy ? status : 'Choose a file'}</button>{/snippet}</AddBook>
        <button class="btn g" onclick={() => (keeper ? (step = 3) : finish())}>Later</button>
        {#if wants.chat && app.user}<p class="sub note">Chat needs a model. Add one any time in Settings, free ones included.</p>{/if}
      </section>
    {:else}
      <section class="in"><PhoneAccess done={finish} /></section>
    {/if}
  </div>
</div>

<style>
  .on {
    min-height: 100dvh;
    position: relative;
    padding: var(--top) 24px var(--bot);
    display: flex;
    flex-direction: column;
  }
  .body {
    position: relative;
    flex: 1;
    display: flex;
    flex-direction: column;
    width: 100%;
    max-width: 400px;
    margin: 0 auto;
  }
  .steps {
    display: flex;
    gap: 5px;
    margin-top: 14px;
  }
  .steps i {
    flex: 1;
    height: 2px;
    background: rgba(255, 255, 255, 0.22);
    transition: background 0.3s;
  }
  .steps i.done {
    background: #fff;
  }
  section {
    margin-top: auto;
    display: grid;
    gap: 10px;
    padding-bottom: 8px;
  }
  /* In a window the questions sit in its middle; on a phone, under the thumb. */
  @media (min-width: 700px) {
    section {
      margin-bottom: auto;
    }
  }
  h1 {
    font-size: 36px;
    margin-bottom: 8px;
  }
  .sub {
    display: block;
    color: rgba(255, 255, 255, 0.66);
    font-size: 15px;
  }
  .note {
    margin-top: 8px;
  }
</style>
