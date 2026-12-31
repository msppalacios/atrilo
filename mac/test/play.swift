// Opens a running server in a web view set up like the app's, presses Listen on
// a book and fails unless the sound moves. Usage: play <address> <book>
import Cocoa
import WebKit

let address = CommandLine.arguments[1]
let book = CommandLine.arguments[2]

// Keeps hold of every player the page makes, and what went wrong with them.
let watch = """
window.__audios = []; window.__errors = [];
const A = window.Audio; window.Audio = function (...a) { const x = new A(...a); __audios.push(x);
  x.addEventListener('error', () => x.getAttribute('src') && __errors.push('media error ' + x.error?.code + ' ' + x.error?.message + ' ' + x.src)); return x }
const play = HTMLMediaElement.prototype.play
HTMLMediaElement.prototype.play = function () { return play.call(this).catch((e) => { __errors.push('play: ' + e.name + ' ' + e.message); throw e }) }
addEventListener('error', (e) => __errors.push('page: ' + e.message))
addEventListener('unhandledrejection', (e) => __errors.push('page: ' + e.reason))
"""

let test = """
const sleep = (s) => new Promise((r) => setTimeout(r, s * 1000))
const find = async (selector) => { for (let i = 0; i < 100; i++) { const e = document.querySelector(selector); if (e) return e; await sleep(0.2) } throw new Error('no ' + selector + ': ' + document.body.innerText) }
const heard = async () => {
  for (let i = 0; i < 90; i++) { const a = window.__audios.find((a) => !a.paused && a.currentTime > 2); if (a) return a.src + ' at ' + a.currentTime.toFixed(1); await sleep(1) }
  return null
}
const report = []
const step = async (name, button) => {
  (await find(button)).click()
  const got = await heard()
  report.push(name + ': ' + (got ?? 'SILENT ' + JSON.stringify({ errors: __errors, audios: __audios.map((a) => [a.src, a.paused, a.currentTime, a.readyState, a.error?.code]), text: document.body.innerText.slice(0, 600) })))
  for (const a of __audios) a.pause()
}
await step('listen', '[aria-label="Listen"]')
// The voices open out of the bar, over a page that is still there.
;(await find('.dock button.voice')).click()
await sleep(1)
report.push('voices: ' + (/Bella/.test(document.querySelector('.dock').innerText) && /ferry/.test(document.body.innerText) ? 'open' : 'SILENT ' + document.body.innerText.slice(0, 400)))
;(await find('button.away')).click()
history.pushState({ inApp: true }, '', '/sounds'); dispatchEvent(new PopStateEvent('popstate'))
await sleep(1)
await step('soundscape under the voice', '.picks button:nth-child(3)')
await step('soundscape alone', '.picks button:nth-child(4)')
return report.join('\\n')
"""

final class Test: NSObject, WKNavigationDelegate {
    var view: WKWebView!
    var signedIn = false

    func start() {
        let config = WKWebViewConfiguration()
        config.mediaTypesRequiringUserActionForPlayback = []
        config.websiteDataStore = .nonPersistent()
        config.userContentController.addUserScript(WKUserScript(source: watch, injectionTime: .atDocumentStart, forMainFrameOnly: true))
        view = WKWebView(frame: NSRect(x: 0, y: 0, width: 1200, height: 800), configuration: config)
        view.navigationDelegate = self
        let window = NSWindow(contentRect: view.frame, styleMask: [.titled], backing: .buffered, defer: false)
        window.contentView = view
        window.makeKeyAndOrderFront(nil)
        view.load(URLRequest(url: URL(string: address)!))
    }

    func run(_ js: String, then: @escaping (Any?) -> Void) {
        view.callAsyncJavaScript(js, arguments: [:], in: nil, in: .page) { result in
            switch result {
            case .success(let value): then(value)
            case .failure(let error):
                print("script failed: \(error)")
                exit(1)
            }
        }
    }

    func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) {
        if signedIn {
            run(test) { value in
                let report = value as? String ?? "nothing came back"
                print(report)
                exit(report.contains("SILENT") ? 1 : 0)
            }
            return
        }
        signedIn = true
        let signIn = """
        const call = (path, method, body) => fetch('/api' + path, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }).then((r) => { if (!r.ok) throw new Error(path + ' ' + r.status) })
        await call('/login', 'POST', { name: 'Smoke', password: 'password-123' })
        await call('/settings', 'PUT', { onboarded: 'yes' })
        location.href = '/book/\(book)'
        """
        run(signIn) { _ in }
    }
}

let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let t = Test()
t.start()
DispatchQueue.main.asyncAfter(deadline: .now() + 300) {
    print("timed out")
    exit(1)
}
app.run()
