<script lang="ts">
  // What Atrilo does, told as one short story on the first visit. It plays by
  // itself; the dots lead to any part of it.
  import { Volume2, VolumeX } from '@lucide/svelte'
  import { untrack } from 'svelte'
  import moby from '../assets/opening/moby.jpg'
  import answer from '../assets/opening/moby-answer.mp3'
  import read from '../assets/opening/moby-read.mp3'
  import { ANSWERS, END, PAGES, READS, story } from '../lib/story'

  let { done }: { done: () => void } = $props()

  const still = matchMedia('(prefers-reduced-motion: reduce)').matches
  // With motion off, each page is one picture: the moment that shows it best.
  const POSES = [6, 18.9, 27, END]

  let root: HTMLElement
  let room = $state<HTMLElement>()!
  let width = $state(0)
  let height = $state(0)
  let small = $derived(width > 0 && width < 900)
  let measured = $derived(width > 0 && height > 0)
  let page = $state(0)
  let at = 0
  let jump: (to: number) => void = () => {}

  // Silent until asked. Then the page is read and the question answered aloud.
  let sound = $state(false)
  const voices = [{ from: READS, to: PAGES[1].at + 0.7, audio: new Audio(read) }, { from: ANSWERS, to: 19, audio: new Audio(answer) }]
  function speak() {
    for (const v of voices) {
      const on = sound && !still && at >= v.from && at < v.to && at - v.from < (v.audio.duration || 6)
      if (on && v.audio.paused && !v.audio.ended) {
        v.audio.currentTime = at - v.from
        v.audio.play().catch(() => {})
      } else if (!on && !v.audio.paused) v.audio.pause()
    }
  }
  $effect(() => () => voices.forEach((v) => v.audio.pause()))

  $effect(() => {
    // Set up once for each layout. A new window size only refits it.
    const m = small
    if (!measured) return
    let gone = false
    let frame = 0
    let last = performance.now()
    let watch = 0
    const wake = () => tick(performance.now())
    untrack(async () => {
      await Promise.all(["400 20px 'Literata Variable'", "700 40px 'Bricolage Grotesque Variable'", "400 16px 'Inter Variable'"].map((f) => document.fonts.load(f))).catch(() => {})
      if (gone) return
      const { render, fit } = story(root, m)
      const draw = () => {
        page = PAGES.findLastIndex((p) => p.at <= at)
        render(at)
      }
      const size = new ResizeObserver(() => {
        fit(room.clientWidth, room.clientHeight)
        draw()
      })
      size.observe(room)
      stop = () => size.disconnect()
      jump = (to) => {
        at = still ? POSES[to] : PAGES[to].at
        for (const v of voices) v.audio.load()
        draw()
      }
      step = (now) => {
        // Time passes only while it is watched: a return from another desktop
        // or app goes on from where it was.
        at = Math.min(END, at + Math.min(0.25, (now - last) / 1000))
        last = now
        draw()
        speak()
      }
      if (still) return jump(0)
      wake()
      // A window that was covered can be left without its next frame. Ask again.
      watch = window.setInterval(() => document.visibilityState === 'visible' && performance.now() - last > 400 && wake(), 500)
    })
    let step = (_: number) => {}
    let stop = () => {}
    function tick(now: number) {
      cancelAnimationFrame(frame)
      if (gone) return
      frame = requestAnimationFrame(tick)
      step(now)
    }
    if (!still) document.addEventListener('visibilitychange', wake)
    return () => {
      gone = true
      cancelAnimationFrame(frame)
      clearInterval(watch)
      document.removeEventListener('visibilitychange', wake)
      stop()
    }
  })

  const next = () => (page === PAGES.length - 1 ? done() : jump(page + 1))
  function key(e: KeyboardEvent) {
    if (e.key === 'ArrowRight' && page < PAGES.length - 1) jump(page + 1)
    else if (e.key === 'ArrowLeft' && page > 0) jump(page - 1)
  }
  let from = 0
  function lift(e: PointerEvent) {
    const moved = e.clientX - from
    if (e.pointerType === 'mouse' || Math.abs(moved) < 50) return
    if (moved < 0 && page < PAGES.length - 1) jump(page + 1)
    else if (moved > 0 && page > 0) jump(page - 1)
  }
</script>

<svelte:window onkeydown={key} />

<div class="story" class:m={small} bind:this={root} bind:clientWidth={width} bind:clientHeight={height} onpointerdown={(e) => (from = e.clientX)} onpointerup={lift} role="presentation">
  {#key small}
  <div class="room" bind:this={room} aria-hidden="true">
  <div class="s-stage">
   <div class="s-app abs">
    <div class="s-page abs">
     <div class="s-head abs"></div><div class="s-tools abs"></div>
     <div class="s-col lit"></div>
     <div class="s-dock abs"><span class="bar"><i></i></span><p><span>0:00</span><span>Loomings</span><span>1:01</span></p><div><svg viewBox="0 0 24 24"><path d="M20.985 12.486a9 9 0 1 1-9.473-9.472c.405-.022.617.46.402.803a6 6 0 0 0 8.268 8.268c.344-.215.825-.004.803.401" /></svg><svg class="hop" viewBox="0 0 24 24"><path d="M3 12a9 9 0 1 0 9-9 9.750 9.750 0 0 0-6.740 2.740L3 8M3 3v5h5" /></svg><span class="main"></span><svg class="hop" viewBox="0 0 24 24"><path d="M21 12a9 9 0 1 1-9-9c2.520 0 4.930 1 6.740 2.740L21 8M21 3v5h-5" /></svg><b>1×</b></div></div>
    </div>
    <div class="s-chat abs">
     <div class="who"><img src={moby} alt=""><div><strong>Moby-Dick</strong><span>Answering from chapter 1</span></div></div>
     <div class="s-me abs">Why does Ishmael go to sea?</div>
     <div class="s-ans abs lit"></div>
     <div class="s-acts abs"><svg class="s-quote" viewBox="0 0 24 24"><path d="M17 6H3M21 12H8M21 18H8M3 12v6" style="display:none" /><path d="M5 7h4v5c0 3-1.500 4.500-4 5M5 7v5h4M15 7h4v5c0 3-1.500 4.500-4 5M15 7v5h4" /></svg><svg viewBox="0 0 24 24"><rect x="9" y="9" width="12" height="12" rx="2" /><path d="M5 15H4a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v1" /></svg></div>
     <div class="s-composer abs gl"><span class="rnd" style="background:rgba(255,255,255,.085)"><svg viewBox="0 0 24 24"><path d="m21 11-9 9a6 6 0 0 1-8.500-8.500l9-9a4 4 0 0 1 5.700 5.700l-9 9a2 2 0 0 1-2.800-2.800l8.300-8.300" /></svg></span><span class="s-typed"></span><span class="s-send rnd" style="background:#f1efeb;color:#000"><svg viewBox="0 0 24 24"><path d="M12 19V5M5 12l7-7 7 7" /></svg></span></div>
    </div>
    <div class="s-kept abs"><div class="s-in"><div class="s-whose"><img src={moby} alt=""><div><h1 class="disp">Moby-Dick</h1><p>1 highlight, 1 echo</p></div></div>
      <div class="s-k1 item"><svg viewBox="0 0 24 24"><path d="M5 7h4v5c0 3-1.500 4.500-4 5M5 7v5h4M15 7h4v5c0 3-1.500 4.500-4 5M15 7v5h4" /></svg><div class="t lit"></div></div>
      <div class="s-k2 item"><svg class="hi" viewBox="0 0 24 24"><path d="m9 11-6 6v3h9l3-3M22 12l-4.600 4.600a2 2 0 0 1-2.800 0l-5.200-5.200a2 2 0 0 1 0-2.800L14 4" /></svg><div class="t lit">driving off the spleen</div></div></div></div>
    <div class="s-short abs"><div class="s-shead abs"></div><canvas class="s-weave"></canvas><canvas class="s-words"></canvas><div class="s-long lit"></div><div class="s-brief lit"></div></div>
    <div class="s-toast abs gl">Kept as an Echo<b>Add a note</b></div>
    <div class="s-pop abs"></div>
    <div class="s-tap abs"></div>
   </div>
   <canvas class="s-big"></canvas><canvas class="s-sharp"></canvas>
  </div>
  </div>
  {/key}
  <div class="top">
    <button aria-label={sound ? 'Turn sound off' : 'Turn sound on'} onclick={() => (sound = !sound)}>{#if sound}<Volume2 size={20} />{:else}<VolumeX size={20} />{/if}</button>
    <button onclick={done}>Skip</button>
  </div>
  <div class="s-cap" aria-live="polite">
    <h1 class="disp">{PAGES[page].title}</h1>
    <p>{PAGES[page].line}</p>
  </div>
  <div class="s-dots">
    {#each PAGES as p, i (p.at)}<button aria-label="Page {i + 1} of {PAGES.length}: {p.title}" aria-current={i === page ? 'step' : undefined} onclick={() => jump(i)}><i class:on={i === page}><b></b></i></button>{/each}
  </div>
  <button class="next btn" onclick={next}>{page === PAGES.length - 1 ? 'Continue' : 'Next'}</button>
</div>

<style>
  .story {
    position: fixed;
    inset: 0;
    z-index: 3;
    overflow: hidden;
    background: #000;
    color: #f1efeb;
    touch-action: pan-y;
  }
  .room {
    position: absolute;
    inset: 0 0 188px;
    overflow: hidden;
    mask-image: linear-gradient(#000 94%, transparent);
  }
  .m .room {
    inset: calc(var(--top) - 14px) 0 calc(var(--bot) + 220px);
    mask-image: linear-gradient(#000 98%, transparent);
  }
  .s-stage {
    position: absolute;
    left: 0;
    top: 0;
    transform-origin: 0 0;
    overflow: hidden;
    pointer-events: none;
    font-size: 16px;
    line-height: 1.4;
  }
  .top {
    position: absolute;
    right: 28px;
    top: calc(var(--top) - 2px);
    display: flex;
    color: #99968f;
  }
  .m .top {
    right: 8px;
    top: calc(var(--top) - 12px);
  }
  :global(:is(.desktop-app, [data-first])) .m .top {
    top: var(--top);
  }
  /* Nothing of the story stands where an iPhone's home screen blurs. */
  @media (display-mode: standalone) {
    @supports (-webkit-touch-callout: none) {
      .m .room {
        top: var(--top);
      }
      .m .top {
        top: var(--top);
      }
    }
  }
  .top button {
    min-width: 44px;
    height: 44px;
    padding: 0 12px;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .s-cap {
    position: absolute;
    left: 40px;
    bottom: 66px;
    right: 300px;
  }
  .s-cap h1 {
    font-size: 54px;
    line-height: 1.02;
  }
  .s-cap p {
    color: #bdbab4;
    font-size: 19px;
    margin-top: 10px;
  }
  .s-dots {
    position: absolute;
    left: 36px;
    bottom: 14px;
    display: flex;
  }
  .s-dots button {
    padding: 18px 4px;
  }
  .s-dots i {
    display: block;
    width: 8px;
    height: 8px;
    border-radius: 4px;
    background: rgba(255, 255, 255, 0.25);
    overflow: hidden;
    transition: width 0.3s var(--ease-out);
  }
  .s-dots i.on {
    width: 34px;
  }
  .s-dots b {
    display: block;
    height: 8px;
    width: 0;
  }
  .s-dots .on b {
    background: #fff;
  }
  .next {
    position: absolute;
    right: 40px;
    bottom: 30px;
    min-width: 200px;
  }
  .m .s-cap {
    left: 24px;
    right: 24px;
    bottom: calc(var(--bot) + 114px);
  }
  .m .s-cap h1 {
    font-size: 34px;
  }
  .m .s-cap p {
    font-size: 15.5px;
  }
  .m .s-dots {
    left: 20px;
    bottom: calc(var(--bot) + 66px);
  }
  .m .next {
    left: 24px;
    right: 24px;
    bottom: calc(var(--bot) + 8px);
  }
  :global(.story .s-stage canvas) {
    position: absolute;
    inset: auto;
    display: block;
  }
  :global(.story .s-app) {
    position: absolute;
    left: 0;
    top: 0;
    transform-origin: 0 0;
    width: 1280px;
    height: 700px;
  }
  :global(.story .abs) {
    position: absolute;
  }
  :global(.story .gl) {
    background: rgba(28,28,30,.9);
    box-shadow: inset 0 0 0 1px rgba(255,255,255,.1),inset 0 1px 0 rgba(255,255,255,.16),0 18px 40px -14px rgba(0,0,0,.7);
  }
  :global(.story .rnd) {
    width: 44px;
    height: 44px;
    border-radius: 22px;
    display: flex;
    align-items: center;
    justify-content: center;
    flex: none;
  }
  :global(.story svg) {
    fill: none;
    stroke: currentColor;
    stroke-width: 2;
    stroke-linecap: round;
    stroke-linejoin: round;
    width: 20px;
    height: 20px;
  }
  :global(.story .s-page) {
    left: 0;
    top: 0;
    height: 700px;
    overflow: hidden;
  }
  :global(.story .s-col) {
    isolation: isolate;
    position: absolute;
    top: 92px;
    width: 612px;
    font-size: 20px;
    line-height: 32px;
  }
  :global(.story .s-col h1) {
    font-size: 36px;
    line-height: 1.05;
    margin-bottom: 18px;
  }
  :global(.story .s-col p) {
    margin-bottom: 14px;
  }
  :global(.story .w) {
    transition: none;
    border-radius: 6px;
  }
  :global(.story .later) {
    opacity: .45;
  }
  :global(.story .u) {
    text-decoration: underline;
    text-decoration-color: #ffcf6b;
    text-decoration-thickness: 3px;
    text-underline-offset: 5px;
    text-decoration-skip-ink: none;
  }
  :global(.story .sel) {
    background: rgba(255,255,255,.22);
  }
  :global(.story .s-head) {
    left: 16px;
    top: 14px;
    display: flex;
    align-items: center;
    gap: 8px;
    font-weight: 600;
    font-size: 15px;
  }
  :global(.story .s-head b) {
    position: absolute;
    left: 50%;
    translate: -50%;
    font-weight: 600;
  }
  :global(.story .s-tools) {
    top: 14px;
    display: flex;
    gap: 8px;
  }
  :global(.story .s-dock) {
    width: 440px;
    top: 580px;
    color: #f1efeb;
  }
  /* The page fades out under it. */
  :global(.story .s-dock:before) {
    content: '';
    position: absolute;
    inset: -56px -24px -240px;
    background: linear-gradient(transparent, #000 50px);
  }
  :global(.story .s-dock > *) {
    position: relative;
  }
  :global(.story .s-dock .bar) {
    display: block;
    height: 4px;
    border-radius: 2px;
    background: rgba(255,255,255,.16);
    position: relative;
  }
  :global(.story .s-dock .bar i) {
    position: absolute;
    left: 0;
    top: 0;
    height: 4px;
    border-radius: 2px;
    background: #f1efeb;
  }
  :global(.story .s-dock p) {
    display: flex;
    justify-content: space-between;
    margin: 9px 0 0;
    font-size: 13px;
    color: #99968f;
  }
  :global(.story .s-dock div) {
    display: flex;
    align-items: center;
    justify-content: space-between;
    max-width: 360px;
    margin: 6px auto 0;
  }
  :global(.story .s-dock .hop) {
    width: 30px;
    height: 30px;
    stroke-width: 1.6;
  }
  :global(.story .s-dock b) {
    font-weight: 600;
  }
  :global(.story .s-dock .main) {
    width: 56px;
    height: 56px;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  :global(.story .s-dock .main svg) {
    width: 38px;
    height: 38px;
  }
  :global(.story .s-chat) {
    top: 0;
    width: 420px;
    height: 700px;
    border-left: 1px solid rgba(255,255,255,.1);
    background: #000;
  }
  :global(.story .who) {
    display: flex;
    gap: 14px;
    align-items: center;
    margin: 0 24px;
    padding: 80px 0 18px;
    border-bottom: 1px solid rgba(255,255,255,.1);
  }
  :global(.story .who img) {
    width: 38px;
    border-radius: 3px;
  }
  :global(.story .who strong) {
    display: block;
    font-weight: 500;
  }
  :global(.story .who span) {
    font-size: 14px;
    color: #99968f;
  }
  :global(.story .s-me) {
    right: 24px;
    top: 188px;
    background: #1b1b1d;
    border-radius: 22px 22px 7px 22px;
    padding: 12px 17px;
    white-space: nowrap;
  }
  :global(.story .s-ans) {
    left: 24px;
    top: 258px;
    width: 372px;
    font-size: 20px;
    line-height: 32px;
  }
  :global(.story .s-acts) {
    left: 24px;
    display: flex;
    gap: 20px;
    color: #bdbab4;
  }
  :global(.story .s-composer) {
    left: 16px;
    right: 16px;
    bottom: 20px;
    border-radius: 32px;
    padding: 10px;
    display: flex;
    align-items: center;
    gap: 10px;
  }
  :global(.story .s-typed) {
    flex: 1;
    white-space: nowrap;
    overflow: hidden;
  }
  :global(.story .s-toast) {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 6px 6px 6px 20px;
    border-radius: 26px;
    font-size: 15px;
    white-space: nowrap;
  }
  :global(.story .s-toast b) {
    font-weight: 500;
    background: rgba(255,255,255,.12);
    height: 40px;
    display: flex;
    align-items: center;
    padding: 0 16px;
    border-radius: 20px;
  }
  :global(.story .s-pop) {
    width: 232px;
    padding: 6px;
    border-radius: 20px;
    background: #262629;
    box-shadow: inset 0 0 0 1px rgba(255,255,255,.12), 0 18px 36px rgba(0,0,0,.6);
  }
  :global(.story .s-pop p) {
    display: flex;
    justify-content: space-around;
    align-items: center;
    height: 48px;
    margin: 0;
  }
  :global(.story .s-pop i) {
    width: 26px;
    height: 26px;
    border-radius: 13px;
  }
  :global(.story .s-pop div) {
    height: 46px;
    padding: 0 14px;
    display: flex;
    align-items: center;
    gap: 13px;
    font-size: 16px;
  }
  :global(.story .s-kept) {
    inset: 0;
    background: #000;
  }
  :global(.story .s-in) {
    position: absolute;
    top: 100px;
  }
  :global(.story .s-whose) {
    display: flex;
    align-items: center;
    gap: 20px;
    margin-bottom: 22px;
  }
  :global(.story .s-whose img) {
    width: 64px;
    border-radius: 4px;
  }
  :global(.story .s-whose h1) {
    font-size: 32px;
  }
  :global(.story .s-whose p) {
    margin-top: 6px;
    font-size: 14px;
    color: #99968f;
  }
  :global(.story .item) {
    display: flex;
    gap: 16px;
    padding: 14px 0;
  }
  :global(.story .item svg) {
    flex: none;
    width: 18px;
    height: 34px;
    color: #99968f;
  }
  :global(.story .item .hi) {
    color: #ffcf6b;
  }
  :global(.story .item .t) {
    font-size: 20px;
    line-height: 34px;
  }
  :global(.story .s-short) {
    inset: 0;
    background: #000;
  }
  :global(.story .len) {
    display: flex;
    gap: 20px;
    font-size: 15px;
    margin-bottom: 18px;
  }
  :global(.story .len span) {
    opacity: .55;
  }
  :global(.story .len span.on) {
    opacity: 1;
    font-weight: 600;
  }
  :global(.story .s-long), :global(.story .s-brief) {
    position: absolute;
    transform-origin: 0 0;
    font-size: 20px;
    line-height: 32px;
  }
  :global(.story .s-long p), :global(.story .s-brief p) {
    margin-bottom: 14px;
  }
  :global(.story .note) {
    font: 14.5px 'Inter Variable', Inter, sans-serif;
    color: #99968f;
  }
  :global(.story.m .s-brief) {
    font-size: 17.5px;
    line-height: 27px;
  }
  :global(.story .s-short) {
    width: 100%;
    height: 100%;
  }
  :global(.story .s-words), :global(.story .s-weave) {
    position: absolute;
    left: 0;
    top: 0;
    mix-blend-mode: screen;
  }
  :global(.story canvas) {
    position: absolute;
    display: block;
  }
  :global(.story .s-big) {
    left: 0;
    top: 0;
    transform-origin: 0 0;
  }
  :global(.story .s-sharp) {
    left: 0;
    mix-blend-mode: screen;
  }
  :global(.story .s-tap) {
    width: 66px;
    height: 66px;
    margin: -33px;
    border-radius: 33px;
    background: rgba(140,140,140,.3);
    box-shadow: inset 0 0 0 2px rgba(255,255,255,.85),0 0 0 2px rgba(0,0,0,.5);
    pointer-events: none;
  }
  :global(.story.m .s-app) {
    width: 390px;
    height: 570px;
  }
  :global(.story.m .s-short) {
    height: 620px;
    top: -44px;
  }
  :global(.story.m .s-page) {
    height: 570px;
  }
  :global(.story.m .s-col) {
    top: 84px;
    width: 342px;
    font-size: 19px;
    line-height: 31px;
  }
  :global(.story.m .s-col h1) {
    font-size: 32px;
  }
  :global(.story.m .s-dock) {
    width: 342px;
    top: 452px;
  }
  :global(.story.m .s-chat) {
    width: 390px;
    height: 570px;
    border: 0;
  }
  :global(.story.m .who) {
    margin: 0 20px;
    padding-top: 76px;
  }
  :global(.story.m .s-me) {
    right: 20px;
    top: 176px;
  }
  :global(.story.m .s-ans) {
    left: 20px;
    top: 246px;
    width: 350px;
  }
  :global(.story.m .s-composer) {
    bottom: 16px;
  }
</style>
