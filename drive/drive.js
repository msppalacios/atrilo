(() => {
  if (!location.protocol.startsWith('http')) return
  const t0 = performance.now()
  const say = (...a) => webkit.messageHandlers.drive.postMessage((performance.now() / 1000).toFixed(1) + ' ' + a.map((x) => (typeof x === 'string' ? x : JSON.stringify(x))).join(' '))
  const audios = []
  let beat = performance.now(); setInterval(() => { const n = performance.now(); if (n - beat > 1200) say('FROZEN', Math.round(n - beat) + 'ms'); beat = n }, 300)
  const A = window.Audio
  window.Audio = function (...a) {
    const x = new A(...a); audios.push(x)
    for (const e of ['loadstart', 'loadedmetadata', 'canplay', 'playing', 'pause', 'waiting', 'stalled', 'suspend', 'abort', 'emptied', 'error', 'ended'])
      x.addEventListener(e, () => say('audio', audios.indexOf(x), e, x.currentTime.toFixed(2), 'ready', x.readyState, 'net', x.networkState, (x.getAttribute('src') || '').slice(0, 60), x.error ? x.error.code + ' ' + x.error.message : ''))
    return x
  }
  const pl = HTMLMediaElement.prototype.play
  HTMLMediaElement.prototype.play = function () { say('play()', this.getAttribute('src') || 'no src'); return pl.call(this).catch((e) => { say('PLAY FAILED', e.name, e.message); throw e }) }
  const f = window.fetch
  window.fetch = async (u, o) => { if (String(u) === '/api/play' && o?.body) { o = { ...o, body: JSON.stringify({ ...JSON.parse(o.body), Sound: undefined, sound: 'shore' }) }; say('asked with shore') } const s = performance.now(); const p = typeof u === 'string' ? u : u.url
    try { const r = await f(u, o); if (!/\/phone|marks|storage\/|position/.test(p)) say('fetch', p, r.status, Math.round(performance.now() - s) + 'ms'); return r } catch (e) { say('fetch', p, 'FAILED', String(e)); throw e } }
  addEventListener('error', (e) => say('page error', e.message)); addEventListener('unhandledrejection', (e) => say('page rejection', String(e.reason)))
  const sleep = (s) => new Promise((r) => setTimeout(r, s * 1000))
  const button = (re) => [...document.querySelectorAll('button,a.btn')].find((b) => !b.disabled && b.offsetParent && re.test(b.innerText.trim()))
  const type = (i, v) => { i.value = v; i.dispatchEvent(new Event('input', { bubbles: true })) }
  const press = (b, why) => { say('CLICK', why || b.innerText.trim().split('\n')[0] || b.ariaLabel); b.click() }
  const heard = async (what, limit = 100) => {
    for (let i = 0; i < limit * 2; i++) { const a = audios.find((a) => !a.paused && a.currentTime > 3 && (a.src.includes('/api/play/') || a.src.startsWith('blob:'))); if (a) { say('HEARD', what, a.src.slice(0, 40), a.currentTime.toFixed(1)); return true }
      const toast = document.querySelector('[role=alert],.toast'); if (toast && i % 10 === 0) say('toast', toast.innerText)
      await sleep(0.5) }
    say('SILENT', what, audios.map((a) => [a.src, a.paused, a.currentTime, a.readyState, a.error?.code]), document.body.innerText.slice(0, 300))
    for (const a of audios) if (a.src.includes('/api/play/')) { const r = await f(a.src); say('playlist', r.status, (await r.text()).slice(0, 500)) }
    return false
  }
  addEventListener('DOMContentLoaded', async () => {
    say('page', location.pathname, navigator.userAgent)
    let sent = false, got = false
    if (SECOND) {
      await sleep(2)
      if (!location.pathname.startsWith('/book/')) { say('library', document.body.innerText.slice(0, 200).replace(/\n/g, ' | ')); const l = await (await f('/api/books/1')).json(); window.top.location.href = '/book/1?at=' + l.chapters.length; return }
      const l = await (await f('/api/books/1')).json()
      const find = async (sel) => { for (let i = 0; i < 50; i++) { const e = document.querySelector(sel); if (e) return e; await sleep(0.2) } say('no', sel) }
      press(await find('[aria-label="Chapters and bookmarks"]')); await sleep(1)
      const rows = [...document.querySelectorAll('.row')]; press(rows[Math.min(rows.length - 1, 30)]); await sleep(1.5)
      press(await find('.dock .main')); const r = [await heard('a later chapter, after opening the app again')]
      say('DONE', r.every(Boolean) ? 'ALL HEARD' : 'FAILED'); return
    }
    for (let i = 0; i < 1500; i++) {
      await sleep(0.3)
      const inputs = [...document.querySelectorAll('form input:not([type=file])')]
      if (inputs.length && inputs.some((x) => !x.value)) { for (const x of inputs) type(x, x.type === 'password' ? 'password-123' : 'Ana'); await sleep(0.3); press(document.querySelector('form .go'), 'account'); await sleep(1); continue }
      let b
      if ((b = button(/^Read to me/))) { await f('/api/settings', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ sound: 'shore' }) }).then((r) => say('shore', r.status)); say('settings', await (await f('/api/me')).text()); location.reload; press(b); say('ASKED'); break }
      if ((b = button(/^Listen and ask/))) { press(b); continue }
      if ((b = button(/^Download$/)) && !got) { got = true; press(b); continue }
      if (/Downloading/.test(document.body.innerText)) { if (window.__early || EARLY) { if ((b = button(/^Continue while/))) press(b) } continue }
      if (button(/^Choose a file/) && !sent) { sent = true
        const input = document.querySelector('input[type=file][multiple]'); const d = new DataTransfer()
        d.items.add(new File([Uint8Array.from(atob(window.__epub), (c) => c.charCodeAt(0))], 'book.epub', { type: 'application/epub+zip' }))
        input.files = d.files; input.dispatchEvent(new Event('change', { bubbles: true })); say('book given'); continue }
      if ((b = button(/^(Turn on|Set up|Use on your phone|Connect)/)) && !window.__on) { window.__on = 1; press(b); await sleep(8); continue }
      if (button(/^Sign in to Tailscale/) && !window.__link) { window.__link = 1; say('phone', document.querySelector('.phone').innerText.replace(/\n/g, ' ')) }
      if ((b = button(/^(Not now|Skip|Continue)$/))) { press(b); continue }
      if (i % 40 === 39) say('at', document.body.innerText.slice(0, 200).replace(/\n/g, ' | '))
    }
    const ok = [await heard('read to me')]
    say('dock', document.querySelector('.dock')?.innerText.replace(/\n/g, ' '))
    const main = () => document.querySelector('.dock [aria-label="Pause"], .dock [aria-label="Listen"], .dock [aria-label="Play"], [aria-label="Pause"], [aria-label="Listen"], [aria-label="Play"]')
    press(main(), 'pause'); await sleep(1); press(main(), 'play'); await sleep(1); ok.push(await heard('after a pause', 20))
    const w = document.querySelector('.dock svg.waves, .dock [aria-label*="oundscape"] svg'); say('waves', w?.outerHTML.slice(0, 600), w?.getAnimations?.({ subtree: true }).map((a) => [a.playState, a.currentTime, a.animationName]))
    say('DONE', ok.every(Boolean) ? 'ALL HEARD' : 'FAILED')
  })
})()
