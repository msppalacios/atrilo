// One audio element for the whole app, fed by a stream the server makes.
import Hls from 'hls.js/light'
import { alone, ambient, quiet } from './ambient.svelte'
import { ApiError, get, patience, post, put } from './api'
import { holding, load, signature } from './offline.svelte'
import { app, coverURL } from './app.svelte'
import { fetched } from './download'
import { finish } from './finish'
import { at } from './base'
import { heard, take, untake } from './spent'
import { oops } from './toast.svelte'
import type { Chapter, FullBook, Mark } from './types'

export const player = $state({
  book: null as FullBook | null,
  playing: false,
  loading: false,
  /** Block and words being spoken. */
  block: -1,
  /** The paragraph being spoken as the page numbers it: the block, or in short
   * the shortened paragraph that stands for it. */
  line: -1,
  from: -1,
  to: -1,
  /** Where reading is to begin, until the voice is heard there. */
  aim: null as (Spot & { book: number; block: number }) | null,
  /** Sleep timer end, in ms since the epoch, or 0. */
  sleep: 0,
  /** Block to stop before, for "end of chapter", or 0. */
  until: 0,
})

/** Words of a paragraph, as the page numbers it. */
export type Spot = { line: number; from: number; to: number }

const audio = new Audio()
audio.preload = 'auto'
let hls: Hls | null = null
let session = ''
let marks: Mark[] = []
let done = false
let start = 0
let turn = 0
let saved = -1
/** Whether what plays is the book in short. */
let short = false
/** The soundscape mixed into the stream now loaded. */
let mixed = ''
/** The file of one's own recording now loaded, or ''. */
let file = ''
let timer: ReturnType<typeof setInterval> | undefined

// Two ways to play a stream: the page fetches it, or the system's own player
// does. The system's keeps going on a phone with its screen locked, but gives up
// if the first sentence takes 20 seconds. So phones start with the system's and
// computers with the page's, and each has the other to turn to.
type Way = 'page' | 'system'
const handheld = /iPhone|iPad|iPod/.test(navigator.userAgent) || (/Mac/.test(navigator.userAgent) && navigator.maxTouchPoints > 1)
function streaming(): Way[] {
  const list: Way[] = []
  if (Hls.isSupported()) list.push('page')
  if (audio.canPlayType('application/vnd.apple.mpegurl')) handheld ? list.unshift('system') : list.push('system')
  return list.length ? list : ['system']
}

// Whether what is about to play was paused.
let held = false

/** Loads a stream one way, and settles once it is heard or cannot be. */
function begin(way: Way, url: string): Promise<void> {
  hls?.destroy()
  hls = null
  held = false
  if (way === 'system') {
    audio.src = url
    audio.playbackRate = Number(app.settings.speed ?? 1)
    return audio.play()
  }
  // The first sentence can take a while: the server is still making it.
  const patient = { maxTimeToFirstByteMs: 100_000, maxLoadTimeMs: 120_000, timeoutRetry: null, errorRetry: null }
  const mine = (hls = new Hls({ startPosition: 0, manifestLoadPolicy: { default: patient }, playlistLoadPolicy: { default: patient } }))
  return new Promise<void>((heard, not) => {
    let going = false
    mine.on(Hls.Events.ERROR, (_, e) => {
      if (!e.fatal || hls !== mine) return
      const why = new Error(`${e.details}${e.response?.code ? ' ' + e.response.code : ''}`)
      if (going) fail(new Error('Playing stopped. Try again.'), why.message)
      else not(why)
    })
    mine.loadSource(url)
    mine.attachMedia(audio)
    audio.playbackRate = Number(app.settings.speed ?? 1)
    audio.play().then(() => ((going = true), heard()), not)
  })
}

function teardown() {
  if (file === 'saved') URL.revokeObjectURL(audio.src)
  hls?.destroy()
  hls = null
  clearInterval(timer)
  timer = undefined
  marks = []
  done = false
  session = ''
  file = ''
}

const recorded = (b: FullBook | null) => b?.format === 'audio'

/** The chapter holding a second of a recording. */
const chapterAt = (b: FullBook, second: number) => Math.max(0, b.chapters.findLastIndex((c) => c.first <= second))

// A recording's place is a second; a chapter is a stretch of one file.
function playRecording(book: FullBook, second: number) {
  second = Math.max(0, Math.min(second, book.blocks - 1))
  const n = chapterAt(book, second)
  const track = book.tracks![n]
  const offset = track.start + second - book.chapters[n].first
  if (file !== track.file || player.book?.id !== book.id) {
    turn++
    teardown()
    player.book = book
    player.loading = true
    file = track.file
    audio.src = at(`/api/books/${book.id}/audio/${n}`)
  }
  player.block = player.line = second
  player.from = player.to = -1
  audio.currentTime = offset
  audio.playbackRate = Number(app.settings.speed ?? 1)
  audio.play().catch((e) => e.name !== 'AbortError' && fail(new Error('This recording cannot be played here.')))
  metadata()
}

function followRecording(book: FullBook) {
  const t = audio.currentTime
  const i = book.tracks!.findLastIndex((x) => x.file === file && x.start <= t + 0.25)
  if (i < 0) return
  const c = book.chapters[i]
  const second = Math.min(book.blocks - 1, c.first + Math.floor(t - book.tracks![i].start))
  const turned = chapterAt(book, player.block) !== i
  player.block = second
  if (turned) metadata()
  if (Math.abs(second - saved) >= 5) {
    saved = second
    book.position = second
    save(second, !audio.paused)
  }
}

export async function play(book: FullBook, block: number) {
  if (recorded(book)) return playRecording(book, block)
  if (player.aim?.book !== book.id || player.aim.block !== block) player.aim = null
  const aim = player.aim
  const mine = ++turn
  teardown()
  player.book = book
  player.loading = true
  player.block = block
  player.line = player.from = player.to = -1
  start = block
  idle = 0
  clearTimeout(primer)
  // Unlock audio while still inside the tap.
  audio.play().catch(() => {})
  // What is saved on this device is the full text: in short it is only for
  // when there is no connection.
  let here = holding(book.id, block)
  if (here && book.short) {
    if (navigator.onLine) here = undefined
    else book.short = false
  }
  short = !!book.short
  try {
    const own = here ? await get<Record<string, string>>(`/books/${book.id}/reading`).catch(() => ({})) : {}
    if (mine !== turn) return
    // A saved chapter is used when it sounds as chosen, or nothing else can.
    if (here && (!navigator.onLine || here.sig === signature({ ...app.settings, sound: under(), ...own }))) return await playSaved(here.key, block, mine)
    // Pressed while the voice is still on its way: play once it is here.
    await fetched()
    if (mine !== turn) return
    watchStart()
    const { id } = await post<{ id: string }>('/play', { book: book.id, block, sound: (mixed = under()), short, line: aim?.line, word: aim?.from }, patience.long)
    if (mine !== turn) return
    session = id
    const url = at(`/api/play/${id}/index.m3u8`)
    const ways = streaming()
    for (const [i, way] of ways.entries()) {
      try {
        await begin(way, url)
        break
      } catch (e) {
        if (mine !== turn) return
        // Paused before it had begun. An abort nobody asked for is the system's
        // player going down, and there is another way to play.
        const paused = held && e instanceof DOMException && e.name === 'AbortError'
        // The library may know better: the voice itself failed, whichever way it is played.
        if (paused || i === ways.length - 1 || (await trouble())) throw e
        if (mine !== turn) return
        note(`playing by ${way}: ${told(e)}; trying ${ways[i + 1]}`)
      }
    }
    if (mine !== turn) return
    timer = setInterval(poll, 1500)
    poll()
    metadata()
  } catch (e) {
    if (mine !== turn) return
    // Something paused it before it had begun: a cancel, not a failure.
    if (held && e instanceof DOMException && e.name === 'AbortError') return stop()
    if (here && e instanceof ApiError && e.status === 0) return await playSaved(here.key, block, mine).catch(fail)
    const why = await trouble()
    if (mine !== turn) return
    fail(why ? new Error(why) : e instanceof ApiError ? e : new Error('Playing did not start. Try again.'), told(e))
  }
}

async function playSaved(key: string, block: number, mine: number) {
  const chapter = await load(key)
  if (mine !== turn) return
  if (!chapter) throw new Error('That chapter is no longer on this device.')
  short = false
  marks = chapter.marks
  done = true
  start = chapter.first
  file = 'saved'
  audio.src = URL.createObjectURL(chapter.blob)
  const word = player.aim?.from ?? 0
  audio.currentTime = chapter.marks.find((m) => m.b > block || (m.b === block && m.t > word))?.s ?? 0
  audio.playbackRate = Number(app.settings.speed ?? 1)
  await audio.play()
  metadata()
}

const told = (e: unknown) => (e instanceof Error ? `${e.name} ${e.message}` : String(e))
/** What the library says went wrong with the stream, or ''. */
const trouble = () => (session ? get<{ error?: string }>(`/play/${session}/marks`).then((r) => r.error ?? '', () => '') : Promise.resolve(''))
// Written to the library's log, so a failure can be looked up afterwards.
function note(text: string) {
  const why = audio.error ? `media error ${audio.error.code} ${audio.error.message}` : `ready ${audio.readyState}, network ${audio.networkState}`
  post('/problem', { text: `${text} (${why})` }).catch(() => {})
}

function fail(e: unknown, detail = '') {
  note(`playing: ${e instanceof Error ? e.message : e}${detail && ` ${detail}`}`)
  stop()
  oops(e)
}

export function stop() {
  turn++
  teardown()
  audio.pause()
  audio.removeAttribute('src')
  audio.load()
  player.playing = player.loading = false
  player.block = player.line = player.from = player.to = -1
  player.sleep = 0
  player.until = 0
}

async function poll() {
  if (!session || done) return
  const mine = turn
  try {
    const res = await get<{ marks: Mark[] | null; done: boolean; error?: string }>(`/play/${session}/marks?from=${marks.length}`)
    if (mine !== turn) return
    marks.push(...(res.marks ?? []))
    done = res.done
    if (res.error) fail(new Error(res.error))
  } catch {
    // The next tick tries again.
  }
}

/** Where in the book a mark is. */
const place = (m: Mark) => (short ? (m.a ?? 0) : m.b)

function follow() {
  if (!audio.paused && audio.readyState > 2) {
    heard()
    // A long paragraph is still time listened.
    if (saved >= 0 && player.book && Date.now() - sentAt > 60_000) save(saved, true)
  }
  if (player.sleep && Date.now() > player.sleep) {
    player.sleep = 0
    audio.pause()
  }
  // A recording counts seconds, a read book blocks; both stop before `until`.
  if (player.until && player.block >= player.until) {
    player.until = 0
    audio.pause()
  }
  if (recorded(player.book)) return followRecording(player.book!)
  const t = audio.currentTime
  let lo = 0
  let hi = marks.length
  while (lo < hi) {
    const mid = (lo + hi) >> 1
    if (marks[mid].s <= t) lo = mid + 1
    else hi = mid
  }
  const m = marks[lo - 1]
  if (m) {
    const b = place(m)
    player.aim = null
    player.block = b
    player.line = m.b
    player.from = m.f
    player.to = m.t
    if (b !== saved && player.book) {
      saved = b
      player.book.position = b
      save(b, !audio.paused)
    }
  }
}

let sentAt = 0
// Saves the place. A library on this computer may answer that its menu asked
// for a pause.
function save(block: number, playing: boolean) {
  sentAt = Date.now()
  const spent = take()
  put<{ pause?: boolean }>(`/books/${player.book!.id}/position`, { block, playing, spent }, patience.short).then(
    (r) => r?.pause && audio.pause(),
    () => untake(spent),
  )
}

let frame = 0
const animate = () => {
  follow()
  frame = requestAnimationFrame(animate)
}

/** The soundscape to mix under the voice, or ''. */
const under = () => (alone.off ? '' : (app.settings.sound ?? ''))

/** Whether anything is heard: the waves of the soundscape buttons roll while it is. */
export const noisy = () => !!alone.id || player.playing

/** Whether a soundscape is heard, on its own or under the voice. */
export const sounding = () => !!alone.id || (player.playing && !recorded(player.book) && !!under())

// The voice is paused, not the soundscape: it goes on by itself. Called within
// the press, or a phone does not let it start.
function handOver() {
  const sound = under()
  if (player.playing && !recorded(player.book) && sound) ambient(sound).catch(() => {})
  audio.pause()
}

// A soundscape heard on its own goes on until the voice, with its own copy of it, is
// heard. A recording has no such copy: it plays beside the soundscape.
audio.addEventListener('playing', () => {
  if (!recorded(player.book)) quiet(1)
  player.playing = true
  player.loading = false
  cancelAnimationFrame(frame)
  animate()
})
audio.addEventListener('pause', () => {
  held = true
  if (player.playing && player.book && saved >= 0) save(saved, false)
  player.playing = false
  cancelAnimationFrame(frame)
})
// It also comes before there is a stream, while play is already waiting for one.
audio.addEventListener('waiting', () => (session || file) && (player.loading = true))
// Never a silent wait: if nothing is heard for this long, say so.
let stall: ReturnType<typeof setTimeout>
audio.addEventListener('playing', () => clearTimeout(stall))
export function watchStart() {
  clearTimeout(stall)
  const mine = turn
  stall = setTimeout(() => mine === turn && player.loading && fail(new Error('No sound arrived. Try again.')), 90_000)
}
// Frames stop when the screen is off; this keeps the place and the timer going.
audio.addEventListener('timeupdate', () => document.hidden && follow())
audio.addEventListener('ended', () => {
  const book = player.book
  const last = marks.at(-1)
  player.playing = false
  if (recorded(book)) {
    // On to the next file, if there is one.
    const next = book!.tracks!.findIndex((x, i) => i > chapterAt(book!, player.block) && x.file !== file)
    if (next >= 0) playRecording(book!, book!.chapters[next].first)
    else {
      stop()
      finish(book!.of || book!.id)
    }
    return
  }
  const next = book && last ? following(book, place(last)) : 0
  if (player.until && last && next >= player.until) {
    stop()
    return
  }
  if (book && last && next < book.blocks && place(last) >= start) play(book, next)
  else {
    stop()
    if (book && last && next >= book.blocks) finish(book.of || book.id)
  }
})

/** The block to go on from after one. In short a stream ends with a chapter. */
function following(book: FullBook, block: number) {
  if (!short) return block + 1
  const c = book.chapters.findLast((c) => c.first <= block)
  return c ? c.first + c.count : book.blocks
}

// The voice is made ready before anyone asks for it, so play is answered at
// once. After a few places nobody listened from, it is left alone.
let primer: ReturnType<typeof setTimeout>
let idle = 0
export function prepare(book: FullBook | { id: number; format: string; short?: boolean }, block: number, wait = 0, spot?: Spot) {
  clearTimeout(primer)
  if (book.format === 'audio' || player.playing || player.loading || idle >= 4 || !navigator.onLine) return
  primer = setTimeout(() => {
    if (player.playing || player.loading) return
    idle++
    post(`/books/${book.id}/ready`, { block, short: !!book.short, line: spot?.line, word: spot?.from }).catch(() => {})
  }, wait)
}

/** Minutes left on the sleep timer, or 0. */
export const sleepLeft = () => (player.sleep ? Math.max(1, Math.round((player.sleep - Date.now()) / 60000)) : 0)

let bed: ReturnType<typeof setTimeout>

/** Sets the sleep timer: minutes from now, the end of this chapter, or off (0). */
export function sleepFor(choice: number | 'chapter', c?: Chapter) {
  clearTimeout(bed)
  if (typeof choice === 'number' && choice) bed = setTimeout(() => quiet(3), choice * 60000 + 1000)
  player.sleep = typeof choice === 'number' && choice ? Date.now() + choice * 60000 : 0
  if (choice !== 'chapter') c = undefined
  player.until = c ? c.first + c.count : 0
}

/** Pauses what is playing, or stops waiting for it. */
export const pause = () => (player.loading && !player.playing ? stop() : audio.pause())

export function toggle() {
  // Pressed while the voice is still starting: stop waiting for it.
  if (player.loading && !player.playing) return stop()
  if (audio.paused) {
    // A stream left for long is gone from the server; start again from the same place.
    if (!session && !file && player.book) play(player.book, player.block)
    // The soundscape changed while it was paused: the stream is made again.
    else if (session && mixed !== under() && player.book) again()
    else audio.play().catch(() => player.book && play(player.book, player.block))
  } else handOver()
}

/** Makes the stream again, from the word the voice had reached. */
function again() {
  const book = player.book!
  const block = Math.max(player.block, 0)
  if (player.from >= 0) player.aim = { line: player.line, from: player.from, to: player.to, book: book.id, block }
  play(book, block)
}

/** Pauses or resumes the soundscape, and leaves the voice as it is. */
export function toggleSound() {
  const sound = app.settings.sound ?? alone.id
  if (sounding()) {
    alone.off = true
    if (alone.id) quiet(0.6)
    else restart()
    return
  }
  if (!sound) return
  alone.off = false
  // Under a voice that reads, it goes back into the voice.
  if (player.playing && !recorded(player.book)) restart()
  else ambient(sound).catch(oops)
}

export function skip(seconds: number) {
  if (recorded(player.book)) return playRecording(player.book!, player.block + seconds)
  const end = audio.seekable.length ? audio.seekable.end(audio.seekable.length - 1) : audio.duration
  audio.currentTime = Math.max(0, Math.min(audio.currentTime + seconds, end - 0.5))
  follow()
}

/** Moves the voice to where the reader went in the book it is reading: at once
 * while it reads, or from there when play is next pressed. */
export function goTo(book: FullBook, block: number, spot?: Spot) {
  const aim = spot ? { ...spot, book: book.id, block } : null
  player.aim = null
  if (player.book?.id === book.id && player.block >= 0) {
    if (spot && within(spot)) return
    if (player.playing || player.loading) {
      player.aim = aim
      return void play(book, block)
    }
    stop()
  }
  player.aim = aim
}

/** Moves to words the stream already holds, if it does. */
function within(spot: Spot) {
  if (player.loading || !audio.seekable.length) return false
  const m = marks.find((m) => m.b === spot.line && m.t > spot.from)
  if (!m || m.f > spot.from || m.s > audio.seekable.end(audio.seekable.length - 1) - 1) return false
  // A hair past its start, or the word before is taken for it.
  audio.currentTime = m.s + 0.01
  follow()
  return true
}

/** Starts the stream again, after the voice or sound changed. */
export function restart() {
  if (!player.book || !(session || file === 'saved') || recorded(player.book)) return
  if (player.playing || player.loading) return again()
  // Paused: stay quiet. The next play makes it again as now chosen.
  turn++
  teardown()
  audio.removeAttribute('src')
  audio.load()
}

export function setSpeed(speed: number) {
  audio.playbackRate = speed
}

function metadata() {
  if (!('mediaSession' in navigator) || !player.book) return
  const b = player.book
  navigator.mediaSession.metadata = new MediaMetadata({
    title: b.chapters.findLast((c) => c.first <= player.block)?.title || b.title,
    artist: b.author,
    album: b.title,
    // Android puts this picture on the lock screen and the notification.
    artwork: [b.cover ? { src: coverURL(b.id) } : { src: at('/icon-512.png'), sizes: '512x512', type: 'image/png' }],
  })
  const actions: [MediaSessionAction, () => void][] = [
    ['play', toggle],
    ['pause', handOver],
    ['seekbackward', () => skip(-15)],
    ['seekforward', () => skip(15)],
  ]
  for (const [name, f] of actions) navigator.mediaSession.setActionHandler(name, f)
}

// The desktop app's window was put away but the library stays reachable.
addEventListener('atrilo-hidden', () => (quiet(), stop()))
