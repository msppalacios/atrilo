// Atrilo for Mac: a window around the system web view. It signs in to a server,
// or keeps the library on this Mac by running one inside the app.

import Cocoa
import Sparkle
import WebKit

/// Where the books are, remembered between starts.
enum Place {
    case unset
    case server(URL)
    case local(phone: Bool)

    static func load() -> Place {
        let saved = UserDefaults.standard
        switch saved.string(forKey: "place") {
        case "server":
            if let s = saved.string(forKey: "address"), let url = URL(string: s), safe(url) { return .server(url) }
        case "local": return .local(phone: saved.bool(forKey: "phone"))
        default: break
        }
        return .unset
    }

    func save() {
        let saved = UserDefaults.standard
        switch self {
        case .unset: saved.removeObject(forKey: "place")
        case .server(let url):
            saved.set("server", forKey: "place")
            saved.set(url.absoluteString, forKey: "address")
        case .local(let phone):
            saved.set("local", forKey: "place")
            saved.set(phone, forKey: "phone")
        }
    }

    /// Reads a choice made on the first screen.
    static func from(_ link: URL) -> Place? {
        let items = URLComponents(url: link, resolvingAgainstBaseURL: false)?.queryItems ?? []
        let value = { (name: String) in items.first { $0.name == name }?.value }
        switch link.host {
        case "local": return .local(phone: value("phone") == "1")
        case "server":
            guard let s = value("url"), let url = URL(string: s), safe(url) else { return nil }
            return .server(url)
        default: return nil
        }
    }

    /// A web address, nothing that could reach a file or run something.
    static func safe(_ url: URL) -> Bool {
        guard let host = url.host, !host.isEmpty else { return false }
        return url.scheme == "https" || url.scheme == "http"
    }
}

/// The server the app runs when the library lives on this Mac.
final class LocalServer {
    let process = Process()
    let url: URL
    let phone: Bool
    private let port: UInt16
    let data: URL
    private let input = Pipe()
    /// How things stand, each time the menu asks or changes something.
    var told: ((MenuState) -> Void)?
    /// What went wrong, in the server's words for people.
    private(set) var problem = ""

    init(phone: Bool) throws {
        self.phone = phone
        // The same port each time keeps you signed in; another if it is taken.
        port = freePort(8484) ?? freePort(0) ?? 8484
        url = URL(string: "http://127.0.0.1:\(port)")!
        data = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0].appendingPathComponent("Atrilo")
        process.executableURL = Bundle.main.resourceURL?.appendingPathComponent("bin/atrilo")
        process.arguments = ["-listen", "127.0.0.1:\(port)", "-data", data.path, "-stop-with-stdin"] + (phone ? ["-tailscale"] : [])
        process.environment = ProcessInfo.processInfo.environment.merging(["ATRILO_INSTALL": "app"]) { _, new in new }
        process.standardInput = input
        // The reader is waiting for what it makes.
        process.qualityOfService = .userInitiated
        let output = Pipe()
        process.standardOutput = output
        var pending = ""
        output.fileHandleForReading.readabilityHandler = { [weak self] handle in
            let chunk = handle.availableData
            if chunk.isEmpty {
                handle.readabilityHandler = nil
                return
            }
            pending += String(decoding: chunk, as: UTF8.self)
            var lines = pending.components(separatedBy: "\n")
            pending = lines.removeLast()
            for line in lines where line.hasPrefix("menu ") {
                guard let state = try? JSONDecoder().decode(MenuState.self, from: Data(line.dropFirst(5).utf8)) else { continue }
                DispatchQueue.main.async { self?.told?(state) }
            }
        }
        let errors = Pipe()
        process.standardError = errors
        var opened = false
        errors.fileHandleForReading.readabilityHandler = { [weak self] handle in
            let chunk = handle.availableData
            if chunk.isEmpty {
                handle.readabilityHandler = nil
                return
            }
            for line in String(decoding: chunk, as: UTF8.self).split(separator: "\n") {
                NSLog("%@", String(line))
                // Tailscale asks you to sign in once, in the browser.
                if !opened, let at = line.range(of: "https://login.tailscale.com/") {
                    opened = true
                    let address = line[at.lowerBound...].split(separator: " ").first.map(String.init) ?? ""
                    DispatchQueue.main.async { URL(string: address).map { _ = NSWorkspace.shared.open($0) } }
                }
                if line.hasPrefix("problem: ") {
                    let text = String(line.dropFirst("problem: ".count))
                    DispatchQueue.main.async { self?.problem = text }
                }
            }
        }
        try process.run()
    }

    /// One command of the menu, answered with how things stand.
    func ask(_ command: String) {
        guard process.isRunning else { return }
        try? input.fileHandleForWriting.write(contentsOf: Data((command + "\n").utf8))
    }

    var answers: Bool { process.isRunning && !isFree(port) }

    /// Whether to stay when closed, as chosen in Settings. Off unless chosen.
    var keepsRunning: Bool {
        (try? String(contentsOf: data.appendingPathComponent("background"), encoding: .utf8))?.hasPrefix("on") == true
    }

    /// The code that makes the first account, so it need not be typed.
    var setupCode: String? {
        guard let text = try? String(contentsOf: data.appendingPathComponent("setup-code"), encoding: .utf8) else { return nil }
        let code = text.trimmingCharacters(in: .whitespacesAndNewlines)
        return code.allSatisfy { $0.isASCII && ($0.isLetter || $0.isNumber || $0 == "-") } ? code : nil
    }

    /// Lets it go as the app quits, without making the reader wait: it stops by
    /// itself within seconds, and takes the voice and audio tools with it.
    func leave() {
        try? input.fileHandleForWriting.close()
    }

    /// Asks it to stop cleanly, so the voice and audio tools stop with it.
    func stop() {
        guard process.isRunning else { return }
        try? input.fileHandleForWriting.close()
        for _ in 0..<70 where process.isRunning { usleep(100_000) }
        if process.isRunning { kill(process.processIdentifier, SIGKILL) }
    }
}

/// Binds the port on this Mac to see that it is free, and returns it.
func freePort(_ wanted: UInt16) -> UInt16? {
    let fd = socket(AF_INET, SOCK_STREAM, 0)
    if fd < 0 { return nil }
    defer { close(fd) }
    var yes: Int32 = 1
    setsockopt(fd, SOL_SOCKET, SO_REUSEADDR, &yes, socklen_t(MemoryLayout<Int32>.size))
    var address = sockaddr_in()
    address.sin_len = UInt8(MemoryLayout<sockaddr_in>.size)
    address.sin_family = sa_family_t(AF_INET)
    address.sin_port = wanted.bigEndian
    address.sin_addr.s_addr = inet_addr("127.0.0.1")
    var length = socklen_t(MemoryLayout<sockaddr_in>.size)
    let ok = withUnsafeMutablePointer(to: &address) {
        $0.withMemoryRebound(to: sockaddr.self, capacity: 1) {
            bind(fd, $0, length) == 0 && getsockname(fd, $0, &length) == 0
        }
    }
    return ok ? UInt16(bigEndian: address.sin_port) : nil
}

func isFree(_ port: UInt16) -> Bool { freePort(port) != nil }

/// Moves the window when dragged, and zooms it when double-clicked, as a title bar does.
final class DragStrip: NSView {
    override func mouseDown(with event: NSEvent) {
        if event.clickCount == 2 {
            window?.performZoom(nil)
        } else {
            window?.performDrag(with: event)
        }
    }
}

final class App: NSObject, NSApplicationDelegate, NSWindowDelegate, WKNavigationDelegate, WKUIDelegate, WKDownloadDelegate {
    private var window: NSWindow!
    private var view: WKWebView!
    private var server: LocalServer?
    private var waiting: Timer?
    /// The first screen has just shown what Atrilo does, so the page after it need not.
    private var told = false
    private var status: NSStatusItem?
    private let panel = MenuPanel()
    private let popover = NSPopover()
    private var asking: Timer?
    private var picker: NSOpenPanel?
    /// Installs new releases. Nil in a build that has no update key.
    private var updater: SPUStandardUpdaterController?
    /// The address whose pages belong in this window. Nil on the first screen.
    private var origin: URL?

    /// An earlier copy still running, such as one that was removed, is asked to
    /// quit, so that only this one uses the library.
    private func quitOtherCopies() {
        let others = NSRunningApplication.runningApplications(withBundleIdentifier: Bundle.main.bundleIdentifier ?? "")
            .filter { $0 != NSRunningApplication.current }
        for other in others { other.terminate() }
        for _ in 0..<80 where others.contains(where: { !$0.isTerminated }) {
            RunLoop.current.run(until: Date().addingTimeInterval(0.1))
        }
    }

    func applicationDidFinishLaunching(_ note: Notification) {
        quitOtherCopies()
        if Bundle.main.object(forInfoDictionaryKey: "SUPublicEDKey") != nil {
            updater = SPUStandardUpdaterController(startingUpdater: true, updaterDelegate: nil, userDriverDelegate: nil)
        }
        NSApp.mainMenu = menus()
        let settings = WKWebViewConfiguration()
        settings.mediaTypesRequiringUserActionForPlayback = []
        let version = Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String ?? "0"
        settings.applicationNameForUserAgent = "AtriloApp/\(version) (mac) AtriloWays" + (updater == nil ? "" : " AtriloUpdates")
        view = WKWebView(frame: .zero, configuration: settings)
        view.navigationDelegate = self
        view.uiDelegate = self
        view.underPageBackgroundColor = .black

        window = NSWindow(
            contentRect: NSRect(x: 0, y: 0, width: 1180, height: 780),
            styleMask: [.titled, .closable, .miniaturizable, .resizable, .fullSizeContentView], backing: .buffered, defer: false)
        window.title = "Atrilo"
        // The page reaches the top edge, under the window's buttons.
        window.titlebarAppearsTransparent = true
        window.titleVisibility = .hidden
        // An empty toolbar has the system place the window's buttons where it does in
        // its own apps, clear of the rounded corner.
        window.toolbar = NSToolbar()
        window.toolbarStyle = .unified
        window.titlebarSeparatorStyle = .none
        window.backgroundColor = .black
        window.appearance = NSAppearance(named: .darkAqua)
        window.contentMinSize = NSSize(width: 380, height: 560)
        window.contentView = view
        // The web view takes every click, so a strip along the top moves the window.
        let strip = DragStrip()
        strip.translatesAutoresizingMaskIntoConstraints = false
        view.addSubview(strip)
        NSLayoutConstraint.activate([
            strip.topAnchor.constraint(equalTo: view.topAnchor), strip.leadingAnchor.constraint(equalTo: view.leadingAnchor),
            strip.trailingAnchor.constraint(equalTo: view.trailingAnchor), strip.heightAnchor.constraint(equalToConstant: 52),
        ])
        window.isReleasedWhenClosed = false
        window.delegate = self
        window.center()
        window.setFrameAutosaveName("main")
        start(Place.load())
        show()
        warmPicker()
    }

    // In full screen the empty toolbar would be a bar over the page.
    func window(_ window: NSWindow, willUseFullScreenPresentationOptions options: NSApplication.PresentationOptions = []) -> NSApplication.PresentationOptions {
        options.union([.autoHideToolbar, .autoHideMenuBar, .fullScreen])
    }

    func applicationWillTerminate(_ note: Notification) { server?.leave() }

    // Closing or quitting stops everything, unless the owner chose otherwise.
    func applicationShouldTerminateAfterLastWindowClosed(_ app: NSApplication) -> Bool { server?.keepsRunning != true }

    func windowShouldClose(_ sender: NSWindow) -> Bool {
        // The menu bar's own windows can count as open ones, so quitting is not left
        // to the last window closing.
        if server?.keepsRunning != true { NSApp.terminate(nil) } else { stayInMenuBar() }
        return false
    }

    @objc private func quit() {
        if server?.keepsRunning == true { return stayInMenuBar() }
        NSApp.terminate(nil)
    }

    private func stayInMenuBar() {
        // Nothing plays or draws behind a closed window.
        view.evaluateJavaScript("dispatchEvent(new Event('atrilo-hidden'))")
        window.orderOut(nil)
        NSApp.setActivationPolicy(.accessory)
    }

    func applicationShouldHandleReopen(_ app: NSApplication, hasVisibleWindows: Bool) -> Bool {
        show()
        return true
    }

    @objc private func show() {
        NSApp.setActivationPolicy(.regular)
        popover.performClose(nil)
        window.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps: true)
    }

    private func start(_ place: Place) {
        switch place {
        case .unset: choose(first: true)
        case .server(let url): open(url, at: url)
        case .local(let phone):
            // One that is already running has to be gone first.
            stopServer()
            do {
                server = try LocalServer(phone: phone)
                wait()
            } catch {
                NSLog("The server did not start: %@", error.localizedDescription)
                choose("Atrilo could not start. Download it again.")
            }
        }
    }

    private func stopServer() {
        waiting?.invalidate()
        server?.stop()
        server = nil
        removeStatusItem()
    }

    /// Loads the first screen, with what went wrong if something did.
    private func choose(_ problem: String = "", first: Bool = false) {
        guard let file = Bundle.main.url(forResource: "choose", withExtension: "html"),
            var page = try? String(contentsOf: file, encoding: .utf8)
        else { return }
        let safe = problem.replacingOccurrences(of: "&", with: "&amp;").replacingOccurrences(of: "<", with: "&lt;")
        page = page.replacingOccurrences(of: "<!--problem-->", with: "<p class=\"problem\" role=\"alert\">\(safe)</p>")
        if !first { page = page.replacingOccurrences(of: "<body data-first>", with: "<body>") }
        origin = nil
        view.loadHTMLString(page, baseURL: nil)
    }

    private func open(_ base: URL, at page: URL) {
        origin = base
        view.load(URLRequest(url: page))
    }

    /// Waits for the local server to answer, without freezing the window.
    private func wait() {
        var tries = 0
        waiting = Timer.scheduledTimer(withTimeInterval: 0.15, repeats: true) { [weak self] timer in
            guard let self, let server = self.server else { return timer.invalidate() }
            tries += 1
            if server.answers {
                timer.invalidate()
                self.addStatusItem()
                let page = server.setupCode.flatMap { URL(string: "/#code=\($0)\(self.told ? "&told" : "")", relativeTo: server.url) } ?? server.url
                self.told = false
                self.open(server.url, at: page)
            } else if !server.process.isRunning || tries > 200 {
                timer.invalidate()
                let problem = server.problem.isEmpty ? "Atrilo could not start. Restart this Mac, then open Atrilo again." : server.problem
                self.stopServer()
                self.choose(problem)
            }
        }
    }

    private func ours(_ url: URL) -> Bool {
        guard let origin else { return false }
        return url.scheme == origin.scheme && url.host == origin.host && url.port == origin.port
    }

    // Atrilo's pages stay in the window; every other link goes to the browser.
    func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction, decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        guard let url = action.request.url else { return decisionHandler(.cancel) }
        if url.scheme == "atrilo" {
            decisionHandler(.cancel)
            // The ways out of the sign-in screen.
            if ["choose", "reset", "fresh"].contains(url.host) && origin != nil {
                guard action.sourceFrame.isMainFrame else { return }
                if url.host == "choose" { startOver() }
                if url.host == "reset" { newPassword() }
                if url.host == "fresh" { emptyLibrary() }
                return
            }
            // Settings offers the update; Sparkle asks before installing.
            if url.host == "update" {
                if origin != nil && action.sourceFrame.isMainFrame { updater?.checkForUpdates(nil) }
                return
            }
            // Only the first screen may change where the books are.
            // A second click while the first is starting does nothing.
            if origin == nil, server == nil, let place = Place.from(url) {
                place.save()
                told = url.query?.contains("told=1") == true
                start(place)
            }
            return
        }
        if action.shouldPerformDownload { return decisionHandler(.download) }
        if ours(url) || ["about", "blob", "data"].contains(url.scheme) { return decisionHandler(.allow) }
        decisionHandler(.cancel)
        if ["http", "https"].contains(url.scheme) { NSWorkspace.shared.open(url) }
    }

    func webView(_ webView: WKWebView, createWebViewWith configuration: WKWebViewConfiguration, for action: WKNavigationAction, windowFeatures: WKWindowFeatures) -> WKWebView? {
        if let url = action.request.url, ["http", "https"].contains(url.scheme) { NSWorkspace.shared.open(url) }
        return nil
    }

    // Choosing books to add.
    func webView(_ webView: WKWebView, runOpenPanelWith parameters: WKOpenPanelParameters, initiatedByFrame frame: WKFrameInfo, completionHandler: @escaping ([URL]?) -> Void) {
        let panel = picker ?? NSOpenPanel()
        picker = nil
        panel.allowsMultipleSelection = parameters.allowsMultipleSelection
        panel.beginSheetModal(for: window) { [weak self] in
            completionHandler($0 == .OK ? panel.urls : nil)
            self?.warmPicker()
        }
    }

    /// Making the panel for choosing files starts another program, which takes
    /// seconds the first time. One is made ahead, once nothing else is going on.
    private func warmPicker() {
        DispatchQueue.main.asyncAfter(deadline: .now() + 2) { [weak self] in
            if self?.picker == nil { self?.picker = NSOpenPanel() }
        }
    }

    // Saving what the page offers, such as a share card.
    func webView(_ webView: WKWebView, navigationAction: WKNavigationAction, didBecome download: WKDownload) {
        download.delegate = self
    }

    func download(_ download: WKDownload, decideDestinationUsing response: URLResponse, suggestedFilename: String, completionHandler: @escaping (URL?) -> Void) {
        let folder = FileManager.default.urls(for: .downloadsDirectory, in: .userDomainMask)[0]
        let name = (suggestedFilename as NSString).lastPathComponent
        var file = folder.appendingPathComponent(name)
        var n = 2
        while FileManager.default.fileExists(atPath: file.path) {
            file = folder.appendingPathComponent("\(n)-\(name)")
            n += 1
        }
        completionHandler(file)
    }

    // While the library lives on this Mac, the menu bar shows what it is doing.
    private func addStatusItem() {
        removeStatusItem()
        let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
        item.button?.image = NSImage(systemSymbolName: "waveform", accessibilityDescription: "Atrilo")
        item.button?.target = self
        item.button?.action = #selector(toggleMenu)
        status = item
        popover.behavior = .transient
        popover.appearance = NSAppearance(named: .darkAqua)
        popover.contentViewController = panel
        panel.send = { [weak self] in self?.server?.ask($0) }
        panel.open = { [weak self] in self?.show() }
        panel.quit = { NSApp.terminate(nil) }
        server?.told = { [weak self] in self?.panel.show($0) }
    }

    private func removeStatusItem() {
        asking?.invalidate()
        popover.performClose(nil)
        status.map { NSStatusBar.system.removeStatusItem($0) }
        status = nil
    }

    // Asked only while the menu is open.
    @objc private func toggleMenu() {
        guard let button = status?.button else { return }
        if popover.isShown { return popover.performClose(nil) }
        server?.ask("state")
        popover.show(relativeTo: button.bounds, of: button, preferredEdge: .minY)
        NSApp.activate(ignoringOtherApps: true)
        asking?.invalidate()
        asking = Timer.scheduledTimer(withTimeInterval: 2, repeats: true) { [weak self] timer in
            guard let self, self.popover.isShown else { return timer.invalidate() }
            self.server?.ask("state")
        }
    }

    @objc private func reload() { view.reload() }

    // Start over, to move from one place for the books to another.
    @objc private func startOver() {
        stopServer()
        show()
        choose()
    }

    @objc private func checkForUpdates() { updater?.checkForUpdates(nil) }

    /// Asks the person at this Mac, then opens the page that sets a new
    /// password, with a code only this app could have left for the server.
    private func newPassword() {
        guard let server, confirm("Choose a new password?", "Everyone signed in as the owner is signed out.", "Continue") else { return }
        let code = UUID().uuidString + UUID().uuidString
        let file = server.data.appendingPathComponent("reset-code")
        FileManager.default.createFile(atPath: file.path, contents: Data(code.utf8), attributes: [.posixPermissions: 0o600])
        if let page = URL(string: "/reset#\(code)", relativeTo: server.url) { open(server.url, at: page) }
    }

    /// Sets the library aside, under another name, and starts again.
    private func emptyLibrary() {
        guard let data = server?.data else { return }
        let files = FileManager.default
        var old = data.deletingLastPathComponent().appendingPathComponent("Atrilo old")
        var n = 2
        while files.fileExists(atPath: old.path) {
            old = data.deletingLastPathComponent().appendingPathComponent("Atrilo old \(n)")
            n += 1
        }
        guard confirm("Start with an empty library?", "Your books and accounts are kept in the folder “\(old.lastPathComponent)”, beside the new one.", "Start over") else { return }
        stopServer()
        do {
            try files.moveItem(at: data, to: old)
            // The downloaded voice moves along, so it is not downloaded twice.
            try? files.createDirectory(at: data, withIntermediateDirectories: true)
            try? files.moveItem(at: old.appendingPathComponent("voice"), to: data.appendingPathComponent("voice"))
            Place.unset.save()
            choose(first: true)
        } catch {
            NSLog("The library was not moved: %@", error.localizedDescription)
            choose("Your library could not be moved. Nothing was changed.")
        }
    }

    private func confirm(_ title: String, _ detail: String, _ action: String) -> Bool {
        let alert = NSAlert()
        alert.messageText = title
        alert.informativeText = detail
        alert.addButton(withTitle: action)
        alert.addButton(withTitle: "Cancel")
        return alert.runModal() == .alertFirstButtonReturn
    }

    // A server that cannot be reached leads back to the first screen, not to an
    // empty window.
    func webView(_ webView: WKWebView, didFailProvisionalNavigation navigation: WKNavigation!, withError error: Error) {
        let code = (error as NSError).code
        // Cancelled, or handed to a download: nothing failed.
        guard server == nil, origin != nil, code != NSURLErrorCancelled, code != 102 else { return }
        NSLog("The server was not reached: %@", error.localizedDescription)
        choose("That server cannot be reached. Check the address and your connection.")
    }

    private func menus() -> NSMenu {
        let bar = NSMenu()
        func menu(_ title: String, _ items: [(String, Selector?, String)]) {
            let holder = NSMenuItem()
            let sub = NSMenu(title: title)
            for (name, action, key) in items {
                if action == nil {
                    sub.addItem(.separator())
                } else {
                    let item = sub.addItem(withTitle: name, action: action, keyEquivalent: key)
                    if action == #selector(reload) || action == #selector(startOver) || action == #selector(quit) || action == #selector(checkForUpdates) { item.target = self }
                    if action == #selector(checkForUpdates) { item.isHidden = updater == nil }
                }
            }
            holder.submenu = sub
            bar.addItem(holder)
        }
        menu("Atrilo", [
            ("About Atrilo", #selector(NSApplication.orderFrontStandardAboutPanel(_:)), ""),
            ("Check for Updates…", #selector(checkForUpdates), ""), ("", nil, ""),
            ("Change Where Books Are…", #selector(startOver), ""), ("", nil, ""),
            ("Hide Atrilo", #selector(NSApplication.hide(_:)), "h"),
            ("Quit Atrilo", #selector(quit), "q"),
        ])
        // Without these, copy and paste do nothing in the window.
        menu("Edit", [
            ("Undo", Selector(("undo:")), "z"), ("Redo", Selector(("redo:")), "Z"), ("", nil, ""),
            ("Cut", #selector(NSText.cut(_:)), "x"), ("Copy", #selector(NSText.copy(_:)), "c"),
            ("Paste", #selector(NSText.paste(_:)), "v"), ("Select All", #selector(NSText.selectAll(_:)), "a"),
        ])
        menu("View", [("Reload", #selector(reload), "r")])
        menu("Window", [
            ("Minimize", #selector(NSWindow.performMiniaturize(_:)), "m"),
            ("Close", #selector(NSWindow.performClose(_:)), "w"),
        ])
        return bar
    }
}

let app = NSApplication.shared
let delegate = App()
app.delegate = delegate
app.setActivationPolicy(.regular)
app.run()
