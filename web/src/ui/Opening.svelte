<script lang="ts">
  import { untrack } from 'svelte'
  // The greeting: a book reads, someone asks, the book answers. Four books in turn.
  // The desktop apps show it on their first start; a new server shows it before setup.
  import { Volume2, VolumeX } from '@lucide/svelte'
  import MovingLines from './MovingLines.svelte'
  import moby from '../assets/opening/moby.jpg'
  import pride from '../assets/opening/pride.jpg'
  import frank from '../assets/opening/frank.jpg'
  import alice from '../assets/opening/alice.jpg'
  import mobyRead from '../assets/opening/moby-read.mp3'
  import mobyAnswer from '../assets/opening/moby-answer.mp3'
  import prideRead from '../assets/opening/pride-read.mp3'
  import prideAnswer from '../assets/opening/pride-answer.mp3'
  import frankRead from '../assets/opening/frank-read.mp3'
  import frankAnswer from '../assets/opening/frank-answer.mp3'
  import aliceRead from '../assets/opening/alice-read.mp3'
  import aliceAnswer from '../assets/opening/alice-answer.mp3'

  let { onstart }: { onstart: () => void } = $props()

  const books = [
    { title: 'Moby-Dick', cover: moby, clips: [mobyRead, mobyAnswer], author: 'Herman Melville', pal: ['#032234', '#163c53', '#fe8a60', '#ffbe9e'],
      read: ['Call me Ishmael.', 'Some years ago,'], ask: 'Why does Ishmael go to sea?', answer: ['To shake off', 'a dark mood.'] },
    { title: 'Pride and Prejudice', cover: pride, clips: [prideRead, prideAnswer], author: 'Jane Austen', pal: ['#04261a', '#1f4a39', '#e3d8c4', '#dfd6c7'],
      read: ['It is a truth', 'universally known,'], ask: 'Is the first line serious?', answer: ['No, it’s', 'irony.'] },
    { title: 'Frankenstein', cover: frank, clips: [frankRead, frankAnswer], author: 'Mary Shelley', pal: ['#1e1f24', '#15161b', '#d4ee69', '#cfe387'],
      read: ['It was on a', 'dreary night'], ask: 'Is this a monster story?', answer: ['Not only. It is', 'about ambition.'] },
    { title: 'Alice’s Adventures in Wonderland', cover: alice, clips: [aliceRead, aliceAnswer], author: 'Lewis Carroll', pal: ['#0f212e', '#587990', '#a9d5f4', '#e64834'],
      read: ['Alice was', 'getting very tired'], ask: 'Is this only for children?', answer: ['No. Adults catch', 'more wordplay.'] },
  ]
  // Seconds: the page is read, the question appears, the answer comes, all fades.
  const steps = [4.6, 1.4, 4.8, 0.6]
  const still = matchMedia('(prefers-reduced-motion: reduce)').matches

  let n = $state(0)
  let step = $state(still ? 2 : 0)
  let width = $state(0)
  let height = $state(0)
  let book = $derived(books[n])
  let lines = $derived(step < 2 ? book.read : book.answer)
  let size = $derived(Math.round(Math.max(34, Math.min(150, width / 9.6, height / 6))))

  // Silent until asked. Then each book is read and answered aloud.
  let sound = $state(false)
  const voice = new Audio()
  const say = (clip: string) => {
    voice.src = clip
    voice.play().catch(() => {})
  }
  function hear() {
    sound = !sound
    if (sound) say(book.clips[step < 2 ? 0 : 1])
    else voice.pause()
  }
  $effect(() => {
    if (sound && (step === 0 || step === 2)) say(untrack(() => book.clips[step === 0 ? 0 : 1]))
  })
  $effect(() => () => voice.pause())

  $effect(() => {
    if (still) return
    const timer = setTimeout(() => {
      if (step === 3) n = (n + 1) % books.length
      step = (step + 1) % steps.length
    }, steps[step] * 1000)
    return () => clearTimeout(timer)
  })
</script>

<svelte:window bind:innerHeight={height} />

<div class="opening" bind:clientWidth={width}>
  <div class="top">
    {#key n}
      <div class="from" class:gone={step === 3}>
        <img src={book.cover} alt="" />
        <p><strong>{book.title}</strong><span>{book.author}</span></p>
      </div>
    {/key}
    <button class="sound" aria-label={sound ? 'Turn sound off' : 'Turn sound on'} aria-pressed={sound} onclick={hear}>
      {#if sound}<Volume2 size={22} />{:else}<VolumeX size={22} />{/if}
    </button>
  </div>
  <div class="scene" class:gone={step === 3}>
    <p class="ask" class:on={step === 1 || step === 2}>{book.ask}</p>
    <div class="art" class:dim={step === 1}>
      {#if width && height}<MovingLines {lines} pal={book.pal} {size} height={Math.round(size * 2.8)} />{/if}
    </div>
  </div>
  <div class="welcome">
    <div>
      <p class="name">Atrilo</p>
      <h1>Your books talk back.</h1>
      <p class="small">Listen to a chapter, ask about it, and keep what you want to find again.</p>
    </div>
    <button class="btn" onclick={onstart}>Get started</button>
  </div>
</div>

<style>
  .opening {
    --side: 24px;
    min-height: 100dvh;
    display: flex;
    flex-direction: column;
    padding: var(--top) 0 var(--bot);
    overflow: hidden;
    animation: in 0.6s both;
  }
  @keyframes in {
    from {
      opacity: 0;
    }
  }
  p,
  h1 {
    margin: 0;
  }
  .top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 8px var(--side) 0;
  }
  .from {
    display: flex;
    align-items: center;
    gap: 14px;
    min-width: 0;
    animation: in 0.6s both;
    transition: opacity 0.55s;
  }
  .from img {
    width: 36px;
    border-radius: 3px;
  }
  .from p {
    display: grid;
    line-height: 1.25;
    font-size: 17px;
  }
  .from span {
    font-size: 14px;
    color: #99968f;
  }
  .sound {
    margin-left: auto;
    padding: 10px;
    color: #d8d5cf;
  }
  .scene {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;
    min-height: 0;
    transition: opacity 0.55s;
  }
  .gone {
    opacity: 0;
  }
  .ask {
    align-self: flex-end;
    margin: 0 var(--side) 4vh;
    background: #f1efeb;
    color: #0b0b0b;
    border-radius: 30px 30px 8px 30px;
    padding: 15px 24px;
    font-size: clamp(18px, 1.7vw, 24px);
    font-weight: 550;
    opacity: 0;
    transform: translateY(24px);
    transition: opacity 0.45s, transform 0.7s cubic-bezier(0.2, 0.7, 0.2, 1);
  }
  .ask.on {
    opacity: 1;
    transform: none;
  }
  .art {
    transition: opacity 0.5s;
  }
  /* The words start where the title does. */
  .art :global(> div) {
    margin-left: calc(var(--side) - 24px);
  }
  .art.dim {
    opacity: 0.25;
  }
  .welcome {
    display: grid;
    gap: 22px;
    padding: 8px var(--side) 0;
  }
  .name {
    font: 800 56px/1 'Bricolage Grotesque Variable', Bricolage, sans-serif;
    letter-spacing: -0.035em;
    margin-bottom: 16px;
  }
  h1 {
    font: 700 24px/1.1 'Bricolage Grotesque Variable', Bricolage, sans-serif;
    letter-spacing: -0.02em;
  }
  .small {
    color: #bdbab4;
    font-size: 17px;
    margin-top: 10px;
    text-wrap: balance;
  }
  .welcome :global(.btn) {
    min-height: 56px;
  }
  /* In a window: the headline bottom left, the button beside it. */
  @media (min-width: 760px) {
    .opening {
      --side: 64px;
      padding-bottom: 52px;
    }
    .welcome {
      grid-template-columns: 1fr auto;
      align-items: end;
    }
    .name {
      display: none;
    }
    h1 {
      font-size: clamp(40px, 4.7vw, 68px);
      line-height: 1;
      letter-spacing: -0.035em;
    }
    .small {
      font-size: 19px;
      margin-top: 18px;
    }
    .welcome :global(.btn) {
      padding: 0 38px;
      font-size: 18px;
    }
  }
</style>
