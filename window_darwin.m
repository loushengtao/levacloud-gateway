#import <AppKit/AppKit.h>
#import <WebKit/WebKit.h>
#import "macos/PigeonMainWindow.h"

@interface PigeonHost : NSObject <NSApplicationDelegate, NSWindowDelegate, WKNavigationDelegate, WKScriptMessageHandler>
@property(retain) NSURL *page;
@property(retain) NSStatusItem *item;
@property(retain) PigeonMainWindow *mainPanel;
@property(retain) NSWindow *settings;
@end

@implementation PigeonHost
- (BOOL)localURL:(NSURL *)url {
    return [url.scheme isEqual:self.page.scheme] && [url.host isEqual:self.page.host] && [url.port isEqual:self.page.port] && [url.path isEqual:@"/"];
}
- (WKWebView *)viewForSettings:(BOOL)settings size:(NSSize)size {
    WKWebViewConfiguration *config = [[[WKWebViewConfiguration alloc] init] autorelease];
    config.websiteDataStore = [WKWebsiteDataStore nonPersistentDataStore];
    [config.userContentController addScriptMessageHandler:self name:@"panel"];
    NSDictionary *bundleVersion = @{@"version":[[NSBundle mainBundle] objectForInfoDictionaryKey:@"CFBundleShortVersionString"] ?: @"",
        @"build":@([[[NSBundle mainBundle] objectForInfoDictionaryKey:@"CFBundleVersion"] integerValue])};
    NSString *bin = NSBundle.mainBundle.executablePath;
    NSString *alias = [NSHomeDirectory() stringByAppendingPathComponent:@".local/bin/pigeon"];
    BOOL linked = [[alias stringByResolvingSymlinksInPath] isEqual:[bin stringByResolvingSymlinksInPath]];
    NSString *command = linked ? @"pigeon claude" : [NSString stringWithFormat:@"'%@' claude",[bin stringByReplacingOccurrencesOfString:@"'" withString:@"'\\''"]];
    NSDictionary *boot = @{@"pigeonCLICommand":command, @"pigeonSeparateSettings":@(settings), @"pigeonBundleVersion":bundleVersion, @"pigeonSession": self.page.fragment ?: @""};
    NSData *data = [NSJSONSerialization dataWithJSONObject:boot options:0 error:nil];
    NSString *json = [[[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding] autorelease];
    NSString *script = [NSString stringWithFormat:@"Object.assign(window,%@);document.documentElement.dataset.native='yes';",json];
    [config.userContentController addUserScript:[[[WKUserScript alloc] initWithSource:script injectionTime:WKUserScriptInjectionTimeAtDocumentStart forMainFrameOnly:YES] autorelease]];
    WKWebView *view = [[[WKWebView alloc] initWithFrame:NSMakeRect(0,0,size.width,size.height) configuration:config] autorelease];
    view.navigationDelegate = self;
    NSURLComponents *components = [NSURLComponents componentsWithURL:self.page resolvingAgainstBaseURL:NO];
    components.fragment = nil;
    [view loadRequest:[NSURLRequest requestWithURL:components.URL]];
    return view;
}
- (void)applicationDidFinishLaunching:(NSNotification *)note {
    self.item = [[NSStatusBar systemStatusBar] statusItemWithLength:NSSquareStatusItemLength];
    NSStatusBarButton *button = self.item.button;
    NSImage *mark = [[NSBundle mainBundle] imageForResource:@"pigeon-template"];
    mark.size = NSMakeSize(21,21); mark.template = YES;
    button.image = mark;
    if (!mark) button.title = @"P";
    button.toolTip = @"Pigeon";
    [button setAccessibilityLabel:@"Pigeon 菜单栏"];
    button.target = self; button.action = @selector(toggle:);
    [button sendActionOn:NSEventMaskLeftMouseUp | NSEventMaskRightMouseUp];
    WKWebView *view = [self viewForSettings:NO size:NSMakeSize(440,456)];
    self.mainPanel = [[[PigeonMainWindow alloc] initWithContent:view settingsTarget:self action:@selector(showSettings:)] autorelease];
    self.mainPanel.delegate = self;
    [self showPanel];
}
- (void)notifyPanel:(NSString *)event {
    NSString *script = [NSString stringWithFormat:@"window.dispatchEvent(new Event('%@'))",event];
    [(WKWebView *)self.mainPanel.contentView evaluateJavaScript:script completionHandler:nil];
}
- (void)showPanel {
    [self.mainPanel bringForward];
    [self notifyPanel:@"pigeon-show"];
}
- (void)revealMain:(id)sender { [self showPanel]; }
- (void)showSettings:(id)sender {
    if (!self.settings) {
        self.settings = [[[NSWindow alloc] initWithContentRect:NSMakeRect(0,0,760,475)
            styleMask:NSWindowStyleMaskTitled | NSWindowStyleMaskClosable | NSWindowStyleMaskResizable | NSWindowStyleMaskMiniaturizable
            backing:NSBackingStoreBuffered defer:NO] autorelease];
        self.settings.title=@"Pigeon 设置"; self.settings.minSize=NSMakeSize(440,330); self.settings.releasedWhenClosed=NO;
        self.settings.contentView=[self viewForSettings:YES size:NSMakeSize(760,475)];
        [self.settings setFrameAutosaveName:@"PigeonPreferences"]; if (![self.settings setFrameUsingName:@"PigeonPreferences"]) [self.settings center];
    }
    [NSApp activateIgnoringOtherApps:YES]; [self.settings makeKeyAndOrderFront:nil];
}
- (void)toggle:(id)sender {
    NSEvent *event=NSApp.currentEvent;
    if (event.type==NSEventTypeRightMouseUp || (event.modifierFlags & NSEventModifierFlagControl)) {
        NSMenu *menu=[[[NSMenu alloc] init] autorelease];
        [menu addItemWithTitle:@"Pigeon 设置…" action:@selector(showSettings:) keyEquivalent:@","].target=self;
        [menu addItem:[NSMenuItem separatorItem]];
        [menu addItemWithTitle:@"退出 Pigeon" action:@selector(terminate:) keyEquivalent:@"q"].target=NSApp;
        [menu popUpMenuPositioningItem:nil atLocation:NSZeroPoint inView:self.item.button];
    } else [self showPanel];
}
- (BOOL)applicationShouldTerminateAfterLastWindowClosed:(NSApplication *)sender { return NO; }
- (void)windowWillClose:(NSNotification *)note { [self notifyPanel:@"pigeon-hide"]; }
- (void)windowDidMiniaturize:(NSNotification *)note { [self notifyPanel:@"pigeon-hide"]; }
- (void)windowDidDeminiaturize:(NSNotification *)note { [self notifyPanel:@"pigeon-show"]; }
- (void)windowWillStartLiveResize:(NSNotification *)note {
    [[NSUserDefaults standardUserDefaults] setBool:YES forKey:@"PigeonMainManuallySized"];
}
- (BOOL)windowShouldZoom:(NSWindow *)window toFrame:(NSRect)frame {
    [[NSUserDefaults standardUserDefaults] setBool:YES forKey:@"PigeonMainManuallySized"];
    return YES;
}
- (void)windowDidMove:(NSNotification *)note { [self.mainPanel saveFrameUsingName:@"PigeonMainWindow"]; }
- (void)windowDidEndLiveResize:(NSNotification *)note { [self.mainPanel saveFrameUsingName:@"PigeonMainWindow"]; }
- (BOOL)applicationShouldHandleReopen:(NSApplication *)app hasVisibleWindows:(BOOL)visible { [self showPanel]; return YES; }
- (void)webView:(WKWebView *)web decidePolicyForNavigationAction:(WKNavigationAction *)action decisionHandler:(void (^)(WKNavigationActionPolicy))choose {
    if (action.targetFrame.mainFrame && [self localURL:action.request.URL]) { choose(WKNavigationActionPolicyAllow); return; }
    choose(WKNavigationActionPolicyCancel);
}
- (void)userContentController:(WKUserContentController *)controller didReceiveScriptMessage:(WKScriptMessage *)message {
    if (!message.frameInfo.mainFrame || ![self localURL:message.frameInfo.request.URL] || ![message.body isKindOfClass:[NSDictionary class]]) return;
    NSDictionary *info=message.body;
    if ([info[@"openSettings"] isEqual:@YES]) { [self showSettings:nil]; return; }
    if ([info[@"openReleases"] isEqual:@YES]) { [[NSWorkspace sharedWorkspace] openURL:[NSURL URLWithString:@"https://github.com/loushengtao/levacloud-gateway/releases/latest"]]; return; }
    if (message.webView==self.settings.contentView && [info[@"manageAccess"] isEqual:@YES]) {
        [self.settings close]; [self showPanel]; [self notifyPanel:@"pigeon-manage-access"]; return;
    }
    if (message.webView==self.settings.contentView && [info[@"closeSettings"] isEqual:@YES]) { [self.settings close]; return; }
    if ([info[@"appearance"] isKindOfClass:[NSString class]]) {
        NSString *v=info[@"appearance"];
        NSApp.appearance=[v isEqual:@"dark"]?[NSAppearance appearanceNamed:NSAppearanceNameDarkAqua]:[v isEqual:@"light"]?[NSAppearance appearanceNamed:NSAppearanceNameAqua]:nil;
    }
    if (message.webView != self.mainPanel.contentView) return;
    if ([info[@"close"] isEqual:@YES]) { [self.mainPanel performClose:nil]; return; }
    NSNumber *height = info[@"height"];
    if ([height isKindOfClass:[NSNumber class]]) [self.mainPanel fitContentHeight:height.doubleValue];
}
@end

static void menus(PigeonHost *owner) {
    NSMenu *bar=[[[NSMenu alloc] init] autorelease]; [NSApp setMainMenu:bar];
    NSMenu *app=[[[NSMenu alloc] init] autorelease];
    [bar addItemWithTitle:@"Pigeon" action:nil keyEquivalent:@""].submenu=app;
    [app addItemWithTitle:@"设置…" action:@selector(showSettings:) keyEquivalent:@","].target=owner;
    [app addItemWithTitle:@"退出 Pigeon" action:@selector(terminate:) keyEquivalent:@"q"];
    NSMenu *windows = [[[NSMenu alloc] initWithTitle:@"窗口"] autorelease];
    [bar addItemWithTitle:@"窗口" action:nil keyEquivalent:@""].submenu = windows;
    [windows addItemWithTitle:@"显示 Pigeon" action:@selector(revealMain:) keyEquivalent:@""].target = owner;
    [windows addItemWithTitle:@"最小化" action:@selector(performMiniaturize:) keyEquivalent:@"m"];
    [windows addItemWithTitle:@"关闭窗口" action:@selector(performClose:) keyEquivalent:@"w"];
    [NSApp setWindowsMenu:windows];
    NSMenu *edit=[[[NSMenu alloc] initWithTitle:@"编辑"] autorelease];
    [bar addItemWithTitle:@"编辑" action:nil keyEquivalent:@""].submenu=edit;
    [edit addItemWithTitle:@"剪切" action:@selector(cut:) keyEquivalent:@"x"];
    [edit addItemWithTitle:@"复制" action:@selector(copy:) keyEquivalent:@"c"];
    [edit addItemWithTitle:@"粘贴" action:@selector(paste:) keyEquivalent:@"v"];
    [edit addItemWithTitle:@"全选" action:@selector(selectAll:) keyEquivalent:@"a"];
}
void levaWindow(const char *url) {
    @autoreleasepool {
        [NSApplication sharedApplication]; [NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
        PigeonHost *owner=[[PigeonHost alloc] init]; owner.page=[NSURL URLWithString:[NSString stringWithUTF8String:url]];
        NSApp.delegate=owner; menus(owner); [NSApp run]; [owner release];
    }
}
void levaError(const char *msg) {
    @autoreleasepool {
        [NSApplication sharedApplication]; NSAlert *alert=[[[NSAlert alloc] init] autorelease];
        alert.messageText=@"Pigeon"; alert.informativeText=[NSString stringWithUTF8String:msg]; [alert runModal];
    }
}
