<script lang="ts">
  import { copy as copyText } from '../lib/copy'
  import { ArrowUp, Check, Copy, Paperclip, Quote } from '@lucide/svelte'
  import { tick } from 'svelte'
  import { calm, keepInto, MOVE, wordsIn } from '../lib/motion'
  import { get, patch, post, stream } from '../lib/api'
  import { go } from '../lib/router.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import type { FullBook, Kept, Message, Service } from '../lib/types'
  import Cover from './Cover.svelte'
  import Sheet from './Sheet.svelte'

  let { book, kept, changed, draft = { text: '' }, inset = false }: { book: FullBook; kept: Kept[]; changed: () => void; draft?: { text: string }; inset?: boolean } = $props()

  let messages = $state<Message[]>([])
  let question = $state('')
  let field = $state<HTMLInputElement>()
  // Words sent over from the page, also while the chat is already open.
  $effect(() => {
    if (!draft.text) return
    question = draft.text
    tick().then(() => field?.focus({ preventScroll: true }))
  })
  let answer = $state('')
  let asking = $state(false)
  let ready = $state<boolean | null>(null)
  let attaching = $state(false)
  let attached = $state<Kept[]>([])
  let echoed = $state<number[]>([])
  let end: HTMLDivElement
  let abort: AbortController | null = null

  get<Message[]>(`/books/${book.id}/messages`).then((m) => {
    messages = m
    scroll(false)
  }).catch(oops)
  get<{ services: { chat?: Service } }>('/services').then((s) => (ready = !!s.services.chat)).catch(oops)
  $effect(() => () => abort?.abort())

  let chapter = $derived(book.chapters.findLast((c) => c.first <= book.position) ?? book.chapters[0])
  let here = $derived(chapter ? `Chapter ${chapter.n + 1}` : '')
  let mine = $derived(kept.filter((k) => k.book === book.id))

  // The book is read through for finding pages by meaning, once, when someone is
  // about to ask.
  let studied = false
  function study() {
    if (studied) return
    studied = true
    post(`/books/${book.id}/study`).catch(() => {})
  }

  async function scroll(smooth = true) {
    await tick()
    // Down only: a panel still on its way in would be pulled sideways into view.
    if (!end) return
    let box = end.parentElement
    while (box && !/auto|scroll/.test(getComputedStyle(box).overflowY)) box = box.parentElement
    box ??= document.documentElement
    box.scrollTo({ top: box.scrollHeight, behavior: smooth ? 'smooth' : 'auto' })
  }

  async function ask(e?: Event) {
    e?.preventDefault()
    const q = question.trim()
    if (!q || asking) return
    asking = true
    question = ''
    answer = ''
    const extra = attached
    attached = []
    const typed = field?.getBoundingClientRect()
    fresh = messages.push({ id: 0, role: 'user', content: q }) - 1
    sent(typed)
    scroll()
    let failed = ''
    let id = 0
    abort = new AbortController()
    try {
      await stream(
        `/books/${book.id}/chat`,
        { question: q, underlines: extra.filter((k) => k.kind === 'underline').map((k) => k.id), echoes: extra.filter((k) => k.kind === 'echo').map((k) => k.id) },
        (event, data) => {
          if (event === 'piece') answer += data
          else if (event === 'done') id = data.id
          else if (event === 'failed') failed = data
        },
        abort.signal,
      )
    } catch (e) {
      failed = (e as Error).message
    }
    // The last words are let in before the answer takes its place.
    while (shown < words.length) await new Promise((r) => setTimeout(r, 40))
    if (answer) await new Promise((r) => setTimeout(r, 420))
    if (answer) settled = messages.push({ id, role: 'assistant', content: answer }) - 1
    else {
      messages.pop()
      question = q
      attached = extra
    }
    if (failed) oops(new Error(failed))
    answer = ''
    asking = false
    scroll()
  }

  // An answer is let in at the pace of a voice, however unevenly it arrives.
  let fresh = $state(-1)
  let settled = $state(-1)
  let shown = $state(0)
  let words = $derived(answer.match(/\S+\s*/g) ?? [])
  $effect(() => {
    if (!asking) return void (shown = 0)
    const beat = setInterval(() => {
      if (shown < words.length) {
        shown += words.length - shown > 30 ? 2 : 1
        scroll(false)
      }
    }, 46)
    return () => clearInterval(beat)
  })

  // What was typed leaves the field and becomes the question above it.
  async function sent(from?: DOMRect) {
    await tick()
    const bubble = document.querySelector<HTMLElement>('.me.sent')
    if (!bubble || !from || calm()) return
    await new Promise(requestAnimationFrame)
    const to = bubble.getBoundingClientRect()
    bubble.animate({ transform: [`translate(${from.left - 17 - to.left}px,${from.top + from.height / 2 - to.top - to.height / 2}px)`, 'none'], backgroundColor: ['rgba(27,27,29,0)', '#1b1b1d'] }, { duration: 560, easing: MOVE })
  }

  async function echo(m: Message) {
    try {
      const made = await post<{ id: number }>('/echoes', { message: m.id })
      echoed.push(m.id)
      // The same ink that says it was kept offers to write beside it.
      say('Kept as an Echo', 6000, { label: 'Add a note', run: () => ((note = ''), (noting = made.id)) })
      changed()
      const line = [...document.querySelectorAll<HTMLElement>('.answer')].find((a) => a.textContent === m.content)
      if (line) keepInto(wordsIn([line]), document.querySelector<HTMLElement>('header [data-kept]'))
    } catch (e) {
      oops(e)
    }
  }

  let noting = $state(0)
  let note = $state('')
  async function saveNote() {
    try {
      await patch(`/echoes/${noting}`, { note })
      noting = 0
      changed()
    } catch (e) {
      oops(e)
    }
  }

  async function copy(text: string) {
    say((await copyText(text)) ? 'Copied' : 'Could not copy.')
  }

  const flip = (k: Kept) => (attached = attached.includes(k) ? attached.filter((a) => a !== k) : [...attached, k])
</script>

<div class="chat">
  <div class="who">
    <Cover {book} width={38} />
    <div><strong>{book.title}</strong><span class="mut">Answering from {here.toLowerCase()}</span></div>
  </div>

  {#each messages as m, i (i)}
    {#if m.role === 'user'}
      <p class="me" class:sent={i === fresh} class:in={i !== fresh}>{m.content}</p>
    {:else}
      <div class:in={i !== settled}>
        <p class="lit answer">{m.content}</p>
        <div class="acts" class:late={i === settled}>
          <button aria-label="Keep this answer" class:kept={echoed.includes(m.id)} onclick={() => echo(m)} disabled={!m.id}><Quote size={20} /></button>
          <button aria-label="Copy" onclick={() => copy(m.content)}><Copy size={19} /></button>
        </div>
      </div>
    {/if}
  {/each}
  {#if asking}<p class="lit answer">{#each words.slice(0, shown) as w, i (i)}<span class="said">{w}</span>{/each}{#if !shown}<i class="thinking" role="status" aria-label="Reading"></i>{/if}</p>{/if}

  {#if ready === false}
    <div class="need">
      <p>Chat needs a model. Free ones work.</p>
      <button class="btn s" onclick={() => go('/settings/models')}>Add a model</button>
    </div>
  {/if}
  <div bind:this={end} class="end"></div>
</div>

<form class="gl composer" class:inset onsubmit={ask}>
  {#if attached.length}
    <div class="chips">
      {#each attached as k (k.kind + k.id)}<button type="button" class="tag" onclick={() => flip(k)} aria-label="Remove {k.text}">{k.kind === 'echo' ? 'Echo' : 'Highlight'} ×</button>{/each}
    </div>
  {/if}
  <div class="line">
    <button type="button" class="rnd clip" aria-label="Attach something you kept" onclick={() => (attaching = true)}><Paperclip size={19} /></button>
    <input bind:this={field} bind:value={question} onfocus={study} placeholder="Ask about this book" aria-label="Ask about this book" maxlength="4000" enterkeyhint="send" />
    <button class="rnd send" aria-label="Send" disabled={asking || !question.trim() || ready === false}><ArrowUp size={22} /></button>
  </div>
</form>

{#if noting}
  <Sheet close={() => (noting = 0)} title="Note" kind="form">
    <label class="field"><span>Only you can see it</span><textarea bind:value={note} rows="3" maxlength="4000"></textarea></label>
    <button class="btn" style="width:100%;margin-top:16px" onclick={saveNote}>Save</button>
  </Sheet>
{/if}

{#if attaching}
  <Sheet close={() => (attaching = false)} title="Attach from Kept">
    {#each mine as k (k.kind + k.id)}
      <button class="row" onclick={() => flip(k)}>
        <span class="grow"><span class="lit two">{k.text}</span><small class="mut">{k.kind === 'echo' ? 'Echo' : 'Highlight'}</small></span>
        <span class="pick" class:on={attached.includes(k)}>{#if attached.includes(k)}<Check size={16} />{/if}</span>
      </button>
    {:else}
      <p class="empty">Highlight a line or keep an answer, and attach it here.</p>
    {/each}
  </Sheet>
{/if}

<style>
  /* Enough of each to know which it is. */
  .two {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    overflow: hidden;
  }
  .chat {
    display: flex;
    flex-direction: column;
    gap: 24px;
  }
  .who {
    display: flex;
    gap: 14px;
    align-items: center;
    padding-bottom: 18px;
    border-bottom: 1px solid var(--line);
  }
  .who strong {
    display: block;
    font-weight: 500;
  }
  .who span {
    font-size: var(--t-small);
  }
  .me {
    align-self: flex-end;
    max-width: 85%;
    background: var(--s2);
    border-radius: 22px 22px 7px 22px;
    padding: 12px 17px;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .answer {
    font-size: var(--t-head);
    line-height: 32px;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .said {
    animation: said 1.1s var(--ease-out) backwards;
  }
  @keyframes said {
    from {
      opacity: 0;
      color: var(--acc);
      text-shadow: 0 0 16px var(--acc);
    }
    35% {
      opacity: 1;
      color: #ffd9c7;
    }
  }
  /* A line of light while the book is looked through. */
  .thinking {
    display: inline-block;
    width: 132px;
    height: 3px;
    border-radius: 2px;
    vertical-align: middle;
    background: linear-gradient(90deg, transparent, var(--acc) 45%, #ffd9c7 55%, transparent) 0 0 / 200% 100%;
    animation: look 1.5s ease-in-out infinite alternate;
  }
  @keyframes look {
    from {
      background-position: 140% 0;
    }
    to {
      background-position: -40% 0;
    }
  }
  .late {
    animation: in 0.5s var(--ease-out) backwards;
  }
  .acts {
    display: flex;
    gap: 20px;
    margin-top: 14px;
    color: #bdbab4;
  }
  .acts .kept {
    color: var(--acc);
  }
  .need {
    display: grid;
    gap: 12px;
    justify-items: start;
    color: var(--mut);
  }
  .end {
    flex: none;
    height: calc(130px + var(--kb));
    margin-top: -24px;
  }
  .composer {
    position: fixed;
    left: 16px;
    right: 16px;
    bottom: var(--bot);
    max-width: 640px;
    margin: 0 auto;
    border-radius: 32px;
    padding: 10px;
    z-index: 6;
    touch-action: none;
    transition: bottom 0.25s var(--ease-out);
  }
  .composer.inset {
    position: sticky;
    left: auto;
    right: auto;
    bottom: 20px;
  }
  .chips {
    display: flex;
    gap: 6px;
    flex-wrap: wrap;
    padding: 2px 4px 10px;
  }
  .line {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .line input {
    flex: 1;
    min-width: 0;
  }
  .clip {
    background: var(--gl);
  }
  .send {
    background: var(--btn);
    color: var(--btnfg);
  }
  .row .grow {
    display: grid;
    gap: 4px;
  }
  .pick {
    width: 26px;
    height: 26px;
    border-radius: 13px;
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    box-shadow: inset 0 0 0 1.5px rgba(255, 255, 255, 0.3);
  }
  .pick.on {
    background: var(--fg);
    color: #000;
  }
</style>
