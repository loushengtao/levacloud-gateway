import AppKit
import WebKit

// This bundle reads only its packaged demo. It has no connection to the gateway.
final class Preview: NSObject, NSApplicationDelegate, NSPopoverDelegate, WKScriptMessageHandler {
    private let popover = NSPopover()
    private var statusItem: NSStatusItem!
    private let preferredHeight: CGFloat = 495
    private let width: CGFloat = 416
    private let preference = "preview-bound-key-v1"
    private let demoProfiles = ["limited", "wallet"]

    func applicationDidFinishLaunching(_ notification: Notification) {
        installEditMenu()
        statusItem = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
        guard let button = statusItem.button else { return }
        let markURL = Bundle.main.url(forResource: "pigeon-template", withExtension: "png")
        let mark = markURL.flatMap { NSImage(contentsOf: $0) }
        mark?.size = NSSize(width: 20, height: 20)
        mark?.isTemplate = true
        button.image = mark
        if mark == nil { button.title = "P" }
        button.setAccessibilityLabel("Pigeon 菜单栏")
        button.toolTip = "Pigeon 菜单栏设计预览"
        button.target = self
        button.action = #selector(toggle)
        button.sendAction(on: [.leftMouseUp, .rightMouseUp])

        let controller = NSViewController()
        let config = WKWebViewConfiguration()
        config.websiteDataStore = .nonPersistent()
        if let id = UserDefaults.standard.string(forKey: preference), demoProfiles.contains(id) {
            let script = WKUserScript(source: "window.levaDemoProfile = '\(id)';",
                                      injectionTime: .atDocumentStart, forMainFrameOnly: true)
            config.userContentController.addUserScript(script)
        }
        config.userContentController.add(self, name: "panel")
        let view = WKWebView(frame: NSRect(x: 0, y: 0, width: width, height: preferredHeight), configuration: config)
        controller.view = view
        popover.contentViewController = controller
        popover.behavior = .transient
        popover.delegate = self
        popover.contentSize = NSSize(width: width, height: preferredHeight)
        guard let resources = Bundle.main.resourceURL else { return }
        view.loadFileURL(resources.appendingPathComponent("design/index.html"), allowingReadAccessTo: resources)
        showPanel()
    }

    // Give WebKit text fields the usual Mac keyboard commands in a menu-bar app.
    private func installEditMenu() {
        let bar = NSMenu()
        let item = bar.addItem(withTitle: "编辑", action: nil, keyEquivalent: "")
        let edit = NSMenu(title: "编辑")
        item.submenu = edit
        edit.addItem(withTitle: "剪切", action: #selector(NSText.cut(_:)), keyEquivalent: "x")
        edit.addItem(withTitle: "复制", action: #selector(NSText.copy(_:)), keyEquivalent: "c")
        edit.addItem(withTitle: "粘贴", action: #selector(NSText.paste(_:)), keyEquivalent: "v")
        edit.addItem(withTitle: "全选", action: #selector(NSText.selectAll(_:)), keyEquivalent: "a")
        NSApp.mainMenu = bar
    }

    func popoverDidClose(_ notification: Notification) {
        let view = popover.contentViewController?.view as? WKWebView
        view?.evaluateJavaScript("window.dispatchEvent(new Event('leva-preview-close'))")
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
            let quit = menu.addItem(withTitle: "退出 Pigeon 设计预览", action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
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
        if let id = info["demoProfile"] as? String, demoProfiles.contains(id) {
            UserDefaults.standard.set(id, forKey: preference)
            return
        }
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
