import AppKit
import WebKit

// This bundle reads only its packaged demo. It has no connection to the gateway.
final class Preview: NSObject, NSApplicationDelegate, WKScriptMessageHandler {
    private let popover = NSPopover()
    private var statusItem: NSStatusItem!
    private let preferredHeight: CGFloat = 495
    private let width: CGFloat = 416

    func applicationDidFinishLaunching(_ notification: Notification) {
        statusItem = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
        guard let button = statusItem.button else { return }
        let symbol = NSImage(systemSymbolName: "checkmark.icloud", accessibilityDescription: "Levacloud 设计预览")
        symbol?.isTemplate = true
        button.image = symbol
        if symbol == nil { button.title = "L" }
        button.toolTip = "Levacloud 菜单栏设计预览"
        button.target = self
        button.action = #selector(toggle)
        button.sendAction(on: [.leftMouseUp, .rightMouseUp])

        let controller = NSViewController()
        let config = WKWebViewConfiguration()
        config.websiteDataStore = .nonPersistent()
        config.userContentController.add(self, name: "panel")
        let view = WKWebView(frame: NSRect(x: 0, y: 0, width: width, height: preferredHeight), configuration: config)
        controller.view = view
        popover.contentViewController = controller
        popover.behavior = .transient
        popover.contentSize = NSSize(width: width, height: preferredHeight)
        guard let resources = Bundle.main.resourceURL else { return }
        view.loadFileURL(resources.appendingPathComponent("design/index.html"), allowingReadAccessTo: resources)
        showPanel()
    }

    private func showPanel() {
        guard let button = statusItem.button else { return }
        popover.show(relativeTo: button.bounds, of: button, preferredEdge: .minY)
        popover.contentViewController?.view.window?.makeKey()
    }

    @objc private func toggle() {
        if NSApp.currentEvent?.type == .rightMouseUp ||
            NSApp.currentEvent?.modifierFlags.contains(.control) == true {
            popover.performClose(nil)
            let menu = NSMenu()
            let quit = menu.addItem(withTitle: "退出 Levacloud 设计预览", action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
            quit.target = NSApp
            if let button = statusItem.button {
                menu.popUp(positioning: nil, at: NSPoint(x: 0, y: button.bounds.minY), in: button)
            }
        } else if popover.isShown {
            popover.performClose(nil)
        } else {
            showPanel()
        }
    }

    func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows flag: Bool) -> Bool {
        showPanel()
        return true
    }

    func userContentController(_ userContentController: WKUserContentController, didReceive message: WKScriptMessage) {
        guard message.frameInfo.isMainFrame, let info = message.body as? [String: Any] else { return }
        if info["close"] as? Bool == true { popover.performClose(nil); return }
        if let height = info["height"] as? CGFloat, height > 0 {
            let screen = statusItem.button?.window?.screen ?? NSScreen.main
            let available = (screen?.visibleFrame.height ?? 740) - 24
            let size = NSSize(width: width, height: min(max(height, 150), available))
            if popover.contentSize != size { popover.contentSize = size }
        }
    }
}

let app = NSApplication.shared
let delegate = Preview()
app.setActivationPolicy(.accessory)
app.delegate = delegate
app.run()
