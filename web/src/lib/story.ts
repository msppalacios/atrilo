// The story told on the first visit, drawn for any moment of its 39 seconds: a
// book reads, answers, keeps a line, and a long chapter comes out short. The same
// moment always looks the same, so it can be stopped, resumed and jumped through.
import { inks } from './marks'
import { light } from './light'

export const PAGES = [
  { at: 0, title: 'Your books talk back.', line: 'Press play. The page follows the voice.' },
  { at: 10.5, title: 'Stop and ask.', line: 'Answers come from what you have read. Needs a chat model.' },
  { at: 19, title: 'Keep what matters.', line: 'Answers and highlights, in one place.' },
  { at: 28, title: 'Short on time?', line: 'Non-fiction chapters at about half the length. Needs a chat model.' },
]
export const END = 39
/** When the voice starts to read, and when it starts to answer. */
export const READS = 6.1
export const ANSWERS = 16.1
// When each word of the recording starts, in seconds.
const STARTS = [0.35, 0.575, 0.775, 1.775, 1.975, 2.25, 3.075, 3.4, 3.625, 3.875]

const MOBY = ['#032234', '#163c53', '#fe8a60', '#ffbe9e']
const clamp = (v: number) => Math.max(0, Math.min(1, v))
const io = (x: number) => (x < 0.5 ? 4 * x * x * x : 1 - Math.pow(-2 * x + 2, 3) / 2)
const k = (t: number, a: number, b: number) => io(clamp((t - a) / (b - a)))
const lin = (t: number, a: number, b: number) => clamp((t - a) / (b - a))
const lerp = (a: number, b: number, x: number) => a + (b - a) * x
const icon = (d: string) => `<svg viewBox="0 0 24 24"><path d="${d}"/></svg>`
const back = icon('m15 18-6-6 6-6')
const tool = (d: string) => `<span class="rnd gl">${icon(d)}</span>`
const list = 'M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01', aa = 'M3 17 7 7l4 10M4.500 14h5M14 17l3-7 3 7M15 15h4', mark = 'm19 21-7-4-7 4V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z', quote = 'M5 7h4v5c0 3-1.500 4.500-4 5M5 7v5h4M15 7h4v5c0 3-1.500 4.500-4 5M15 7v5h4', panel = 'M4 3h16a1 1 0 0 1 1 1v16a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1zM15 3v18'
const seg = (on: string) => `<span class="gl" style="display:flex;padding:4px;border-radius:24px;margin-left:8px">${['Read', 'Chat', 'Kept'].map((x) => `<span style="padding:8px 17px;border-radius:20px;${x === on ? 'background:rgba(255,255,255,.15)' : 'color:#99968f'}">${x}</span>`).join('')}</span>`

type Drawn = HTMLElement & { style: any }

/** Sets the story up in `root` and gives what draws a moment of it and what fits it to its room. */
export function story(root: HTMLElement, m: boolean) {
  const $ = <T extends HTMLElement = Drawn>(selector: string) => root.querySelector(selector) as T & Drawn
  const html = (el: HTMLElement & { was?: string }, text: string) => {
    if (el.was !== text) el.innerHTML = el.was = text
  }
  // It is drawn at one size, W by SH, and scaled by Z to the room there is.
  let W = 1280
  let SH = 612
  let Z = 1
  let d = 1.5
  const place = (el: Element) => {
    const r = el.getClientRects()[0], s = $('.s-stage').getBoundingClientRect()
    return { left: (r.left - s.left) / Z, top: (r.top - s.top) / Z }
  }

  // The page of the first book.
  const first = 'Call me Ishmael. Some years ago—never mind how long precisely—having little or no money in my purse, and nothing particular to interest me on shore, I thought I would sail about a little and see the watery part of the world. It is a way I have of driving off the spleen and regulating the circulation.'
  const second = 'Whenever I find myself growing grim about the mouth; whenever it is a damp, drizzly November in my soul; whenever I find myself involuntarily pausing before coffin warehouses, and bringing up the rear of every funeral I meet, then I account it high time to get to sea as soon as I can.'
  const words = first.split(' ')
  const u0 = words.indexOf('driving'), u1 = u0 + 4
  $('.s-col').innerHTML = `<h1 class="disp">Loomings</h1><p>${words.map((w) => `<span class="w">${w}</span>`).join(' ')}</p><p>${second.split(' ').map((w) => `<span class="r">${w}</span>`).join(' ')}</p>`
  const ws = [...root.querySelectorAll<HTMLElement>('.w')]
  const answer = 'To shake off a dark mood. Ishmael says that whenever everything turns grim, going to sea is what keeps trouble away.'
  const question = 'Why does Ishmael go to sea?'
  $('.s-k1 .t').textContent = answer

  // An invented non-fiction chapter, long, and the same chapter at about half.
  const long = [
    'Most plans do not fail on the first day. The first day is easy, because it is new and everyone is watching, including you. They fail on an ordinary Tuesday, when nothing is wrong and nothing is interesting either.',
    'On that Tuesday the plan has to compete with a late meeting, a bad night of sleep and the small wish to do nothing at all. A plan sized for your best day loses that contest nearly every time.',
    'So size it for your worst. Pick an amount so small that skipping it would feel silly: one page, five minutes, a single line in a notebook. It will look useless written down. That is the point.',
    'A small amount is not there to get the work done. It is there to keep the appointment. Someone who reads one page every night is still a reader on the nights when the page is all there is.',
    'People object that one page changes nothing. On its own it does not. But the night you sit down for one page is often the night you read twelve, and you would have read none if twelve had been the rule.',
    'There is a second reason. A missed day is easy to repair when the target is tiny. There is no backlog to clear and no guilt to work through. You simply do the small thing again.',
    'Let the amount grow only when it has become boring to do so little. Raise it by a step you barely notice. If you start missing days again, you raised it too far, and going back down is not a defeat.',
    'The habit of showing up comes first. The amount can grow later, and it usually does without being asked.',
  ]
  const brief = [
    'Plans rarely fail on the first day. They fail on a dull Tuesday, when they have to compete with tiredness and everything else.',
    'Size the plan for your worst day: an amount so small that skipping it would feel silly. Its job is to keep the appointment, not to finish the work.',
    'A tiny target is easy to return to after a miss, and often leads to more. Raise it slowly, and lower it again if you start missing days.',
  ]
  const spans = (p: string) => p.split(' ').map((w: string) => `<span>${w}</span>`).join(' ')
  $('.s-long').innerHTML = long.map((p) => `<p>${spans(p)}</p>`).join('')
  $('.s-brief').innerHTML = brief.map((p) => `<p>${spans(p)}</p>`).join('') + '<p class="note">Shortened by a model. Details are lost, and it can be wrong.</p>'


  // The light: words smeared the way a voice moves through them.
  const big = $<HTMLCanvasElement>('.s-big'), sharp = $<HTMLCanvasElement>('.s-sharp'), mask = document.createElement('canvas')
  const BH = m ? 260 : 420, size = m ? 43 : 128
  const fadeEdges = 'linear-gradient(90deg,transparent,#000 24px,#000 66%,transparent),linear-gradient(transparent,#000 18%,#000 90%,transparent)'
  for (const c of [big, sharp]) { c.style.maskImage = fadeEdges; c.style.maskComposite = 'intersect' }
  // The opening words are the page's own first words: they fly, one after another,
  // from the large light to where they sit in the sentence.
  const Y0 = m ? 150 : 80
  big.style.top = sharp.style.top = Y0 + 'px'
  const fades = (x: number) => `linear-gradient(90deg,transparent,#000 24px,#000 ${lerp(66, 90, x)}%,transparent),linear-gradient(transparent,#000 ${lerp(18, 0, x)}%,#000 90%,transparent)`
  const mc = mask.getContext('2d', { willReadFrequently: true })!, s2 = sharp.getContext('2d')!
  function words_(t: number) {
    const s = s2
    mc.setTransform(d, 0, 0, d, 0, 0); s.setTransform(d, 0, 0, d, 0, 0)
    mc.fillStyle = '#000'; mc.fillRect(0, 0, W, BH); s.clearRect(0, 0, W, BH)
    const step = size * 1.14, scale = cam(t)[0]
    let n = 0, flight = 0
    ;['Call me Ishmael.', 'Some years ago,'].forEach((text, i) => {
      const born = 1 - Math.pow(1 - clamp((t - 0.2 - i * 0.7) / 0.9), 4)
      const y = BH - size * 0.5 - (1 - i) * step + (1 - born) * 26
      // Each line flies as one, so its words never run into each other. The first
      // goes up and away; the second slides along beneath it and rises after, to
      // take its place at the end of the sentence.
      const u = clamp((t - 3.3 - i * 0.2) / 1.25), e = io(u)
      const ux = e
      const uy = i ? u * u * u : 1 - Math.pow(1 - u, 3)
      const words = text.split(' '), first = place(ws[n])
      const end = parseFloat(getComputedStyle(ws[n]).fontSize) * scale
      const fs = lerp(size, end, e)
      mc.font = `400 ${end}px 'Literata Variable'`
      const ty = first.top - Y0 + mc.measureText(words[0]).fontBoundingBoxAscent
      const lx = lerp((m ? 24 : 40) / Z, first.left, ux), py = lerp(y, ty, clamp(uy))
      mc.font = `400 ${size}px 'Literata Variable'`
      let off = 0
      for (const word of words) {
        mc.font = `400 ${size}px 'Literata Variable'`
        const here = off
        off += mc.measureText(word + ' ').width
        // at the very end each word settles exactly onto the page's own
        const own = place(ws[n]).left - first.left
        const px = lx + (here * fs) / size + (own - (here * end) / size) * e * e * e
        const old = i === 0 ? 0.68 * (1 - e) : 0
        for (const [c, alpha, color] of [[mc, born, '#fff'], [s, born * (1 - old), '#f4f1ec']] as const) {
          c.font = `400 ${fs}px 'Literata Variable'`; c.globalAlpha = alpha; c.fillStyle = color; c.fillText(word, px, py); c.globalAlpha = 1
        }
        flight += u / 6
        n++
      }
    })
    for (const c of [big, sharp]) c.style.maskImage = fades(io(flight))
    const stretch = Math.sin(Math.PI * clamp((t - 3.5) / 2))
    light(big, { mode: 1, mask, pal: MOBY, seed: 1, t: 2 + t * 0.8, amp: (0.55 + 0.12 * Math.sin((t * 1000) / 700) + 0.2 * stretch) * (1 - 0.75 * io(flight)), ech: [0.72, 1.9], dim: 1.15 })
  }
  // The long chapter turning into light on its way to the short one: every word of
  // the long text travels to a word of the short text.
  const weave = $<HTMLCanvasElement>('.s-weave'), top_ = $<HTMLCanvasElement>('.s-words'), wm = document.createElement('canvas')
  const WW = m ? 390 : 1280, WH = m ? 620 : 700
  for (const c of [weave, wm, top_]) { c.width = WW; c.height = WH; c.style.width = WW + 'px'; c.style.height = WH + 'px' }
  const lc = wm.getContext('2d', { willReadFrequently: true })!, ls = top_.getContext('2d')!
  weave.style.left = weave.style.top = '0'
  // The light runs out softly on the right too.
  weave.style.maskImage = 'linear-gradient(90deg,#000 78%,transparent)'
  function lines_(t: number, x: number) {
    const lo = $('.s-long'), br = $('.s-brief')
    const z = lo.getBoundingClientRect().width / lo.offsetWidth / cam(t)[0] / Z
    const from = [...lo.querySelectorAll('span')], to = [...br.querySelectorAll<HTMLElement>('p:not(.note) span')]
    const c = lc, s = ls
    s.setTransform(top_.width / WW, 0, 0, top_.width / WW, 0, 0)
    c.fillStyle = '#000'; c.fillRect(0, 0, WW, WH); s.clearRect(0, 0, WW, WH)
    from.forEach((w, i) => {
      const d = to[Math.floor((i * to.length) / from.length)]
      // each word sets off a little after the one before
      const u = io(clamp(x * 1.5 - (i / from.length) * 0.5))
      const px = lerp(lo.offsetLeft + w.offsetLeft * z, br.offsetLeft + d.offsetLeft, u)
      const py = lerp(lo.offsetTop + w.offsetTop * z, br.offsetTop + d.offsetTop, u) + lerp(17 * z, parseFloat(getComputedStyle(br).fontSize) * 0.85, u)
      const end = parseFloat(getComputedStyle(br).fontSize)
      const fs = lerp(20 * z, end, u)
      // one word arrives for each word of the short text; the rest give their light on the way
      const stays = i === 0 || Math.floor(((i - 1) * to.length) / from.length) !== Math.floor((i * to.length) / from.length)
      const a = stays ? 1 : 1 - io(clamp(u * 1.7))
      if (a < 0.02) return
      for (const [g, color] of [[c, '#fff'], [s, '#f4f1ec']] as const) { g.font = `400 ${fs}px 'Literata Variable'`; g.fillStyle = color; g.globalAlpha = a }
      const text = u < 0.6 ? w.textContent : d.textContent
      c.fillText(text, px, py)
      s.globalAlpha = a * (0.9 - 0.45 * Math.sin(Math.PI * u))
      s.fillText(text, px, py)
    })
    light(weave, { mode: 1, mask: wm, pal: MOBY, seed: 1, t: 4 + t * 0.8, amp: 0.02 + 0.4 * Math.sin(Math.PI * x), ech: [0.5, 0.4], dim: 1.15 })
  }

  // Where the camera looks: scale and the point of the app shown in the middle of the stage.
  const cams = m
    ? [[0, 1, 195, 261]]
    : [[0, 0.8, 640, 312], [15.2, 0.8, 640, 312], [16.6, 1, 640, 250], [24.4, 1, 640, 250], [25.6, 0.85, 640, 295]]
  function cam(t: number) {
    let a = cams[0], b = cams[0]
    for (const c of cams) { if (c[0] <= t) a = c; b = c; if (c[0] > t) break }
    const x = a === b ? 0 : k(t, a[0], b[0])
    return [1, 2, 3].map((i) => lerp(a[i], b[i], x))
  }
  const op = (sel: string, o: number) => { const el = $(sel); el.style.opacity = String(o); el.style.visibility = o < 0.005 ? 'hidden' : 'visible' }
  const press = (t: number, at: number) => Math.sin(Math.PI * lin(t, at - 0.25, at + 0.25))

  // Each tap names what it presses, and lands in the middle of it.
  const TAPS: [number, string][] = [
    [6, '.s-dock .main'],
    [m ? 11.1 : 11.2, m ? '.s-head .gl:not(.rnd) span:nth-child(2)' : '.s-tools > :nth-child(3)'],
    [15, '.s-send'],
    [20.6, '.s-quote'],
    [23.4, '.s-pop i'],
    [30.6, '.s-shead .len span:nth-child(2)'],
  ]
  const spot = new Map<string, [number, number]>()
  function aim(sel: string, s: number) {
    const r = $(sel)?.getBoundingClientRect(), a = $('.s-app').getBoundingClientRect()
    if (r?.width) spot.set(sel, [(r.x + r.width / 2 - a.x) / s / Z, (r.y + r.height / 2 - a.y) / s / Z])
    return spot.get(sel)
  }

  // How warm a word still is: all of it while it is said, then cooling.
  const until = (i: number) => READS + (STARTS[i + 1] ?? 99)
  const heatOf = (i: number, t: number) => (i >= STARTS.length || t < READS + STARTS[i] ? 0 : clamp((t - READS - STARTS[i]) / 0.12) * (1 - clamp((t - until(i)) / 1.8)) ** 2.4)
  function render(t: number) {
    const page = PAGES.findLastIndex((p) => p.at <= t)
    const [s, fx, fy] = cam(t)
    $('.s-app').style.transform = `translate(${W / 2 - fx * s}px,${SH / 2 - fy * s}px) scale(${s})`

    // 1. Words as light, which become the page's first words (drawn below, once
    // the page is laid out).
    // The page, the chat.
    const appIn = t > 3.4 ? 1 : 0
    const open = k(t, 11.4, 12.4)
    const toKept = k(t, 24.6, 25.4)
    const toShort = k(t, 27.7, 28.7)
    op('.s-page', appIn * (1 - toKept))
    const pw = m ? 390 : lerp(1280, 860, open)
    $('.s-page').style.width = pw + 'px'
    $('.s-page').style.transform = m ? `translateX(${-390 * open + 390 * k(t, 22.1, 22.9)}px)` : ''
    const left = m ? 24 : (pw - 612) / 2
    $('.s-col').style.left = left + 'px'
    $('.s-dock').style.left = (m ? 24 : (pw - 440) / 2) + 'px'
    html($('.s-head'), m ? `<span class="rnd gl">${back}</span>${seg('Read')}` : `<span class="rnd gl">${back}</span>${tool(list)}${tool(mark)}<b>Moby-Dick</b>`)
    $('.s-head').style.width = m ? '' : pw - 32 + 'px'
    html($('.s-tools'), m ? tool(list) : [aa, quote, panel].map(tool).join(''))
    $('.s-tools').style.left = (m ? 330 : pw - 164) + 'px'

    const playing = t > 6 && t < 11.2
    html($('.s-dock .main'), playing ? `<svg viewBox="0 0 24 24" style="fill:currentColor"><path d="M6 4h4v16H6zM14 4h4v16h-4z"/></svg>` : `<svg viewBox="0 0 24 24" style="fill:currentColor"><path d="M7 4l13 8-13 8z"/></svg>`)
    $('.s-dock .main').style.transform = `scale(${1 - 0.1 * press(t, 6)})`
    $('.s-dock .bar i').style.width = 34 * lin(t, 6, 11.2) + '%'
    const word = STARTS.findLastIndex((at) => at <= t - READS)
    const lit = k(t, 5.9, 6.3) * (1 - k(t, 11.2, 11.8))
    const underlined = t > 23.45
    ws.forEach((w, i) => {
      w.className = 'w' + (underlined && i >= u0 && i < u1 && t > 23.45 + (i - u0) * 0.09 ? ' u' : '') + (t > 22.6 && t < 23.45 && i >= u0 && i < u1 ? ' sel' : '')
      // The next word already begins to come up, as in the reader.
      const soon = i === word + 1 ? 0.52 : 0
      w.style.opacity = String(i > word ? 1 - (0.5 - 0.5 * soon) * lit : 1)
      const h = heatOf(i, t) * lit
      w.style.textShadow = h > 0.005 ? `0 0 .08em rgba(255,214,186,${0.4 * h}),0 0 .5em rgba(255,150,96,${0.95 * h}),0 0 1.3em rgba(255,120,70,${0.5 * h})` : ''
    })
    // The rest of the page lights outward from those words, then cools to white.
    const landed = k(t, 4.75, 4.95)
    ;[...root.querySelectorAll<HTMLElement>('.s-col p span')].forEach((w, i) => {
      const x = k(t, 4.7 + i * 0.007, 5.2 + i * 0.007), warm = 1 - k(t, 4.95 + i * 0.007, 5.55 + i * 0.007)
      const first = i < 6
      if (first) w.style.opacity = String(t < 6 ? landed : w.style.opacity)
      else if (t < 6.6 || !w.classList.contains('w')) w.style.opacity = String(x)
      const heat = !first && x > 0 ? warm : 0
      const said = i < ws.length ? heatOf(i, t) * lit : 0
      w.style.color = heat > 0.005 ? `color-mix(in srgb, #ffb394 ${100 * heat}%, #f1efeb)` : said > 0.005 ? `color-mix(in srgb, #fff ${100 * said}%, #f1efeb)` : ''
    })
    ;['.s-col h1', '.s-head', '.s-tools', '.s-dock'].forEach((id, i) => {
      const x = k(t, 4.55 + i * 0.12, 5.4 + i * 0.12)
      $(id).style.opacity = x
      $(id).style.translate = `0 ${(1 - x) * (id === '.s-dock' ? 34 : 14)}px`
    })
    const light_ = 1 - k(t, 4.1, 4.9), ink = 1 - k(t, 4.75, 4.95)
    big.style.opacity = String(light_); sharp.style.opacity = String(ink)
    if (light_ > 0.005 || ink > 0.005) words_(t)

    // 2. The question and the answer.
    const chatOn = m ? open * (1 - k(t, 22.1, 22.9)) : open * (1 - toKept)
    op('.s-chat', chatOn)
    $('.s-chat').style.left = (m ? 390 * (1 - open) + 390 * k(t, 22.1, 22.9) : 1280 - 420 * open) + 'px'
    if (m && chatOn > 0.5) { html($('.s-head'), '') }
    let chatHead: HTMLElement | null = root.querySelector<HTMLElement>('.s-chead')
    if (m && !chatHead) { chatHead = document.createElement('div'); chatHead.className = 's-chead abs'; chatHead.style.cssText = 'left:16px;top:14px;display:flex;font-weight:600;font-size:15px'; chatHead.innerHTML = `<span class="rnd gl">${back}</span>${seg('Chat')}`; $('.s-chat').append(chatHead) }
    const typed = question.slice(0, Math.floor(question.length * lin(t, 12.8, 14.8)))
    const sent = t >= 15
    $('.s-typed').textContent = sent || !typed ? 'Ask about this book' : typed
    $('.s-typed').style.color = sent || !typed ? '#99968f' : '#f1efeb'
    $('.s-send').style.opacity = typed && !sent ? 1 : 0.45
    $('.s-send').style.transform = `scale(${1 - 0.1 * press(t, 15)})`
    const bub = k(t, 15, 15.5)
    op('.s-me', bub); $('.s-me').style.transform = `translateY(${(1 - bub) * 40}px)`
    const flow = lin(t, 16.1, 18.6)
    $('.s-ans').textContent = t < 15.5 ? '' : flow === 0 ? '…' : answer.slice(0, Math.ceil(answer.length * flow))
    const ansH = $('.s-ans').offsetHeight || 128
    $('.s-acts').style.top = $('.s-ans').offsetTop + ansH + 14 + 'px'
    op('.s-acts', k(t, 18.7, 19.2))
    const echoed = t >= 20.6
    $('.s-quote').style.color = echoed ? '#ff8a63' : ''
    $('.s-quote').style.transform = `scale(${1 + 0.35 * press(t, 20.6)})`

    // 3. Kept: the toast, an underline from the page, then both in one place.
    const toast = k(t, 20.7, 21.1) * (1 - k(t, 22, 22.4))
    op('.s-toast', toast)
    $('.s-toast').style.left = (m ? 62 : 300) + 'px'
    $('.s-toast').style.top = (m ? 430 : 500) + (1 - toast) * 12 + 'px'
    const uw = ws[m ? u0 : u1 - 1], col = $('.s-col')
    const uy = col.offsetTop + uw.offsetTop, ux = col.offsetLeft + uw.offsetLeft
    const pop = k(t, 22.9, 23.15) * (1 - k(t, 23.45, 23.65))
    const names = [['Note', 'M4 4h16v10l-6 6H4zM14 20v-6h6'], ['Ask', 'M21 11.500a8.500 8.500 0 0 1-12.500 7.500L3 21l2-5.500A8.500 8.500 0 1 1 21 11.500z'], ['Share', 'M4 12v8h16v-8M16 6l-4-4-4 4M12 2v13']]
    html($('.s-pop'), `<p>${inks.map((m) => `<i style="background:${m.color}"></i>`).join('')}</p>` + names.map(([n, d]) => `<div>${icon(d)}${n}</div>`).join(''))
    // Where the choosing ended, or over the words where a phone has no room below.
    const popX = m ? 128 : ux + uw.offsetWidth - 20, popY = uy + (m ? -204 : uw.offsetHeight + 4)
    op('.s-pop', pop); $('.s-pop').style.left = popX + 'px'; $('.s-pop').style.top = popY + 'px'
    op('.s-kept', toKept * (1 - toShort))
    const kin = $('.s-in'); kin.style.left = (m ? 20 : 310) + 'px'; kin.style.width = (m ? 350 : 660) + 'px'
    ;([['.s-k1', 25], ['.s-k2', 25.5]] as const).forEach(([id, at]) => { const x = k(t, at, at + 0.8); $(id).style.opacity = x; $(id).style.transform = `translateY(${(1 - x) * 60}px)` })

    // 4. A long chapter, seen whole, turns to light and comes out short.
    op('.s-short', toShort)
    const gather = lin(t, 31.2, 34)
    const out = k(t, 33.9, 34.5)
    const lo = $('.s-long'), br = $('.s-brief')
    const scroll = k(t, 28.9, 30.2) // from reading it to seeing all of it
    const shortOn = t > 30.6
    const head = $('.s-shead')
    head.style.cssText = `left:${m ? 24 : 334}px;top:0;width:${m ? 342 : 612}px`
    head.innerHTML = `<div style="font-size:14px;color:#99968f;margin-bottom:6px">Small Enough · R. Adler</div><h1 class="disp" style="font-size:${m ? 25 : 36}px;line-height:1.05;margin-bottom:14px">Start smaller than feels useful</h1><div class="len"><span class="${shortOn ? '' : 'on'}">Full</span><span class="${shortOn ? 'on' : ''}">In short</span></div>`
    const z = lerp(1, m ? 0.6 : 0.72, scroll)
    lo.style.cssText = m
      ? `width:${lerp(342, 560, scroll)}px;left:${lerp(24, 27, scroll)}px`
      : `width:${lerp(612, 1480, scroll)}px;column-count:${scroll > 0.5 ? 2 : 1};column-gap:80px;column-fill:balance;left:${lerp(334, 107, scroll)}px`
    br.style.cssText = m ? 'width:342px;left:24px' : 'width:612px;left:334px'
    const appTop = SH / 2 - fy * s, under = $('.s-short').offsetTop
    const mid = ((52 + $('.s-cap').offsetTop) / 2 / Z - appTop) / s - under
    const top0 = m ? 58 : 36, hh = head.offsetHeight - (parseFloat(head.style.paddingBottom) || 0), gap = 22
    const centred = (body: number) => Math.max(top0, mid - (hh + gap + body) / 2)
    const seen = lerp(top0, centred(lo.offsetHeight * (m ? 0.6 : 0.72)), scroll)
    const done = centred(br.offsetHeight)
    head.style.top = lerp(seen, done, k(t, 31.4, 33.6)) + 'px'
    lo.style.top = seen + hh + gap + 'px'
    lo.style.transform = `scale(${z})`
    lo.style.opacity = (1 - k(t, 31, 31.4)) * (!m && scroll > 0.3 && scroll < 0.7 ? Math.abs(scroll - 0.5) * 5 : 1)
    br.style.top = done + hh + gap + 'px'
    br.style.opacity = out
    const wv = k(t, 30.9, 31.3) * (1 - k(t, 33.9, 34.6))
    for (const c of [weave, top_]) { c.style.opacity = String(wv); c.style.visibility = wv < 0.005 ? 'hidden' : 'visible' }
    if (wv > 0.005) lines_(t, gather)

    // Taps.
    const tap = TAPS.find(([at]) => Math.abs(t - at) < 0.55)
    const xy = tap && aim(tap[1], s)
    if (xy) {
      $('.s-tap').style.left = xy[0] + 'px'; $('.s-tap').style.top = xy[1] + 'px'
      $('.s-tap').style.transform = `scale(${1 - 0.18 * press(t, tap[0])})`
    }
    op('.s-tap', xy ? 1 - Math.abs(t - tap[0]) / 0.55 : 0)

    // The words under it all.
    const p = PAGES[page], nxt = PAGES[page + 1]?.at ?? END
    const c = (page === 0 ? k(t, 0.3, 1.2) : k(t, p.at, p.at + 0.6)) * (nxt === END ? 1 : 1 - k(t, nxt - 0.35, nxt))
    $('.s-cap').style.opacity = c; $('.s-cap').style.transform = `translateY(${(1 - c) * 10}px)`
    ;($('.s-dots i.on b')).style.width = 100 * lin(t, p.at, nxt) + '%'
  }

  function fit(width: number, height: number) {
    Z = Math.max(0.3, m ? Math.min(width / 390, height / 610) : Math.min(width / 1280, height / 612))
    W = width / Z
    SH = height / Z
    const sharpness = Math.min(2, devicePixelRatio || 1) * Z
    d = Math.min(2, Math.max(1, m ? sharpness : Math.min(sharpness, 1.5)))
    for (const c of [big, mask, sharp]) {
      c.width = W * d
      c.height = BH * d
      c.style.width = W + 'px'
      c.style.height = BH + 'px'
    }
    top_.width = WW * d
    top_.height = WH * d
    const stage = $('.s-stage')
    stage.style.width = W + 'px'
    stage.style.height = SH + 'px'
    stage.style.transform = `scale(${Z})`
    spot.clear()
  }

  return { render, fit }
}
