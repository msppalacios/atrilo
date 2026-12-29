<script lang="ts">
  // The greeting: a book reads, someone asks, the book answers. Four books in turn.
  // The desktop apps show it on their first start; a new server shows it before setup.
  import MovingLines from './MovingLines.svelte'

  let { onstart }: { onstart: () => void } = $props()

  const books = [
    { title: 'Moby-Dick', author: 'Herman Melville', pal: ['#032234', '#163c53', '#fe8a60', '#ffbe9e'],
      read: ['Call me Ishmael.', 'Some years ago,'], ask: 'Why does Ishmael go to sea?', answer: ['To shake off', 'a dark mood.'] },
    { title: 'Pride and Prejudice', author: 'Jane Austen', pal: ['#04261a', '#1f4a39', '#e3d8c4', '#dfd6c7'],
      read: ['It is a truth', 'universally known,'], ask: 'Is the first line serious?', answer: ['No, it’s', 'irony.'] },
    { title: 'Frankenstein', author: 'Mary Shelley', pal: ['#1e1f24', '#15161b', '#d4ee69', '#cfe387'],
      read: ['It was on a', 'dreary night'], ask: 'Is this a monster story?', answer: ['Not only. It is', 'about ambition.'] },
    { title: 'Alice’s Adventures in Wonderland', author: 'Lewis Carroll', pal: ['#0f212e', '#587990', '#a9d5f4', '#e64834'],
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
  let size = $derived(Math.round(Math.max(30, Math.min(108, width / 11, height / 12))))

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
  <div class="scene" class:gone={step === 3}>
    {#key n}
      <p class="from"><strong>{book.title}</strong><span>{book.author}</span></p>
    {/key}
    <p class="ask" class:on={step === 1 || step === 2}>{book.ask}</p>
    <div class="art" class:dim={step === 1}>
      {#if width && height}<MovingLines {lines} pal={book.pal} {size} height={Math.round(size * 3.3)} centered />{/if}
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
    min-height: 100dvh;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: var(--top) 0 var(--top);
    overflow: hidden;
    text-align: center;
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
  .scene {
    align-self: stretch;
    display: grid;
    justify-items: center;
    transition: opacity 0.55s;
  }
  .gone {
    opacity: 0;
  }
  .from {
    display: grid;
    padding: 0 24px;
    font-size: 16px;
    animation: in 0.6s both;
  }
  .from span {
    font-size: 13px;
    color: #99968f;
  }
  .ask {
    margin: 22px 24px 0;
    background: #f1efeb;
    color: #0b0b0b;
    border-radius: 24px 24px 7px 24px;
    padding: 13px 19px;
    font-size: 19px;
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
    justify-self: stretch;
    transition: opacity 0.5s;
  }
  .art.dim {
    opacity: 0.25;
  }
  .welcome {
    display: grid;
    justify-items: center;
    gap: 22px;
    padding: 8px 24px 0;
  }
  .name {
    font: 800 30px/1 'Bricolage Grotesque Variable', Bricolage, sans-serif;
    letter-spacing: -0.035em;
    color: #99968f;
    margin-bottom: 14px;
  }
  h1 {
    font: 700 clamp(34px, 5vw, 60px) / 1.02 'Bricolage Grotesque Variable', Bricolage, sans-serif;
    letter-spacing: -0.035em;
    text-wrap: balance;
  }
  .small {
    color: #bdbab4;
    font-size: 17px;
    margin: 14px auto 0;
    max-width: 520px;
    text-wrap: balance;
  }
  .welcome :global(.btn) {
    min-width: 240px;
  }
</style>
