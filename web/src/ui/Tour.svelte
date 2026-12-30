<script lang="ts">
  // What Atrilo does, on the first visit: four pages, each showing the thing itself.
  import { fade } from 'svelte/transition'
  import MovingLines from './MovingLines.svelte'

  let { done, short = true }: { done: () => void; short?: boolean } = $props()
  const MOBY = ['#032234', '#163c53', '#fe8a60', '#ffbe9e']
  const all = [
    { id: 'listen', title: 'Listen along', line: 'A voice reads and the page keeps up. Or use your own audiobook.' },
    { id: 'ask', title: 'Ask about the book', line: 'Answers come from what you have read so far.' },
    { id: 'keep', title: 'Keep what matters', line: 'Mark a line or save an answer. Add a note, find it later, or share it.' },
    { id: 'short', title: 'Shorter chapters', line: 'For many non-fiction books, each chapter in about half the time. The full text is always one tap away.' },
  ]
  let pages = $derived(short ? all : all.slice(0, 3))
  let n = $state(0)
  let width = $state(0)
  let height = $state(0)
  let size = $derived(Math.round(Math.max(28, Math.min(110, width / 9, height / 9))))
  const next = () => (n === pages.length - 1 ? done() : n++)
</script>

<svelte:window bind:innerHeight={height} />

<div class="tour">
  <button class="skip" onclick={done}>Skip</button>
  <div class="stage" bind:clientWidth={width}>
    {#key n}
      <div class="leaf" in:fade={{ duration: 260, delay: 160 }} out:fade={{ duration: 140 }}>
        <div class="art" aria-hidden="true">
          {#if pages[n].id === 'listen' && width}
            <MovingLines lines={['Call me Ishmael.', 'Some years ago,']} pal={MOBY} {size} height={Math.round(size * 2.8)} />
          {:else if pages[n].id === 'ask' && width}
            <p class="bubble">Why does Ishmael go to sea?</p>
            <MovingLines lines={['To shake off', 'a dark mood.']} pal={MOBY} {size} height={Math.round(size * 2.8)} />
          {:else if pages[n].id === 'keep'}
            <div class="kept">
              <p class="lit under">It is a way I have of driving off the spleen.</p>
              <small>Underline, from the page</small>
              <p class="lit">Going to sea is what Ishmael does instead of picking a fight.</p>
              <small>Echo, from a chat</small>
            </div>
          {:else if pages[n].id === 'short'}
            <div class="kept">
              <p class="choice"><span>Full</span><strong>In short</strong></p>
              <h3 class="disp">Start smaller than feels useful</h3>
              <p class="lit small">Pick an amount so small that skipping it would feel silly. The habit of showing up comes first. The amount can grow later.</p>
            </div>
          {/if}
        </div>
        <h1 class="disp">{pages[n].title}</h1>
        <p class="line">{pages[n].line}</p>
      </div>
    {/key}
  </div>
  <div class="dots" role="img" aria-label="Page {n + 1} of {pages.length}">
    {#each pages as p, i (p.id)}<i class:on={i === n}></i>{/each}
  </div>
  <button class="btn" onclick={next}>{n === pages.length - 1 ? 'Continue' : 'Next'}</button>
</div>

<style>
  .tour {
    flex: 1;
    display: flex;
    flex-direction: column;
    width: 100%;
    min-height: 0;
  }
  .skip {
    align-self: flex-end;
    color: var(--mut);
    padding: 10px 0;
  }
  .stage {
    flex: 1;
    display: grid;
  }
  /* In a window the whole page sits in its middle. */
  @media (min-width: 700px) and (min-height: 700px) {
    .tour {
      justify-content: center;
    }
    .stage {
      flex: none;
    }
  }
  /* Pages lie on top of each other while one leaves and the next arrives. */
  .leaf {
    grid-area: 1 / 1;
    display: grid;
    align-content: end;
    min-width: 0;
  }
  .art {
    justify-self: stretch;
    display: grid;
    align-content: end;
    justify-items: center;
    height: min(380px, 48dvh);
    overflow: hidden;
    margin-bottom: 28px;
  }
  .art :global(> *) {
    justify-self: stretch;
  }
  /* A phone on its side: less room, so a smaller picture. */
  @media (max-height: 560px) {
    .art {
      height: auto;
      margin-bottom: 8px;
    }
    .art .kept {
      zoom: 0.7;
    }
    .art .bubble {
      margin-bottom: 0;
      padding: 6px 14px;
      font-size: 15px;
    }
    .line {
      min-height: 0;
    }
    .dots {
      margin: 8px 0;
    }
  }
  .art :global(> div:not(.kept)) {
    margin-left: -24px;
    width: calc(100% + 48px);
  }
  .art .bubble {
    justify-self: end;
    background: #f1efeb;
    color: #0b0b0b;
    border-radius: 24px 24px 7px 24px;
    padding: 12px 18px;
    font-size: 17px;
    font-weight: 550;
    margin-bottom: 14px;
  }
  .kept {
    text-align: left;
    align-self: center;
  }
  .kept .lit {
    font-size: 21px;
    line-height: 1.55;
  }
  .kept small {
    display: block;
    color: var(--mut);
    margin: 6px 0 22px;
  }
  .under {
    text-decoration: underline;
    text-decoration-color: var(--acc);
    text-decoration-thickness: 3px;
    text-underline-offset: 5px;
  }
  .choice {
    display: flex;
    gap: 18px;
    color: var(--mut);
    margin-bottom: 14px;
  }
  .choice strong {
    color: var(--fg);
    font-weight: 600;
  }
  h3 {
    font-size: 24px;
    margin-bottom: 12px;
  }
  .kept .small {
    font-size: 16px;
  }
  h1 {
    font-size: 30px;
    margin: 0;
  }
  .line {
    color: #bdbab4;
    margin-top: 10px;
    min-height: 68px;
  }
  .dots {
    display: flex;
    gap: 6px;
    margin: 16px 0;
  }
  .dots i {
    width: 6px;
    height: 6px;
    border-radius: 3px;
    background: rgba(255, 255, 255, 0.25);
    transition: width 0.25s var(--ease-out), background 0.25s;
  }
  .dots i.on {
    width: 20px;
    background: #fff;
  }
  .tour > .btn {
    width: 100%;
  }
  /* In a window it is laid out like the greeting: the picture across, the words
     bottom left, the button bottom right. */
  @media (min-width: 760px) and (min-height: 561px) {
    .tour {
      display: grid;
      grid-template: 'skip skip' auto 'stage stage' 1fr 'dots next' auto / 1fr auto;
      column-gap: 24px;
      padding: 0 40px 28px;
      justify-content: stretch;
    }
    .skip {
      grid-area: skip;
      justify-self: end;
    }
    .stage {
      grid-area: stage;
    }
    .leaf {
      align-content: stretch;
      grid-template-rows: 1fr auto auto;
    }
    .art {
      height: auto;
      align-content: center;
    }
    .art .kept {
      justify-self: center;
      max-width: 620px;
    }
    .art .bubble {
      font-size: 21px;
      margin-bottom: 3vh;
    }
    h1 {
      font-size: clamp(38px, 4.4vw, 62px);
    }
    .line {
      font-size: 19px;
      min-height: 0;
      max-width: 640px;
    }
    .dots {
      grid-area: dots;
      align-self: center;
    }
    .tour > .btn {
      grid-area: next;
      width: auto;
      min-width: 200px;
    }
  }
</style>
