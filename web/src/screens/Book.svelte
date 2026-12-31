<script lang="ts">
  import { looks, spacing, spacings } from '../lib/looks'
  import { finish } from '../lib/finish'
  import { at as under } from '../lib/base'
  import { ALargeSmall, AudioLines, Bookmark, ChevronLeft, Ellipsis, Eraser, RotateCcw, List, MessageCircle, PanelRight, Quote, Share2, StickyNote, Sun, SunDim, Trash2, X } from '@lucide/svelte'
  import { tick, untrack } from 'svelte'
  import { fade } from 'svelte/transition'
  import { inks, lastMark } from '../lib/marks'
  import { del, get, patch, post, put } from '../lib/api'
  import { app, set, wants } from '../lib/app.svelte'
  import { goTo, play, player, prepare, restart, toggle, type Spot } from '../lib/player.svelte'
  import { back, go, route } from '../lib/router.svelte'
  import { read, take, untake } from '../lib/spent'
  import { aside, bothWays, calm, enter, glide, grow, ink, keepInto, leave, wordsAt } from '../lib/motion'
  import { oops, say } from '../lib/toast.svelte'
  import { sentence, wordAt, words } from '../lib/words'
  import type { Block, Bookmark as Mark, FullBook, Kept, Line, Person, Short } from '../lib/types'
  import Chat from '../ui/Chat.svelte'
  import KeptList from '../ui/KeptList.svelte'
  import Passage from '../ui/Passage.svelte'
  import Player from '../ui/Player.svelte'
  import Pick from '../ui/Pick.svelte'
  import ShareCard from '../ui/ShareCard.svelte'
  import Sheet from '../ui/Sheet.svelte'

  let { id, tab }: { id: number; tab: string } = $props()

  let book = $state<FullBook | null>(null)
  let blocks = $state<Block[]>([])
  let n = $state(-1) // chapter shown
  let at = $state(0) // block at the top of the page
  let kept = $state<Kept[]>([])
  let missing = $state(false)
  let sheet = $state<'' | 'look' | 'chapters' | 'more' | 'note' | 'who'>('')
  let cast = $state(false) // character voices are on for this book
  let speakers = $state<{ block: number; lines: Line[]; people: Person[] } | null>(null)
  // box is where on their line the choosing of the words ended, and their menu
  // opens; up, if they were drawn towards their start.
  type Selected = { block: number; line: number; text: string; box: { left: number; top: number; width: number; height: number }; up?: boolean; u?: number; tapped?: boolean }
  let selection = $state<Selected | null>(null)
  let note = $state('')
  let noteFor = $state(0)
  let draft = $state({ text: '' }) // a new object each time, so the same words can be asked twice
  let sharing = $state<Kept | null>(null)
  let short = $state(false) // the whole book is read in short
  let brief = $state<Short[] | null>(null) // this chapter in short
  let marks = $state<Mark[]>([])
  let view = $state({ first: 0, last: 0 }) // blocks on the screen
  let split = $state(untrack(() => tab === 'chat'))
  // What was kept opens beside the page, or over it on a phone, never in its place.
  let keeping = $state(false)
  let wide = $state(matchMedia('(min-width: 1100px)').matches)
  let article = $state<HTMLElement>()
  let dock = $state(0) // how high what plays the book stands

  const media = matchMedia('(min-width: 1100px)')
  $effect(() => {
    const change = () => (wide = media.matches)
    media.addEventListener('change', change)
    return () => media.removeEventListener('change', change)
  })

  const reloadKept = () => get<Kept[]>('/kept').then((k) => (kept = k)).catch(oops)

  async function load() {
    try {
      const b = await get<FullBook>(`/books/${id}`)
      // #120 is a block of the book, #s3002 a paragraph of a chapter in short.
      const sent = route.hash
      const kept = /^#s(\d+)$/.exec(sent)
      if (kept) b.short = !b.fiction
      short = !!b.short && wants.chat && app.settings.short !== 'no'
      b.short = short
      book = b
      if (kept && short) {
        await open(Math.floor(Number(kept[1]) / 1000), undefined, Number(kept[1]))
        arrived()
        goTo(b, at)
        return
      }
      const wanted = sent && !kept ? Number(sent.slice(1)) : b.position
      at = wanted
      prepare(b, wanted)
      await open((b.chapters.findLast((c) => c.first <= wanted) ?? b.chapters[0]).n, wanted)
      // Opening a book puts it first in the library.
      place(wanted)
      if (!sent) return
      arrived()
      goTo(b, wanted)
    } catch {
      missing = true
    }
  }
  untrack(load)
  // The place in the address is gone to once. Left there, coming back to the
  // book would go to it again.
  function arrived() {
    history.replaceState(history.state, '', location.pathname)
    route.hash = ''
  }
  // Sent to a place in this book from what was kept in it.
  let sentTo = route.hash
  $effect(() => {
    const to = route.hash
    if (to && to !== sentTo) untrack(load)
    sentTo = to
  })
  untrack(reloadKept)
  untrack(() => get<{ cast?: string }>(`/books/${id}/reading`).then((r) => (cast = r.cast === 'on')).catch(() => {}))

  async function who() {
    const s = selection
    if (!s) return
    try {
      const [lines, c] = await Promise.all([get<Line[]>(`/books/${id}/lines/${s.block}`), get<{ people: Person[] }>(`/books/${id}/cast`)])
      getSelection()?.removeAllRanges()
      selection = null
      if (!lines.length) return say('Nobody speaks in that paragraph')
      speakers = { block: s.block, lines, people: c.people }
      sheet = 'who'
    } catch (e) {
      oops(e)
    }
  }

  async function assign(line: Line, to: number) {
    await put(`/books/${id}/lines/${speakers!.block}`, { q: line.q, who: to }).catch(oops)
    line.who = to
    restart()
  }

  // Chapters in short already asked for, so each is asked for once.
  const briefs = new Map<number, Promise<Short[]>>()
  function inShort(chapter: number) {
    let b = briefs.get(chapter)
    if (!b) {
      b = post<{ blocks: Short[] }>(`/books/${id}/chapters/${chapter}/summary`).then((r) => r.blocks)
      b.catch(() => briefs.delete(chapter))
      briefs.set(chapter, b)
    }
    return b
  }

  // Shows a chapter at a block, or at a paragraph of it in short.
  async function open(chapter: number, block?: number, line?: number) {
    n = chapter
    brief = null
    selection = null
    blocks = await get<Block[]>(`/books/${id}/chapters/${chapter}`)
    if (n !== chapter) return
    if (short) {
      scrollTo(0, 0)
      try {
        const b = await inShort(chapter)
        if (n !== chapter) return
        brief = b
        if (line !== undefined) block = b.find((p) => p.n === line)?.at
        else if (block !== undefined && block !== Infinity) block = b.findLast((p) => p.at <= block!)?.at
      } catch (e) {
        if (n !== chapter) return
        oops(e)
        if (book!.short) shorten(false, false)
      }
    }
    await tick()
    const first = book!.chapters[chapter]?.first
    if (paged) {
      await document.fonts.ready
      page = 0
      measure()
      // Coming back from the next chapter lands on the last page.
      if (block === Infinity) {
        page = pages - 1
        keepPlace()
      } else {
        const el = block !== undefined && block > first && flow?.querySelector<HTMLElement>(`[data-n="${block}"]`)
        page = el ? pageOf(el) : 0
        remember(block ?? first ?? 0)
      }
    } else {
      scrollTo(0, 0)
      // A place already in view at the top of the chapter keeps the chapter's title in view too.
      const el = block !== undefined && block > first && article?.querySelector(`[data-n="${block}"]`)
      if (el && el.getBoundingClientRect().top > innerHeight / 3) el.scrollIntoView({ block: 'start' })
    }
    if (block === undefined) remember(first ?? 0)
    survey()
  }

  let chapter = $derived(book?.chapters.find((c) => c.n === n))
  // A heading that only repeats the chapter's title is shown once, as the title.
  let titled = $derived(blocks[0]?.kind === 'h' && blocks[0].text === chapter?.title ? blocks[0] : null)
  let underlines = $derived(kept.filter((k) => k.book === id && k.kind === 'underline' && !!k.short === short))
  // Words gone to are lit at once, before the voice is heard there.
  let aim = $derived(player.aim?.book === id ? player.aim : null)
  let speaking = $derived(aim ? aim.block : player.book?.id === id && player.block >= 0 && player.to >= 0 ? player.block : -1)
  let line = $derived(aim ? aim.line : speaking >= 0 ? player.line : -1)
  let said = $derived(aim ? { from: aim.from, to: aim.to } : line >= 0 ? { from: player.from, to: player.to } : null)
  let texts = $derived(short ? (brief ?? []).map((p) => ({ at: p.at, line: p.n, text: p.text })) : blocks.filter((b) => b.kind !== 'img' && b.text.trim()).map((b) => ({ at: b.n, line: b.n, text: b.text })))

  // Follow the voice: turn to its chapter and keep the words it says in view,
  // until the reader looks somewhere else. Then the page stays with the reader.
  let away = $state(false)
  let handled = 0 // when a hand last moved the page
  let moved = 0 // when the page last followed the voice
  const byHand = () => (handled = Date.now())
  // The words now said, or the paragraph before its first word is known. One
  // paragraph can be longer than the screen.
  const spokenAt = () => (article?.querySelector('[data-line] :is(.now, .line)') ?? article?.querySelector(`[data-line="${line}"]`))?.getClientRects()[0]
  const pageAt = (r: DOMRect) => Math.floor((r.left + 1 - flow!.getBoundingClientRect().left) / stride())
  const inView = () => {
    const r = spokenAt()
    if (!r) return false
    return paged ? pageAt(r) === page : r.bottom > 90 && r.top < innerHeight - dock - 40
  }
  const looked = () => (away = speaking >= 0 && player.playing && !inView())
  $effect(() => {
    if (speaking < 0) away = false
  })
  const rejoin = () => ((away = false), visit(player.block, false))
  const readHere = () => ((away = false), goTo(book!, view.first))

  $effect(() => {
    const b = speaking
    void [line, said?.from]
    if (b < 0) return
    untrack(async () => {
      if (away) {
        if (inView()) away = false
        else return
      }
      const c = book?.chapters.findLast((c) => c.first <= b)
      at = b
      if (book) book.position = b
      if (c && c.n !== n) {
        open(c.n, b).catch(oops)
        return
      }
      // Halfway through a chapter in short, the next one is made ready.
      if (short && c && c.n < book!.chapters.length - 1 && b > c.first + c.count / 2) inShort(c.n + 1).catch(() => {})
      await tick()
      survey()
      const r = spokenAt()
      if (!r) return
      if (paged) return void (page = pageAt(r))
      // The words come to rest a third of the way down, with what follows below them.
      if ((r.top < 100 || r.bottom > innerHeight - dock - 60) && Date.now() - moved > 700) {
        moved = Date.now()
        handled = 0
        scrollBy({ top: r.top - innerHeight * 0.33, behavior: 'smooth' })
      }
    })
  })

  // Remember the place as the page is scrolled.
  let timer: ReturnType<typeof setTimeout>
  function scrolled() {
    selection = null
    if (hint && !hint.done) hint = null
    if (paged || (tab !== 'read' && !wide)) return
    survey()
    // A page still gliding after the fingers left is still moved by them.
    if (Date.now() - handled < 1200) {
      byHand()
      looked()
    }
    clearTimeout(timer)
    timer = setTimeout(() => {
      if (player.playing || !article) return
      const top = [...article.querySelectorAll<HTMLElement>('[data-n]')].find((e) => e.getBoundingClientRect().bottom > 140)
      if (!top || !book) return
      const block = Number(top.dataset.n)
      if (block === at) return
      remember(block)
    }, 600)
  }

  // Which blocks are on the screen, for the bookmark.
  function survey() {
    if (!article) return
    const on = [...article.querySelectorAll<HTMLElement>('[data-n]')].filter((e) => {
      const r = e.getBoundingClientRect()
      return paged ? pageOf(e) === page : r.bottom > 110 && r.top < innerHeight - dock - 30
    })
    const first = Number(on[0]?.dataset.n ?? at)
    const last = Number(on.at(-1)?.dataset.n ?? first)
    if (first !== view.first || last !== view.last) view = { first, last }
  }

  // Time counts as reading while the page is in front and someone is there, and
  // for no longer than its words take: a page left open is not read for ever.
  const SLOW = 150 // words a minute, for the slowest reader
  const left = new Map<string, number>() // seconds each paragraph may still count
  let stirred = Date.now()
  const place = (block: number) => {
    const spent = take()
    return put(`/books/${id}/position`, { block, spent }).catch(() => untake(spent))
  }
  function second() {
    if (document.hidden || !document.hasFocus() || player.playing || !book || !article || tab !== 'read' || sheet || sharing || Date.now() - stirred > 180_000) return
    for (const e of article.querySelectorAll<HTMLElement>('[data-line]')) {
      const n = Number(e.dataset.n)
      if (n < view.first || n > view.last) continue
      const key = `${short ? 's' : ''}${e.dataset.line}`
      const still = left.get(key) ?? ((e.textContent ?? '').split(/\s+/).length / SLOW) * 60
      if (still <= 0) continue
      left.set(key, still - 1)
      return read()
    }
  }
  $effect(() => {
    const stir = () => (stirred = Date.now())
    const kinds = ['pointermove', 'pointerdown', 'keydown', 'wheel', 'scroll'] as const
    for (const k of kinds) addEventListener(k, stir, { passive: true })
    const tick = setInterval(second, 1000)
    const send = () => !player.playing && place(at)
    const beat = setInterval(send, 60_000)
    const leave = () => document.hidden && send()
    document.addEventListener('visibilitychange', leave)
    return () => {
      send()
      clearInterval(tick)
      clearInterval(beat)
      document.removeEventListener('visibilitychange', leave)
      for (const k of kinds) removeEventListener(k, stir)
    }
  })

  const loadMarks = () => get<Mark[]>(`/books/${id}/bookmarks`).then((m) => (marks = m)).catch(() => {})
  untrack(loadMarks)
  let here = $derived(marks.filter((m) => m.block >= view.first && m.block <= view.last))
  async function bookmark() {
    try {
      if (here.length) await Promise.all(here.map((m) => del(`/bookmarks/${m.id}`)))
      else {
        await post(`/books/${id}/bookmarks`, { block: view.first })
        say('Bookmarked. Find it in Kept.', 5000, { label: 'Open Kept', run: () => (keeping = true) })
      }
      await Promise.all([loadMarks(), reloadKept()])
    } catch (e) {
      oops(e)
    }
  }

  // The menu opens where the choosing ended, so where the pointer or finger is:
  // under that line, or over it where the words are drawn upwards or no room is below.
  let settling: ReturnType<typeof setTimeout>
  let holding = false // a mouse still draws over the words
  let finger = false
  let range: { start: number; end: number; line: number } | null = null // the last one seen
  const POP = 232
  const spotOn = (row: DOMRect, x: number) => ({ left: x - 14, top: row.top, width: 28, height: row.height })
  function popAt(s: Selected) {
    const tall = 12 + 48 + 46 * (2 + (wants.chat ? 1 : 0) + (cast ? 1 : 0)) + (s.u ? 11 : 0)
    // A phone hangs a handle from the end of the words, which must stay in reach.
    const gap = finger && !s.tapped ? 16 : 2
    const under = s.box.top + s.box.height + gap
    const over = s.box.top - tall - gap
    const down = over < 12 || (!s.up && under + tall < innerHeight - 12)
    const left = Math.max(12, Math.min(s.box.left - 6, innerWidth - (beside ? 420 : 0) - POP - 12))
    return { left, top: down ? Math.min(under, innerHeight - tall - 12) : over, down }
  }
  // By the time the menu closes, nothing is selected any more: it goes back to where it opened.
  const opened = new WeakMap<HTMLElement, Selected['box']>()
  const unfold = bothWays((node: HTMLElement, s: Selected | null, options) => {
    const box = opened.get(node) ?? s!.box
    opened.set(node, box)
    const r = node.parentElement!.getBoundingClientRect()
    return grow(node, { from: { ...box, left: box.left - r.left, top: box.top - r.top } }, options)
  })
  // The spot pressed on a word, or the word's middle where a key pressed it.
  function touchedAt(word: Element, e: MouseEvent) {
    const rows = [...word.getClientRects()]
    const row = rows.find((r) => e.clientY >= r.top && e.clientY <= r.bottom) ?? rows[0]
    return spotOn(row, e.detail ? Math.max(row.left, Math.min(e.clientX, row.right)) : row.left + row.width / 2)
  }
  const hintAt = (x: number) => Math.max(140, Math.min(x, innerWidth - (beside ? 420 : 0) - 140))

  function selected() {
    if (Date.now() - hopped < 500) return
    const s = getSelection()
    const text = s?.toString().replace(/\s+/g, ' ').trim()
    // A tap also moves the caret, sometimes only after it: that says nothing about
    // a menu opened by tapping a highlight.
    clearTimeout(settling)
    if (!s || !text || s.rangeCount === 0) {
      range = null
      if (!selection?.tapped) selection = null
      return
    }
    const of = (node: Node | null) => (node instanceof Element ? node : node?.parentElement)?.closest<HTMLElement>('[data-line]')
    const words = s.getRangeAt(0).cloneRange()
    const a = of(words.startContainer)
    // Three clicks take a whole paragraph, up to the very start of the next.
    if (a && words.endOffset === 0 && a !== of(words.endContainer)) words.setEnd(a, a.childNodes.length)
    if (!a || a !== of(words.endContainer) || !article?.contains(a)) return void (selection = null)
    const rows = [...words.getClientRects()].filter((r) => r.width > 0)
    if (!rows.length) return
    const line = Number(a.dataset.line)
    // Which end moved last. A mouse says so; a finger may pull either handle.
    const before = words.cloneRange()
    before.setStart(a, 0)
    const end = before.toString().length
    const start = end - words.toString().length
    const up = finger ? range?.line === line && range.end === end && range.start !== start : s.focusNode === words.startContainer && s.focusOffset === words.startOffset
    range = { start, end, line }
    const row = up ? rows[0] : rows.at(-1)!
    const box = spotOn(row, up ? row.left : row.right)
    // While the words are still being chosen, the menu would cover the next ones.
    selection = null
    const whole = wholeWords(a.textContent ?? '', text)
    const next = { block: Number(a.dataset.n), line, text: whole, box, up, u: underlines.find((u) => u.block === line && u.text.includes(whole))?.id }
    const settle = () => (holding ? (settling = setTimeout(settle, 80)) : (selection = next))
    settling = setTimeout(settle, 220)
  }

  // Pages: the chapter laid out in columns as tall as the screen, one screenful
  // shown at a time. Two columns where there is room.
  let paged = $derived(app.settings.turn === 'swipe')
  let flow = $state<HTMLElement>()
  let page = $state(0)
  let pages = $state(1)
  const stride = () => flow!.clientWidth + parseFloat(getComputedStyle(flow!).columnGap)
  const pageOf = (el: HTMLElement) => Math.floor((el.offsetLeft + 1) / stride())

  function measure() {
    if (!paged || !flow) return
    pages = Math.max(1, Math.ceil((flow.scrollWidth - 1) / stride()))
    const el = flow.querySelector<HTMLElement>(`[data-n="${at}"]`)
    page = Math.min(pages - 1, el && at > (book?.chapters[n]?.first ?? 0) ? pageOf(el) : page)
  }

  // Lay the pages out again when what is on them, or their shape, changes.
  $effect(() => {
    void [paged, flow, blocks, short, brief, size, lines.id, look, split, wide, underlines.length]
    untrack(() => tick().then(() => document.fonts.ready).then(measure))
  })

  async function turn(by: 1 | -1) {
    if (!book || !flow) return
    selection = null
    const to = page + by
    if (to < 0) {
      if (n > 0) await open(n - 1, Infinity).then(looked, oops)
      return
    }
    if (to >= pages) {
      if (n < book.chapters.length - 1) await open(n + 1).then(looked, oops)
      return
    }
    page = to
    keepPlace()
    survey()
    looked()
  }

  // The place kept is the first paragraph that starts on this page.
  function keepPlace() {
    const all = [...flow!.querySelectorAll<HTMLElement>('[data-n]')]
    const top = all.find((e) => pageOf(e) >= page) ?? all.at(-1)
    if (top && !player.playing) remember(Number(top.dataset.n))
  }

  function remember(block: number) {
    if (!book || block === at) return
    // While a voice reads, the place in the book is where the voice is.
    if (player.playing && player.book?.id === id) return
    at = block
    book.position = block
    place(block)
    prepare(book, block, 1500)
    // Paused, and the page has moved on from the words it stopped at: the
    // voice will start from the page.
    if (speaking >= 0 && !inView()) goTo(book, block)
  }

  // Goes to a place in the book, whichever chapter it is in. A voice reading the
  // book goes there too.
  const visit = (block: number, voice = true, spot?: Spot) => {
    at = block
    handled = 0
    away = false
    if (book) book.position = block
    place(block)
    if (book && voice) goTo(book, block, spot)
    if (book) prepare(book, block, 800, spot)
    // Words of the chapter shown: following the voice brings them into view.
    if (spot && texts.some((t) => t.line === spot.line)) return
    return open((book!.chapters.findLast((c) => c.first <= block) ?? book!.chapters[0]).n, block).catch(oops)
  }

  const turning = () => paged && tab === 'read' && !sheet && !sharing
  function pressed(e: KeyboardEvent) {
    if (['ArrowDown', 'ArrowUp', 'PageDown', 'PageUp', 'Home', 'End', ' '].includes(e.key)) byHand()
    if (!turning() || e.metaKey || e.ctrlKey || e.altKey || (e.target as HTMLElement).closest('input, textarea, select, button')) return
    const by = ['ArrowRight', 'PageDown', ' '].includes(e.key) ? 1 : ['ArrowLeft', 'PageUp'].includes(e.key) ? -1 : 0
    if (!by) return
    e.preventDefault()
    turn(by)
  }

  // A wheel or two fingers on a trackpad turn one page for each push.
  let rolled = 0
  function rolling(e: WheelEvent) {
    if (!turning() || e.ctrlKey || !article?.contains(e.target as Node)) return
    const d = Math.abs(e.deltaX) > Math.abs(e.deltaY) ? e.deltaX : e.deltaY
    const now = performance.now()
    // What follows a push, while the fingers still glide, is part of it.
    if (Math.abs(d) < 12) return
    if (now - rolled > 260) turn(d > 0 ? 1 : -1)
    rolled = now
  }

  // The plain page: a tap puts the bars away, and another brings them back.
  let plain = $state(false)
  // A tap that only closes a selection leaves the bars as they are.
  let marked = false

  // A tap on underlined words brings up what can be done with them.
  // With a voice, two taps on words take it to their sentence, and one says so.
  let tapped = { x: 0, y: 0, when: 0 }
  let hopped = 0
  let hint = $state<{ x: number; y: number; done: boolean; key: number } | null>(null)
  let single: ReturnType<typeof setTimeout>
  let hinting: ReturnType<typeof setTimeout>
  $effect(() => () => (clearTimeout(single), clearTimeout(hinting)))
  const TWICE = 320
  const verb = matchMedia('(pointer: coarse)').matches ? 'Tap' : 'Click'
  function point(e: MouseEvent, done: boolean) {
    clearTimeout(hinting)
    hint = { x: e.clientX, y: e.clientY, done, key: Date.now() }
    hinting = setTimeout(() => (hint = null), done ? 600 : 2200)
  }
  function hop(e: MouseEvent, paragraph: HTMLElement) {
    const t = texts.find((t) => t.line === Number(paragraph.dataset.line))
    const word = t ? wordAt(paragraph, e.clientX, e.clientY) : -1
    if (!t || !book || word < 0) return
    hopped = Date.now()
    getSelection()?.removeAllRanges()
    selection = null
    point(e, true)
    visit(t.at, true, { line: t.line, ...sentence(words(t.text), word) })
    if (player.playing || player.loading) return
    if (player.book?.id === id && player.block >= 0) toggle()
    else play(book, t.at)
  }
  // The second press of a mouse would pick a word out, and open its menu.
  const press = (e: MouseEvent) => e.detail > 1 && wants.voice && (e.target as HTMLElement).closest('[data-line]') && e.preventDefault()

  function touched(e: MouseEvent) {
    clearTimeout(single)
    if (getSelection()?.toString().trim()) return
    if ((e.target as HTMLElement).closest('button, a')) return
    const box = article!.getBoundingClientRect()
    const side = paged ? (e.clientX < box.left + box.width * 0.25 ? -1 : e.clientX > box.right - box.width * 0.25 ? 1 : 0) : 0
    const paragraph = wants.voice && !side ? (e.target as HTMLElement).closest<HTMLElement>('[data-line]') : null
    const again = Date.now() - tapped.when < TWICE && Math.hypot(e.clientX - tapped.x, e.clientY - tapped.y) < 30
    tapped = { x: e.clientX, y: e.clientY, when: again ? 0 : Date.now() }
    if (again && paragraph) return hop(e, paragraph)
    const word = (e.target as HTMLElement).closest<HTMLElement>('[data-u]')
    const k = word && underlines.find((u) => u.id === Number(word.dataset.u))
    if (word && k) selection = { block: Number(word.closest<HTMLElement>('[data-n]')?.dataset.n), line: k.block, text: k.text, box: touchedAt(word, e), u: k.id, tapped: true }
    else if (selection || marked) selection = null
    else if (side) turn(side as 1 | -1)
    else if (!paragraph) plain = !plain
    // Not before it is known that no second tap follows.
    else
      single = setTimeout(() => {
        if (!plain) point(e, false)
        plain = !plain
      }, TWICE)
  }

  // On a phone a sideways swipe moves between the page, the chat and what was kept.
  let from: { x: number; y: number } | null = null
  const touch = (e: TouchEvent) => {
    const t = e.touches[0]
    const field = (e.target as HTMLElement).closest('input, textarea, select')
    from = (wide && !turning()) || e.touches.length > 1 || field ? null : { x: t.clientX, y: t.clientY }
  }
  function lift(e: TouchEvent) {
    if (!from || sheet || sharing || (keeping && !wide) || getSelection()?.toString().trim()) return
    const dx = e.changedTouches[0].clientX - from.x
    const dy = e.changedTouches[0].clientY - from.y
    // The screen's own edges belong to the phone's back gesture.
    if (from.x < 24 || from.x > innerWidth - 24 || Math.abs(dx) < 70 || Math.abs(dx) < 2 * Math.abs(dy)) return
    // With pages, a swipe on the page turns it; the bar above changes tabs.
    if (turning()) return void turn(dx < 0 ? 1 : -1)
    const next = tabs[tabs.findIndex(([t]) => t === tab) + (dx < 0 ? 1 : -1)]
    if (next) show(next[0])
  }

  async function erase() {
    const u = selection?.u
    if (!u) return
    getSelection()?.removeAllRanges()
    selection = null
    await del(`/underlines/${u}`).catch(oops)
    await reloadKept()
  }

  // Grow a selection to whole words.
  function wholeWords(all: string, part: string) {
    const text = all.replace(/\s+/g, ' ').trim()
    let a = text.indexOf(part)
    if (a < 0) return part
    let b = a + part.length
    while (a > 0 && text[a - 1] !== ' ') a--
    while (b < text.length && text[b] !== ' ') b++
    return text.slice(a, b)
  }

  const marksOf = (u: number) => [...(article?.querySelectorAll<HTMLElement>(`[data-u="${u}"]`) ?? [])]

  // The color picked is the one the next highlight gets, whatever makes it.
  async function paint(color: string) {
    const u = selection?.u
    if (color !== lastMark()) set({ mark: color }).catch(oops)
    if (!u) return underline(undefined, color)
    selection = null
    getSelection()?.removeAllRanges()
    await patch(`/underlines/${u}`, { color }).catch(oops)
    await reloadKept()
  }

  async function underline(then?: 'note' | 'share', color = lastMark()) {
    const s = selection
    if (!s || !book) return
    try {
      // Words already underlined keep their underline and its note.
      // They are on their way to Kept as soon as they are chosen.
      const chosen = getSelection()
      if (!s.u && !then && chosen?.rangeCount) keepInto(wordsAt(chosen.getRangeAt(0)), document.querySelector<HTMLElement>('header [data-kept]'))
      const made = s.u ? { id: s.u } : await post<{ id: number }>('/underlines', { book: id, block: s.line, text: s.text, short, color })
      getSelection()?.removeAllRanges()
      selection = null
      await reloadKept()
      await tick()
      const words = marksOf(made.id)
      if (!s.u && then !== 'share') ink(words)
      if (then === 'note') {
        noteFor = made.id
        note = kept.find((k) => k.kind === 'underline' && k.id === made.id)?.note ?? ''
        sheet = 'note'
      } else if (then === 'share') sharing = kept.find((k) => k.kind === 'underline' && k.id === made.id) ?? null
    } catch (e) {
      oops(e)
    }
  }

  function askAbout() {
    if (!selection) return
    draft = { text: `What does this mean: “${selection.text}”` }
    getSelection()?.removeAllRanges()
    selection = null
    if (wide) split = true
    else go(`/book/${id}/chat`)
  }

  async function saveNote() {
    await patch(`/underlines/${noteFor}`, { note }).catch(oops)
    sheet = ''
    reloadKept()
  }

  // Reads the whole book in short from here on, or in full again. A voice
  // reading along goes on from the same place.
  async function shorten(on: boolean, load = true) {
    short = on
    if (!book) return
    book.short = on
    put(`/books/${id}/reading`, { short: on ? 'yes' : '' }).catch(oops)
    if (load) await open(n, Math.max(at, chapter?.first ?? 0)).catch(oops)
    if (player.book?.id === id) {
      player.book.short = short
      restart()
    }
  }

  async function clearChat() {
    await del(`/books/${id}/messages`).catch(oops)
    sheet = ''
    say('Chat cleared')
    go(`/book/${id}`)
  }

  // An address that ends in /kept opens the book with the list beside it.
  $effect(() => {
    if (tab !== 'kept') return
    keeping = true
    untrack(() => show('read'))
  })
  // So does one that ends in /chat: only from Chats, or when asked, is the chat open.
  $effect(() => {
    if (tab !== 'chat' || !wide) return
    split = true
    keeping = false
    untrack(() => show('read'))
  })
  let beside = $derived(!wide ? '' : keeping ? 'kept' : split && wants.chat ? 'chat' : '')
  // The page moves over when something comes to stand beside it.
  let were = ''
  let alone = () => true
  $effect.pre(() => {
    const now = beside
    const swap = !!were && !!now
    const changed = were !== now
    were = now
    if (!changed || !article?.isConnected) return
    alone = () => !swap
    if (swap) return
    const after = glide([article, ...document.querySelectorAll<HTMLElement>('.book .docked, .book header .right')])
    tick().then(after)
  })
  // Gone to something kept: a phone shows the page again, a window keeps the list.
  function went(k: Kept) {
    if (wide && k.kind !== 'echo') return
    keeping = false
    if (wide) split = true
  }

  const tabs = $derived([['read', 'Read'], ...(wants.chat ? [['chat', 'Chat']] : []), ['kept', 'Kept']])
  const show = (t: string) => t === 'kept' && tab !== 'kept' ? void (keeping = true) : go(t === 'read' ? `/book/${id}` : `/book/${id}/${t}`, true)
  let look = $derived(app.settings.theme ?? 'night')
  let size = $derived(Number(app.settings.size ?? 20))
  let lines = $derived(spacing(app.settings.spacing))
  let brightness = $derived(Number(app.settings.brightness ?? 100))
</script>

<svelte:window onscroll={scrolled} onkeydown={pressed} onwheel={(e) => (byHand(), rolling(e))} ontouchmove={byHand} onresize={measure} />
<svelte:document onselectionchange={selected} onpointerup={() => (holding = false)} onpointercancel={() => (holding = false)} onpointerdown={(e) => ((holding = e.pointerType === 'mouse'), (finger = !holding), byHand(), selection?.tapped && !(e.target as Element).closest('.pop, article') && (selection = null), marked = !!getSelection()?.toString().trim())} ontouchstart={touch} ontouchend={lift} />

{#snippet keepsakes()}<KeptList kept={kept.filter((k) => k.book === id)} books={[book!]} {went} narrow changed={() => (reloadKept(), loadMarks())} />{/snippet}

{#if missing}
  <div class="page plain"><h1 class="disp title">That book is not here</h1><button class="btn" style="margin-top:20px" onclick={() => go('/')}>Library</button></div>
{:else if book}
  <div data-book={id} in:enter|global out:leave|global class="book look-{look}" class:beside={!!beside} class:plain={plain && tab === 'read'} class:paged={paged && tab === 'read'}>
    <div class="column">
      <div class="topfade"></div>
      <span class="quiet" aria-hidden="true">{book.title}</span>
      <header>
        <button class="rnd gl" aria-label="Back to the library" onclick={() => back('/')}><ChevronLeft size={22} /></button>
        {#if wide}
          <span class="name">{book.title}</span>
        {:else}
          <nav class="seg gl">{#each tabs as [t, label] (t)}<button class:on={tab === t} data-kept={t === 'kept' || undefined} onclick={() => show(t)}>{label}</button>{/each}</nav>
        {/if}
        <div class="right">
          {#if wide || tab !== 'chat'}
            <button class="rnd gl" aria-label="Chapters" title="Chapters" onclick={() => (sheet = 'chapters')}><List size={20} /></button>
            <button class="rnd gl" aria-label="How the page looks" onclick={() => (sheet = 'look')}><ALargeSmall size={20} /></button>
            <button class="rnd gl" aria-label={here.length ? 'Remove the bookmark' : 'Bookmark this page'} title="Bookmark" aria-pressed={!!here.length} onclick={bookmark}><Bookmark size={20} fill={here.length ? 'currentColor' : 'none'} /></button>
            {#if wide}<button class="rnd gl" data-kept aria-label="Kept in this book" title="Kept" aria-pressed={keeping} onclick={() => (keeping = !keeping)}><Quote size={20} /></button>{/if}
            {#if wide && wants.chat}<button class="rnd gl" aria-label={beside === 'chat' ? 'Hide chat' : 'Show chat'} onclick={() => ((split = beside !== 'chat'), (keeping = false))}><PanelRight size={20} /></button>{/if}
          {:else}
            <button class="rnd gl" aria-label="More" onclick={() => (sheet = 'more')}><Ellipsis size={20} /></button>
          {/if}
        </div>
      </header>

      {#if wide || tab !== 'chat'}
        <article bind:this={article} class="lit in" onclick={touched} onmousedown={press} style="font-size:{size}px;line-height:{lines.height}">
          <div class="flow" bind:this={flow} onloadcapture={measure} style={paged ? `transform:translateX(calc(${-page} * (100% + var(--gap))))` : ''}>
          {#if chapter}
            {#if !short && titled}
              <h1 class="disp" data-n={titled.n} data-line={titled.n}><Passage text={titled.text} underlines={[]} picked={selection?.u} spoken={line === titled.n ? said : null} /></h1>
            {:else}
              <h1 class="disp">{chapter.title || book.title}</h1>
            {/if}
            {#if !book.fiction && wants.chat && app.settings.short !== 'no'}
              <div class="length"><button class:on={!short} onclick={() => shorten(false)}>Full</button><button class:on={short} onclick={() => shorten(true)}>In short</button></div>
            {/if}
          {/if}
          {#if short}
            {#if brief}
              {#each brief as p (p.n)}
                <p class="in" data-n={p.at} data-line={p.n}><Passage text={p.text} underlines={underlines.filter((u) => u.block === p.n)} picked={selection?.u} spoken={line === p.n ? said : null} /></p>
              {/each}
              <p class="mut lossy">Shortened by a model. Details are lost, and it can be wrong.</p>
            {:else}
              <p class="mut lossy waiting" role="status">Shortening this chapter…</p>
            {/if}
          {:else}
            {#each titled ? blocks.slice(1) : blocks as b (b.n)}
              {#if b.kind === 'img'}
                <img src={under(`/api/books/${id}/img/${b.src}`)} alt={b.text} />
              {:else}
                <svelte:element this={b.kind === 'h' ? 'h2' : b.kind === 'quote' ? 'blockquote' : 'p'} data-n={b.n} data-line={b.n} class={b.kind}>
                  <Passage text={b.text} underlines={underlines.filter((u) => u.block === b.n)} picked={selection?.u} spoken={line === b.n ? said : null} />
                </svelte:element>
              {/if}
            {/each}
          {/if}
          {#if !short || brief}
            <div class="turn">
              {#if n > 0}<button class="btn g s" onclick={() => visit(book!.chapters[n - 1].first)}>Previous chapter</button>{/if}
              {#if n < book.chapters.length - 1}<button class="btn g s" onclick={() => visit(book!.chapters[n + 1].first)}>Next chapter</button>
              {:else}<button class="btn s" onclick={() => finish(book!.id)}>I finished it</button>{/if}
            </div>
          {/if}
          </div>
        </article>
        {#if paged}
          <span class="left" aria-live="polite">{pages - page - 1 === 0 ? 'Last page of this chapter' : `${pages - page - 1} ${pages - page - 1 === 1 ? 'page' : 'pages'} left in this chapter`}</span>
        {/if}
        <div class="veil" style="--tall:{dock}px"></div>
        {#if chapter && wants.voice}
          <div class="docked" bind:clientHeight={dock}>
            {#if away}
              <div class="astray" transition:fade={{ duration: 180 }}>
                <button class="gl" onclick={readHere}>Read from here</button>
                <button class="gl" onclick={rejoin}>Go to the voice</button>
              </div>
            {/if}
            <Player {book} {chapter} block={at} {texts} turn={(block, spot) => visit(block, true, spot)} /></div>
        {/if}
      {:else}
        <div class="pad"><Chat {book} {kept} {draft} changed={reloadKept} /></div>
      {/if}
    </div>

    {#if beside === 'chat'}
      <aside transition:aside={{ alone }}><Chat {book} {kept} {draft} inset changed={reloadKept} /></aside>
    {:else if beside === 'kept'}
      <aside class="keep" transition:aside={{ alone }}>
        <div class="over"><h2 class="disp">Kept</h2><button class="rnd gl" aria-label="Close" onclick={() => (keeping = false)}><X size={20} /></button></div>
        {@render keepsakes()}
      </aside>
    {/if}
  </div>

  {#if selection}
    {#key selection}
      {@const at = popAt(selection)}
      <div class="hang" style="left:{at.left}px;top:{at.top}px;width:{POP}px">
        <div class="pop" role="toolbar" aria-label="Selected words" transition:unfold|global={selection}>
          <!-- Pressed without taking the words' selection away. -->
          <div class="marks" role="group" aria-label="Highlight">
            {#each inks as m (m.id)}
              {@const on = !!selection.u && m.id === (underlines.find((u) => u.id === selection!.u)?.color ?? 'yellow')}
              <button class:on aria-pressed={on} aria-label={m.name} title={m.name} style="--c:{m.color}" onpointerdown={(e) => e.preventDefault()} onclick={() => paint(m.id)}></button>
            {/each}
          </div>
          <button onpointerdown={(e) => e.preventDefault()} onclick={() => underline('note')}><StickyNote size={20} />Note</button>
          {#if wants.chat}<button onpointerdown={(e) => e.preventDefault()} onclick={askAbout}><MessageCircle size={20} />Ask</button>{/if}
          {#if cast}<button onpointerdown={(e) => e.preventDefault()} onclick={who}><AudioLines size={20} />Voice</button>{/if}
          <button onpointerdown={(e) => e.preventDefault()} onclick={() => underline('share')}><Share2 size={20} />Share</button>
          {#if selection.u}<button class="bad" onpointerdown={(e) => e.preventDefault()} onclick={erase}><Eraser size={20} />Remove</button>{/if}
        </div>
      </div>
    {/key}
  {/if}

  {#if hint}
    {#key hint.key}
      <div class="spot" class:done={hint.done} style="left:{hint.x}px;top:{hint.y}px" aria-hidden="true"><i></i><i></i></div>
      {#if !hint.done}
        <div class="gl twice" class:under={hint.y < 170} style="left:{hintAt(hint.x)}px;top:{hint.y}px" role="status" transition:fade={{ duration: 160 }}>
          <span aria-hidden="true"><i></i><i></i></span>{verb} twice to {player.playing && player.book?.id === id ? 'go' : 'listen from'} here
        </div>
      {/if}
    {/key}
  {/if}

  {#if keeping && !wide}<Sheet close={() => (keeping = false)} title="Kept" kind="side" right>{@render keepsakes()}</Sheet>{/if}

  {#if tab === 'read' && brightness < 100}<div class="dim" style="opacity:{1 - brightness / 100}"></div>{/if}

  {#if sheet === 'look'}
    <Sheet close={() => (sheet = '')}>
      <div class="looks">
      <div class="sizes">
        <span style="font-size:14px">A</span>
        <input type="range" min="15" max="32" step="1" value={size} aria-label="Text size" style="--at:{((size - 15) / 17) * 100}%"
          oninput={(e) => (app.settings.size = e.currentTarget.value)} onchange={(e) => set({ size: e.currentTarget.value }).catch(oops)} />
        <span style="font-size:23px">A</span>
        <output>{size} px</output>
        <button aria-label="Reset text size" title="Reset" onclick={() => set({ size: '20' }).catch(oops)} disabled={size === 20}><RotateCcw size={18} /></button>
      </div>
      <div class="pick" role="group" aria-label="Line spacing">
        {#each spacings as o, i (o.id)}
          <button class:on={lines.id === o.id} aria-label={o.name} aria-pressed={lines.id === o.id} title={o.name} onclick={() => set({ spacing: o.id }).catch(oops)}>
            <svg width="22" height="22" viewBox="0 0 22 22" aria-hidden="true"><path stroke="currentColor" stroke-width="1.8" stroke-linecap="round" d="M4 {11 - 4 - i * 2}h14M4 11h14M4 {11 + 4 + i * 2}h14" /></svg>
          </button>
        {/each}
      </div>
      <label class="bright">
        <SunDim size={20} />
        <input type="range" min="35" max="100" step="5" value={brightness} aria-label="Brightness"
          oninput={(e) => (app.settings.brightness = e.currentTarget.value)} onchange={(e) => set({ brightness: e.currentTarget.value }).catch(oops)} />
        <Sun size={20} />
      </label>
      <div class="swatches">
        {#each looks as { id: key, name: label } (key)}
          <button class="look-{key}" class:on={look === key} onclick={() => set({ theme: key }).catch(oops)}><span class="lit">Aa</span>{label}</button>
        {/each}
      </div>
      <div class="row turns">
        <span class="grow">Turn pages by</span>
        <Pick value={paged ? 'swipe' : 'scroll'} label="Turn pages by" options={[{ value: 'scroll', label: 'Scrolling' }, { value: 'swipe', label: 'Swiping' }]} change={(turn) => set({ turn }).catch(oops)} />
      </div>
      </div>
    </Sheet>
  {:else if sheet === 'chapters'}
    <Sheet close={() => (sheet = '')} kind="side" title="Chapters">
      {#each book.chapters as c (c.n)}
        <button class="row" onclick={() => ((sheet = ''), show('read'), visit(c.first))}>
          <span class="grow">{c.title || `Chapter ${c.n + 1}`}</span>
          {#if c.n === n}<span class="tag">Here</span>{/if}
        </button>
      {/each}
    </Sheet>
  {:else if sheet === 'more'}
    <Sheet close={() => (sheet = '')}>
      <button class="row bad" onclick={clearChat}><Trash2 size={20} /><span class="grow">Clear this chat</span></button>
    </Sheet>
  {:else if sheet === 'who' && speakers}
    <Sheet close={() => (sheet = '')} title="Who is speaking?" kind="form">
      {#each speakers.lines as line (line.q)}
        <div class="field">
          <span>{line.text}</span>
          <Pick block value={String(line.who)} label="Speaker" options={[{ value: '0', label: 'Narrator' }, ...speakers.people.map((p) => ({ value: String(p.id), label: p.name }))]} change={(v) => assign(line, Number(v))} />
        </div>
      {/each}
    </Sheet>
  {:else if sheet === 'note'}
    <Sheet close={() => (sheet = '')} title="Note" kind="form">
      <label class="field"><span>Only you can see it</span><textarea bind:value={note} rows="3" maxlength="4000"></textarea></label>
      <button class="btn" style="width:100%;margin-top:16px" onclick={saveNote}>Save</button>
    </Sheet>
  {/if}
  {#if sharing}<ShareCard kept={sharing} {book} from={marksOf(sharing.id).filter((w) => w.classList.contains('w'))} close={() => (sharing = null)} />{/if}
{/if}

<style>
  /* The voice's light falls on the words. */
  article {
    position: relative;
  }
  .book {
    --page: #000;
    --ink: #f1efeb;
    min-height: 100dvh;
  }
  .beside {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 420px;
    /* A panel on its way in is outside the window, not a reason to scroll. */
    overflow-x: clip;
  }
  /* On its way out it holds its place at the edge, and the page has the room at once. */
  .book > aside:global([inert]) {
    position: fixed;
    top: 0;
    right: 0;
    width: 420px;
    z-index: 2;
  }
  aside {
    position: sticky;
    top: 0;
    height: 100dvh;
    overflow: clip auto;
    border-left: 1px solid var(--line);
    padding: 80px 24px 0;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
  }
  .keep {
    justify-content: flex-start;
    padding: 0 24px 24px;
  }
  .over {
    position: sticky;
    top: 0;
    z-index: 1;
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: var(--top) 0 10px;
    background: linear-gradient(#000 82%, transparent);
  }
  .over h2 {
    font-size: var(--t-sub);
  }
  .column {
    transition: background-color 0.6s, color 0.6s;
    position: relative;
    background: var(--page);
    color: var(--ink);
    min-height: 100dvh;
    --fg: var(--ink);
  }
  .topfade {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    height: calc(var(--top) + 96px);
    /* Eased, so that it has no edge where it ends, over pictures too. */
    background: linear-gradient(
      var(--page),
      color-mix(in srgb, var(--page) 88%, transparent) 38%,
      color-mix(in srgb, var(--page) 62%, transparent) 58%,
      color-mix(in srgb, var(--page) 30%, transparent) 76%,
      color-mix(in srgb, var(--page) 9%, transparent) 90%,
      transparent
    );
    z-index: 3;
    pointer-events: none;
  }
  .beside .topfade,
  .beside .veil,
  .beside .docked {
    right: 420px;
  }
  header {
    position: fixed;
    top: var(--top);
    left: 16px;
    right: 16px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 8px;
    z-index: 5;
    color: #f1efeb;
    --fg: #f1efeb;
  }
  .beside header {
    right: 436px;
  }
  header .name {
    flex: 1;
    font-weight: 600;
    font-size: var(--t-label);
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .right {
    display: flex;
    gap: 8px;
  }
  /* A phone's width holds the way back, the three pages and three tools. */
  @media (max-width: 599px) {
    header,
    .right {
      gap: clamp(3px, 1.6vw, 6px);
    }
    header .rnd {
      width: 40px;
      height: 40px;
    }
    header .seg {
      font-size: var(--t-small);
      padding: 3px;
    }
    header .seg > button {
      padding: 7.5px clamp(6px, 2.6vw, 11px);
    }
  }
  /* Two taps are for the voice, not for zooming. Two fingers still zoom. */
  article {
    touch-action: manipulation;
  }
  article,
  .pad {
    max-width: 660px;
    margin: 0 auto;
    padding: calc(var(--top) + 76px) 24px calc(var(--bot) + 250px);
    overflow-wrap: break-word;
  }
  .pad {
    padding-inline: 20px;
    padding-bottom: 40px;
  }
  article h1 {
    font-size: var(--t-title);
    line-height: 1.05;
    margin-bottom: 18px;
  }
  article p,
  article h2,
  article blockquote {
    margin-bottom: 0.7em;
    hyphens: auto;
    /* Keeps the selection highlight to the paragraph, not out to the window's edges. */
    position: relative;
    scroll-margin-top: calc(var(--top) + 80px);
  }
  article h2 {
    font-size: 1.15em;
  }
  blockquote {
    padding-left: 1em;
    border-left: 2px solid var(--line);
  }
  article :global(.li) {
    padding-left: 1em;
  }
  article img {
    display: block;
    max-width: 100%;
    margin: 1em auto;
    border-radius: 8px;
  }
  .length {
    display: flex;
    gap: 20px;
    font-family: 'Inter Variable';
    font-size: var(--t-label);
    margin-bottom: 18px;
  }
  .length button {
    opacity: 0.55;
  }
  .length button.on {
    opacity: 1;
    font-weight: 600;
  }
  .lossy {
    font-family: 'Inter Variable';
    font-size: var(--t-small);
  }
  .waiting {
    animation: wait 1.8s ease-in-out infinite;
  }
  @keyframes wait {
    50% {
      opacity: 0.5;
    }
  }
  .turn {
    display: flex;
    justify-content: space-between;
    gap: 10px;
    margin-top: 32px;
    font-family: 'Inter Variable';
  }
  .turn button {
    color: inherit;
    box-shadow: inset 0 0 0 1px color-mix(in srgb, currentColor 26%, transparent);
  }
  .docked {
    position: fixed;
    left: 0;
    right: 0;
    bottom: var(--rest);
    padding: 0 16px;
    max-width: 560px;
    margin: 0 auto;
    z-index: 6;
  }
  .astray {
    position: absolute;
    bottom: calc(100% + 10px);
    left: 0;
    right: 0;
    display: flex;
    justify-content: center;
    gap: 8px;
    pointer-events: none;
  }
  .astray button {
    pointer-events: auto;
    height: 40px;
    padding: 0 16px;
    border-radius: 20px;
    font-size: var(--t-small);
    font-weight: 600;
    white-space: nowrap;
    color: #f1efeb;
    background: rgba(30, 30, 32, 0.94);
  }
  .hang {
    position: fixed;
    z-index: 20;
    filter: drop-shadow(0 18px 36px rgba(0, 0, 0, 0.6));
  }
  .pop {
    padding: 6px;
    border-radius: 20px;
    background: #262629;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.12);
    color: #f1efeb;
  }
  .pop button {
    display: flex;
    align-items: center;
    gap: 13px;
    width: 100%;
    height: 46px;
    padding: 0 14px;
    border-radius: 14px;
    font-size: var(--t-text);
    text-align: left;
    transition: background-color 0.15s;
  }
  .pop button :global(svg) {
    color: #c9c6c0;
  }
  .pop button:active,
  .pop button:focus-visible {
    background: rgba(255, 255, 255, 0.1);
  }
  @media (hover: hover) {
    .pop button:hover {
      background: rgba(255, 255, 255, 0.1);
    }
  }
  .pop .marks {
    display: flex;
    height: 48px;
    padding: 0 3px 2px;
  }
  .pop .marks button {
    flex: 1;
    display: grid;
    place-items: center;
    height: 100%;
    padding: 0;
    background: none;
  }
  .marks button::before {
    content: '';
    width: 26px;
    height: 26px;
    border-radius: 13px;
    background: var(--c);
    transition: transform 0.16s var(--ease-out), box-shadow 0.16s;
  }
  .marks .on::before {
    box-shadow: 0 0 0 3px #262629, 0 0 0 5px #f1efeb;
  }
  .marks button:focus-visible::before {
    box-shadow: 0 0 0 3px #262629, 0 0 0 5px rgba(255, 255, 255, 0.5);
  }
  .marks button:active::before {
    transform: scale(0.88);
  }
  @media (hover: hover) {
    .marks button:hover::before {
      transform: scale(1.12);
    }
  }
  .pop .bad {
    position: relative;
    margin-top: 11px;
  }
  .pop .bad,
  .pop .bad :global(svg) {
    color: #ff7d6b;
  }
  .pop .bad::before {
    content: '';
    position: absolute;
    left: 14px;
    right: 14px;
    top: -6px;
    height: 1px;
    background: rgba(255, 255, 255, 0.1);
  }
  .looks {
    padding: 6px 8px;
  }
  /* Two rings where a finger came down: twice, as it is asked to. */
  .spot {
    position: fixed;
    z-index: 19;
    pointer-events: none;
  }
  .spot i {
    position: absolute;
    left: -28px;
    top: -28px;
    width: 56px;
    height: 56px;
    border-radius: 50%;
    box-shadow: inset 0 0 0 2px color-mix(in srgb, var(--acc) 80%, transparent);
    opacity: 0;
    animation: ring 0.7s var(--ease-out) 2;
  }
  .spot i + i {
    animation-delay: 0.18s;
  }
  .spot.done i {
    animation-iteration-count: 1;
    background: color-mix(in srgb, var(--acc) 22%, transparent);
  }
  @keyframes ring {
    from {
      transform: scale(0.25);
      opacity: 1;
    }
    to {
      transform: scale(1);
      opacity: 0;
    }
  }
  .twice {
    position: fixed;
    z-index: 20;
    transform: translate(-50%, calc(-100% - 40px));
    display: flex;
    align-items: center;
    gap: 11px;
    height: 46px;
    padding: 0 18px 0 14px;
    border-radius: 23px;
    font-size: var(--t-small);
    font-weight: 600;
    white-space: nowrap;
    color: #f1efeb;
    background: rgba(30, 30, 32, 0.96);
    pointer-events: none;
  }
  .twice.under {
    transform: translate(-50%, 40px);
  }
  .twice span {
    position: relative;
    width: 20px;
    height: 20px;
  }
  .twice i {
    position: absolute;
    inset: 0;
    border-radius: 50%;
    box-shadow: inset 0 0 0 2px var(--acc);
  }
  .twice i + i {
    inset: 6px;
    background: var(--acc);
    animation: tap 1.1s ease-in-out infinite;
  }
  /* Two quick presses, then a rest. */
  @keyframes tap {
    0%, 30%, 60%, 100% {
      transform: none;
    }
    15%, 45% {
      transform: scale(0.45);
    }
  }
  .sizes {
    display: flex;
    align-items: center;
    gap: 12px;
    background: rgba(255, 255, 255, 0.07);
    border-radius: 26px;
    margin-bottom: 16px;
    padding: 6px 10px 6px 18px;
  }
  .sizes input {
    flex: 1;
    min-width: 0;
    appearance: none;
    height: 40px;
    background: linear-gradient(90deg, var(--fg) var(--at), rgba(255, 255, 255, 0.18) var(--at)) center / 100% 4px no-repeat;
  }
  .sizes input::-webkit-slider-thumb {
    appearance: none;
    width: 20px;
    height: 20px;
    border-radius: 10px;
    background: #fff;
  }
  .sizes input::-moz-range-thumb {
    width: 20px;
    height: 20px;
    border: 0;
    border-radius: 10px;
    background: #fff;
  }
  .sizes output {
    min-width: 42px;
    font-size: var(--t-small);
    font-variant-numeric: tabular-nums;
  }
  .sizes button {
    width: 40px;
    height: 40px;
    display: grid;
    place-items: center;
  }
  .sizes button:disabled {
    opacity: 0.35;
  }
  .swatches {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 9px;
  }
  .swatches button {
    height: 92px;
    border-radius: 20px;
    background: var(--page);
    color: var(--ink);
    font-size: var(--t-note);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.14);
  }
  .swatches button.on {
    box-shadow: 0 0 0 2px #f1efeb;
  }
  .swatches span {
    font-size: var(--t-sub);
  }
  .look-night {
    --page: #000;
    --ink: #f1efeb;
  }
  .look-paper {
    --page: #f7f5f1;
    --ink: #181715;
  }
  .look-sand {
    --page: #ece0c6;
    --ink: #33291c;
  }
  .look-dusk {
    --page: #25262b;
    --ink: #c9c9cf;
  }
  .look-clear {
    --page: #fff;
    --ink: #000;
  }
  .look-strong {
    --page: #fff;
    --ink: #000;
  }
  .look-strong .lit {
    font-weight: 750;
  }
  .book.look-strong article {
    font-weight: 650;
  }
  .book.look-paper,
  .book.look-sand,
  .book.look-clear,
  .book.look-strong {
    --line: rgba(0, 0, 0, 0.14);
    --ul: #e2a100;
  }
  /* Light pages have light controls, or the title and buttons cannot be seen. */
  .book:is(.look-paper, .look-sand, .look-clear, .look-strong) header {
    color: var(--ink);
    --fg: var(--ink);
    --glo: rgba(255, 255, 255, 0.66);
    --sel: rgba(0, 0, 0, 0.09);
    --mut: rgba(0, 0, 0, 0.58);
  }
  .quiet {
    position: fixed;
    z-index: 1;
    top: calc(var(--top) + 18px);
    left: 0;
    right: 0;
    text-align: center;
    font-size: var(--t-small);
    color: var(--mut);
    opacity: 0;
    pointer-events: none;
    transition: opacity 200ms cubic-bezier(0.23, 1, 0.32, 1);
  }
  .beside .quiet {
    right: 420px;
  }
  .plain .quiet {
    opacity: 1;
  }
  header,
  .docked {
    transition:
      opacity 200ms cubic-bezier(0.23, 1, 0.32, 1),
      visibility 200ms;
  }
  .plain header,
  .plain .docked {
    opacity: 0;
    visibility: hidden;
  }
  /* A page turned down: a veil that lets every touch through, under the panels. */
  .dim {
    position: fixed;
    inset: 0;
    background: #000;
    pointer-events: none;
    z-index: 4;
  }
  .pick {
    display: flex;
    justify-content: space-around;
    border-radius: 24px;
    background: rgba(255, 255, 255, 0.07);
    padding: 4px;
    margin-bottom: 14px;
  }
  .pick button {
    flex: 1;
    height: 40px;
    display: grid;
    place-items: center;
    border-radius: 20px;
    opacity: 0.5;
  }
  .pick button.on {
    opacity: 1;
    background: rgba(255, 255, 255, 0.1);
  }
  .bright {
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 0 6px;
    margin-bottom: 18px;
  }
  .bright input {
    flex: 1;
    accent-color: var(--fg);
  }
  /* Pages. */
  .paged .column {
    height: 100dvh;
    overflow: hidden;
  }
  .paged article {
    --gap: 48px;
    box-sizing: border-box;
    height: 100dvh;
    overflow: hidden;
    padding-bottom: calc(var(--bot) + 204px);
  }
  .paged .flow {
    position: relative;
    height: 100%;
    column-count: 1;
    column-gap: var(--gap);
    column-fill: auto;
    transition: transform 0.28s var(--ease-out);
  }
  .paged img {
    max-height: 50dvh;
    break-inside: avoid;
  }
  .paged .turn button:not(.btn:not(.g)) {
    display: none;
  }
  @media (min-width: 900px) {
    .paged:not(.beside) article {
      --gap: 112px;
      max-width: 1100px;
      padding-inline: 56px;
    }
    .paged:not(.beside) .flow {
      column-count: 2;
    }
  }
  @media (max-height: 560px) and (min-width: 640px) {
    .paged article {
      padding-bottom: calc(var(--bot) + 150px);
    }
  }
  .left {
    position: fixed;
    z-index: 3;
    bottom: calc(var(--bot) + 14px);
    left: 0;
    right: 0;
    text-align: center;
    font-size: var(--t-small);
    color: var(--mut);
    pointer-events: none;
    opacity: 0;
    transition: opacity 200ms cubic-bezier(0.23, 1, 0.32, 1);
  }
  .beside .left {
    right: 420px;
  }
  .plain .veil {
    transform: translateY(calc(100% - 96px));
  }
  .plain .left {
    opacity: 1;
  }
  .looks .turns {
    margin-top: 10px;
    padding: 6px 2px 6px 6px;
    white-space: nowrap;
  }
</style>
