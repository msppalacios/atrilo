// Clicks through the packaged app as someone new would, and says what was heard.
// PART is replaced by app.sh: 1 sets up and plays, 2 opens the app again.
(() => {
  if (!location.protocol.startsWith('http')) return
  const say = (...a) => webkit.messageHandlers.app.postMessage((performance.now() / 1000).toFixed(1) + ' ' + a.map((x) => (typeof x === 'string' ? x : JSON.stringify(x))).join(' '))
  const sleep = (s) => new Promise((r) => setTimeout(r, s * 1000))
  let bad = 0
  const fail = (...a) => (bad++, say('WRONG', ...a))

  // A page that stands still for seconds is what stops a sound from starting.
  let beat = performance.now()
  setInterval(() => {
    const now = performance.now()
    webkit.messageHandlers.app.postMessage('beat')
    if (now - beat > 1000) say('stood still', Math.round(now - beat), 'ms')
    if (now - beat > 3000) fail('the page froze')
    beat = now
  }, 250)

  const audios = []
  const A = window.Audio
  window.Audio = function (...a) {
    const x = new A(...a)
    audios.push(x)
    for (const e of ['playing', 'pause', 'waiting', 'error', 'abort'])
      x.addEventListener(e, () => x.getAttribute('src') && say('audio', audios.indexOf(x), e, x.currentTime.toFixed(2), x.error ? x.error.code + ' ' + x.error.message : ''))
    return x
  }
  const play = HTMLMediaElement.prototype.play
  HTMLMediaElement.prototype.play = function () {
    return play.call(this).catch((e) => {
      say('play:', e.name, e.message)
      throw e
    })
  }
  addEventListener('error', (e) => say('page error', e.message))
  addEventListener('unhandledrejection', (e) => say('page rejection', String(e.reason)))

  // Stands in for a stream that breaks: the page is sent to one that is not there.
  let broken = false
  const ask = window.fetch
  window.fetch = async (where, how) => {
    const res = await ask(where, how)
    if (!broken || where !== '/api/play') return res
    return new Response(JSON.stringify({ ...(await res.json()), id: 'gone' }), { status: 200, headers: { 'Content-Type': 'application/json' } })
  }

  const call = (path, method, body) => fetch('/api' + path, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }).then((r) => (r.ok ? r : fail(path, r.status)))
  const button = (re) => [...document.querySelectorAll('button,a.btn')].find((b) => !b.disabled && b.offsetParent && re.test(b.innerText.trim()))
  const press = (b, why) => {
    say('press', why ?? (b.innerText.trim().split('\n')[0] || b.ariaLabel))
    b.click()
  }
  const find = async (selector, seconds = 15) => {
    for (let i = 0; i < seconds * 5; i++) {
      const e = [...document.querySelectorAll(selector)].find((e) => e.getClientRects().length)
      if (e) return e
      await sleep(0.2)
    }
    fail('there is no', selector, document.body.innerText.slice(0, 300))
    return document.createElement('button')
  }
  // Nothing to press may stand in the bar that holds the window's buttons.
  const clear = () => {
    for (const e of document.querySelectorAll('button, a, input')) {
      const r = e.getBoundingClientRect()
      if (r.width && r.bottom > 0 && r.top < 52 && getComputedStyle(e).position !== 'absolute' && e.checkVisibility({ opacityProperty: true }) && scrollY === 0) fail('under the window buttons:', e.ariaLabel || e.innerText, r.top, location.pathname)
    }
  }
  const go = async (path) => {
    history.pushState({ inApp: true }, '', path)
    dispatchEvent(new PopStateEvent('popstate'))
    await sleep(1.5)
    clear()
  }
  const voice = (a) => a.src.startsWith('blob:') || a.src.includes('/api/play/')
  const alone = (a) => a.src.includes('/api/sounds/')
  // Heard means that its clock moves two seconds on, by itself.
  const heard = async (what, which, seconds = 90) => {
    const began = performance.now()
    let from
    while (performance.now() - began < seconds * 1000) {
      const a = audios.find((a) => which(a) && !a.paused && a.readyState > 2)
      if (!a) from = undefined
      else if (from?.a !== a) from = { a, at: a.currentTime }
      else if (a.currentTime - from.at > 2) return say('HEARD', what, 'after', ((performance.now() - began) / 1000).toFixed(1), 's')
      await sleep(0.2)
    }
    fail('SILENT:', what, audios.map((a) => [a.src.slice(0, 90), a.paused, a.currentTime, a.readyState, a.error?.code]), document.body.innerText.slice(0, 400))
  }
  const listen = '[aria-label="Listen"]'
  const pause = async () => press(await find('.dock [aria-label="Pause"]'), 'pause')
  const sound = async (n) => press(await find(`.picks button:nth-child(${n})`))
  const moving = async () => {
    const waves = await find('.dock .sounds svg')
    if (!waves.getAnimations({ subtree: true }).some((a) => a.playState === 'running')) fail('the soundscape button stands still', matchMedia('(prefers-reduced-motion: reduce)').matches, waves.getAnimations({ subtree: true }).map((a) => [a.animationName, a.playState]), waves.parentElement.outerHTML.slice(0, 500))
  }
  const done = () => say('DONE', bad ? 'WRONG' : 'RIGHT')

  const until = async (what, is, seconds = 15) => {
    for (let i = 0; i < seconds * 5; i++) {
      if (is()) return say('RIGHT:', what)
      await sleep(0.2)
    }
    fail(what, document.body.innerText.slice(0, 400))
  }
  const type = (field, text) => {
    field.focus()
    field.value = text
    field.dispatchEvent(new Event('input', { bubbles: true }))
  }
  const seen = (text) => [...document.querySelectorAll('main, .book')].some((e) => e.innerText.includes(text))

  // Words are chosen, colored and found in Kept.
  const marks = async () => {
    await go('/book/1')
    const words = document.createTreeWalker(await find('article p[data-n]'), NodeFilter.SHOW_TEXT)
    const first = words.nextNode()
    const range = document.createRange()
    range.setStart(first, 0)
    range.setEnd(first, Math.min(first.length, 18))
    const chosen = range.toString().trim()
    getSelection().removeAllRanges()
    getSelection().addRange(range)
    press(await find('.pop .marks button:nth-child(2)'), 'the second color')
    await sleep(1)
    await go('/kept')
    await until('the highlight is in Kept', () => seen(chosen.split(' ').slice(0, 2).join(' ')))
  }

  // A question gets the answer that app.py gives.
  const chat = async () => {
    await call('/services/chat', 'PUT', { provider: 'other', url: 'http://127.0.0.1:18700/v1', key: 'none', model: 'chat' })
    await go('/chats')
    await go('/book/1')
    if (!document.querySelector('[aria-label="Ask about this book"]')) press(document.querySelector('[aria-label="Show chat"]') ?? button(/^Chat$/))
    type(await find('input[aria-label="Ask about this book"]'), 'Who counted the lamps?')
    await sleep(0.3)
    press(await find('[aria-label="Send"]'))
    await until('the question is answered', () => seen('She counted them from the ferry'), 30)
    await go('/chats')
    await until('the chat is in Chats', () => seen('The Last Ferry'))
  }

  const search = async () => {
    await go('/')
    press(await find('button[aria-label="Search"]'))
    type(await find('input[aria-label="Search"]'), 'nothing like this')
    await until('a search for nothing finds nothing', () => !seen('The Last Ferry'))
    type(await find('input[aria-label="Search"]'), 'ferry')
    await until('a search finds the book', () => seen('The Last Ferry'))
  }

  const setup = async () => {
    let given, got, phone
    for (let i = 0; i < 1500; i++) {
      await sleep(0.3)
      const inputs = [...document.querySelectorAll('form input:not([type=file])')]
      if (inputs.some((x) => !x.value)) {
        for (const x of inputs) {
          x.value = x.type === 'password' ? 'password-123' : 'Ana'
          x.dispatchEvent(new Event('input', { bubbles: true }))
        }
        await sleep(0.3)
        press(document.querySelector('form .go'))
        await sleep(1)
        continue
      }
      let b = button(/^Read to me/)
      if (b) return press(b)
      if ((b = button(/^Listen and ask/) ?? button(/^Set my goal/))) press(b)
      else if (!got && (b = button(/^Download$/))) (got = true), press(b)
      else if (/Downloading/.test(document.body.innerText)) continue
      else if (!given && button(/^Choose a file/)) {
        given = true
        const files = new DataTransfer()
        files.items.add(new File([Uint8Array.from(atob(window.__epub), (c) => c.charCodeAt(0))], 'book.epub', { type: 'application/epub+zip' }))
        const input = document.querySelector('input[type=file][multiple]')
        input.files = files.files
        input.dispatchEvent(new Event('change', { bubbles: true }))
        say('gave the book')
      } else if (!phone && (b = button(/^Set up my phone/))) {
        // Left waiting for the sign-in, as it is for anyone who skips it.
        phone = true
        press(b)
        await find('a.btn[href*="tailscale"]', 60)
      } else if ((b = button(/^(Not now|Skip|Continue)$/))) press(b)
    }
    fail('setup did not end', document.body.innerText.slice(0, 400))
  }

  addEventListener('DOMContentLoaded', async () => {
    if (PART === 2) {
      // Opened again: straight to the library, then a later chapter.
      press(await find(listen))
      await heard('from the library, opened again', voice)
      const { chapters } = await (await fetch('/api/books/1')).json()
      await go('/book/1')
      press(await find('[aria-label="Chapters"]'))
      await sleep(1)
      const rows = [...document.querySelectorAll('.row')]
      press(rows[Math.min(rows.length, chapters.length) - 2])
      await sleep(1)
      await pause()
      press(await find('.dock ' + listen))
      await heard('a later chapter', voice)
      return done()
    }
    await setup()
    await heard('the book, right after setup', voice)
    await moving()
    await pause()
    await sleep(1)
    press(await find('.dock ' + listen))
    await heard('after a pause', voice, 20)
    await pause()

    await go('/sounds')
    await sound(3)
    await heard('a soundscape alone', alone, 20)
    await go('/')
    press(await find(listen))
    await heard('the book over it, from the library', voice)
    await go('/sounds')
    await sound(4)
    await sleep(3)
    await heard('the book over another soundscape', voice)
    await go('/book/1')
    await moving()
    await pause()
    await heard('the soundscape goes on with the voice paused', alone, 15)
    press(await find('.dock [aria-label="Pause the soundscape"]'))
    await until('the soundscape pauses on its own', () => audios.every((a) => a.paused))

    // A play that fails leaves the soundscape as it was, and every one can be started again.
    await go('/sounds')
    await sound(3)
    await heard('a soundscape, before a play that fails', alone, 20)
    broken = true
    await go('/')
    press(await find(listen))
    await sleep(8)
    broken = false
    if (audios.some((a) => voice(a) && !a.paused && a.currentTime > 0)) fail('a stream that is not there was heard')
    await heard('the soundscape, after a play that failed', alone, 10)
    await go('/sounds')
    await sound(5)
    await heard('another soundscape, after a play that failed', alone, 20)

    // A voice from a service. app.sh looks at whether the service was asked.
    await call('/services/voice', 'PUT', { provider: 'other', url: 'http://127.0.0.1:18700/v1', key: 'none', model: 'speech' })
    await call('/settings', 'PUT', { useService: 'yes', serviceVoice: 'alloy' })
    await go('/book/1')
    press(await find('.dock ' + listen))
    await heard('a voice from a service', voice)
    await pause()
    await call('/settings', 'PUT', { useService: 'no' })

    await marks()
    await chat()
    await search()
    done()
  })
})()
