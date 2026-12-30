// The panel under the menu bar icon: what is being heard, and the two things
// worth changing without opening the window.

import Cocoa

/// How things stand, as the server tells it.
struct MenuState: Decodable {
    struct Now: Decodable {
        var title: String
        var cover: String?
        var device: String
        var playing: Bool
    }
    var now: Now?
    /// "off", "ready", or a step on the way there.
    var reach: String
    var easy: Bool
}

final class MenuPanel: NSViewController {
    var send: (String) -> Void = { _ in }
    var open: () -> Void = {}
    var quit: () -> Void = {}

    private let cover = NSImageView()
    private let title = NSTextField(labelWithString: "")
    private let detail = NSTextField(labelWithString: "")
    private let pause = NSButton()
    private let reach = NSSwitch()
    private let easy = NSSwitch()
    private let reachNote = NSTextField(wrappingLabelWithString: "")
    private var playing = NSStackView()
    private var rule = NSBox()

    override func loadView() {
        cover.imageScaling = .scaleProportionallyUpOrDown
        cover.wantsLayer = true
        cover.layer?.cornerRadius = 3
        cover.layer?.masksToBounds = true
        cover.widthAnchor.constraint(equalToConstant: 34).isActive = true
        cover.heightAnchor.constraint(equalToConstant: 50).isActive = true
        title.lineBreakMode = .byTruncatingTail
        title.setContentCompressionResistancePriority(.defaultLow, for: .horizontal)
        quiet(detail)
        quiet(reachNote)
        pause.image = NSImage(systemSymbolName: "pause.fill", accessibilityDescription: "Pause")
        pause.isBordered = false
        pause.target = self
        pause.action = #selector(pausePlaying)
        playing = row([cover, column([title, detail]), spacer(), pause])
        rule = line()
        reach.target = self
        reach.action = #selector(setReach)
        easy.target = self
        easy.action = #selector(setEasy)
        let easyNote = NSTextField(labelWithString: "Uses fewer cores. Nothing is turned off.")
        quiet(easyNote)
        let openButton = plain("Open Atrilo", #selector(openWindow))
        let quitButton = plain("Quit", #selector(quitApp))
        quitButton.contentTintColor = .secondaryLabelColor

        let all = column([
            playing, rule,
            row([column([NSTextField(labelWithString: "Reachable away from home"), reachNote]), spacer(), reach]), line(),
            row([column([NSTextField(labelWithString: "Go easy while I work"), easyNote]), spacer(), easy]), line(),
            row([openButton, spacer(), quitButton]),
        ])
        all.spacing = 12
        all.edgeInsets = NSEdgeInsets(top: 16, left: 16, bottom: 14, right: 16)
        for part in all.arrangedSubviews {
            part.widthAnchor.constraint(equalTo: all.widthAnchor, constant: -32).isActive = true
        }
        all.widthAnchor.constraint(equalToConstant: 300).isActive = true
        view = all
        show(MenuState(now: nil, reach: "off", easy: false))
    }

    func show(_ state: MenuState) {
        _ = view
        playing.isHidden = state.now == nil
        rule.isHidden = state.now == nil
        if let now = state.now {
            title.stringValue = now.title
            detail.stringValue = (now.playing ? "Playing on " : "Paused on ") + (now.device == "this computer" ? "this Mac" : now.device)
            cover.image = now.cover.flatMap { NSImage(contentsOfFile: $0) }
            cover.isHidden = cover.image == nil
            pause.isHidden = !now.playing
        }
        reach.state = state.reach == "off" ? .off : .on
        let notes = ["starting": "Starting…", "signin": "Sign in to Tailscale in your browser.", "allow": "Finish in Tailscale: open Atrilo’s settings.", "error": "That did not work. See Settings."]
        reachNote.stringValue = notes[state.reach] ?? ""
        reachNote.isHidden = reachNote.stringValue.isEmpty
        easy.state = state.easy ? .on : .off
        preferredContentSize = view.fittingSize
    }

    @objc private func pausePlaying() {
        send("pause")
        pause.isHidden = true
    }
    @objc private func setReach() { send(reach.state == .on ? "reach on" : "reach off") }
    @objc private func setEasy() { send(easy.state == .on ? "easy on" : "easy off") }
    @objc private func openWindow() { open() }
    @objc private func quitApp() { quit() }

    private func quiet(_ label: NSTextField) {
        label.font = .systemFont(ofSize: NSFont.smallSystemFontSize)
        label.textColor = .secondaryLabelColor
    }

    private func plain(_ name: String, _ action: Selector) -> NSButton {
        let button = NSButton(title: name, target: self, action: action)
        button.isBordered = false
        return button
    }

    private func row(_ views: [NSView]) -> NSStackView {
        let stack = NSStackView(views: views)
        stack.orientation = .horizontal
        stack.alignment = .centerY
        stack.spacing = 12
        return stack
    }

    private func column(_ views: [NSView]) -> NSStackView {
        let stack = NSStackView(views: views)
        stack.orientation = .vertical
        stack.alignment = .leading
        stack.spacing = 2
        return stack
    }

    private func spacer() -> NSView {
        let view = NSView()
        view.setContentHuggingPriority(.init(1), for: .horizontal)
        return view
    }

    private func line() -> NSBox {
        let box = NSBox()
        box.boxType = .separator
        return box
    }
}
