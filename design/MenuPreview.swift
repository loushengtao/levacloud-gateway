import AppKit
import WebKit

// This bundle reads only its packaged demo. It has no connection to the gateway.
final class Preview: NSObject, NSApplicationDelegate, NSPopoverDelegate, WKScriptMessageHandler {
    private let popover = NSPopover()
    private var statusItem: NSStatusItem!
    private let preferredHeight: CGFloat = 495
    private let width: CGFloat = 416
    private var settingsWindow: NSWindow?
    private let settingsPreference = "pigeon-preview-preferences-v1"
    private let preference = "preview-bound-key-v1"
    private let demoProfiles = ["limited", "wallet"]

    func applicationDidFinishLaunching(_ notification: Notification) {
        applyAppearance(UserDefaults.standard.dictionary(forKey: settingsPreference)?["appearance"] as? String)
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
        let view = webView(size: NSSize(width: width, height: preferredHeight), settings: false)
        controller.view = view
        popover.contentViewController = controller
        popover.behavior = .transient
        popover.delegate = self
        popover.contentSize = NSSize(width: width, height: preferredHeight)
        showPanel()
    }

    private func applyAppearance(_ appearance: String?) {
        switch appearance {
        case "dark": NSApp.appearance = NSAppearance(named: .darkAqua)
        case "light": NSApp.appearance = NSAppearance(named: .aqua)
        default: NSApp.appearance = nil
        }
    }

    private func webView(size: NSSize, settings: Bool) -> WKWebView {
        let config = WKWebViewConfiguration()
        config.websiteDataStore = .nonPersistent()
        config.userContentController.add(self, name: "panel")
        let bundle = Bundle.main
        var bootstrap: [String: Any] = [
            "pigeonSeparateSettings": settings,
            "pigeonSavedPreferences": UserDefaults.standard.dictionary(forKey: settingsPreference) ?? [:],
            "pigeonBundleVersion": [
                "version": bundle.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "",
                "build": Int(bundle.object(forInfoDictionaryKey: "CFBundleVersion") as? String ?? "") ?? 0
            ] as [String: Any]
        ]
        if let id = UserDefaults.standard.string(forKey: preference), demoProfiles.contains(id) {
            bootstrap["levaDemoProfile"] = id
        }
        if settings, let url = bundle.url(forResource: "preview-release", withExtension: "json", subdirectory: "design"),
           let data = try? Data(contentsOf: url), let release = try? JSONSerialization.jsonObject(with: data) {
            bootstrap["pigeonPreviewRelease"] = release
        }
        if let data = try? JSONSerialization.data(withJSONObject: bootstrap), let json = String(data: data, encoding: .utf8) {
            let script = WKUserScript(source: "Object.assign(window, \(json));", injectionTime: .atDocumentStart, forMainFrameOnly: true)
            config.userContentController.addUserScript(script)
        }
        let view = WKWebView(frame: NSRect(origin: .zero, size: size), configuration: config)
        if let resources = bundle.resourceURL {
            view.loadFileURL(resources.appendingPathComponent("design/index.html"), allowingReadAccessTo: resources)
        }
        return view
    }

    @objc private func showSettings() {
        if settingsWindow == nil {
            let size = NSSize(width: 760, height: 476)
            let window = NSWindow(contentRect: NSRect(origin: .zero, size: size), styleMask: [.titled, .closable, .resizable, .miniaturizable], backing: .buffered, defer: false)
            window.title = "Pigeon 设置"
            window.minSize = NSSize(width: 430, height: 330)
            window.isReleasedWhenClosed = false
            window.contentView = webView(size: size, settings: true)
            window.center()
            settingsWindow = window
        }
        popover.performClose(nil)
        NSApp.activate(ignoringOtherApps: true)
        settingsWindow?.makeKeyAndOrderFront(nil)
    }

    // Give WebKit text fields the usual Mac keyboard commands in a menu-bar app.
    private func installEditMenu() {
        let bar = NSMenu()
        let appItem = bar.addItem(withTitle: "Pigeon", action: nil, keyEquivalent: "")
        let appMenu = NSMenu(title: "Pigeon")
        appItem.submenu = appMenu
        let settings = appMenu.addItem(withTitle: "设置…", action: #selector(showSettings), keyEquivalent: ",")
        settings.target = self
        appMenu.addItem(withTitle: "退出 Pigeon 设计预览", action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q").target = NSApp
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
            menu.addItem(withTitle: "设置…", action: #selector(showSettings), keyEquivalent: ",").target = self
            menu.addItem(.separator())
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
        if info["openSettings"] as? Bool == true { showSettings(); return }
        if let settings = settingsWindow?.contentView as? WKWebView, message.webView === settings {
            if info["closeSettings"] as? Bool == true { settingsWindow?.close(); return }
            if let prefs = info["preferences"] as? [String: String] {
                UserDefaults.standard.set(prefs, forKey: settingsPreference)
                applyAppearance(prefs["appearance"])
                let panel = popover.contentViewController?.view as? WKWebView
                panel?.callAsyncJavaScript("window.pigeonReceivePreferences(prefs)", arguments: ["prefs": prefs], in: nil, in: .page, completionHandler: nil)
            }
            return
        }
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
