#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>

@interface LevaWindow : NSObject <NSApplicationDelegate, WKNavigationDelegate>
@property(retain) NSWindow *window;
@property(retain) NSURL *page;
@end

@implementation LevaWindow
- (void)applicationDidFinishLaunching:(NSNotification *)notice {
    self.window = [[[NSWindow alloc] initWithContentRect:NSMakeRect(0, 0, 1070, 810)
        styleMask:(NSWindowStyleMaskTitled | NSWindowStyleMaskClosable |
                   NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable)
        backing:NSBackingStoreBuffered defer:NO] autorelease];
    self.window.title = @"Levacloud Gateway";
    self.window.minSize = NSMakeSize(525, 500);
    self.window.releasedWhenClosed = NO;
    WKWebViewConfiguration *config = [[[WKWebViewConfiguration alloc] init] autorelease];
    config.websiteDataStore = [WKWebsiteDataStore nonPersistentDataStore];
    WKWebView *view = [[[WKWebView alloc] initWithFrame:self.window.contentView.bounds
                                          configuration:config] autorelease];
    view.navigationDelegate = self;
    self.window.contentView = view;
    [self.window center];
    [self.window makeKeyAndOrderFront:nil];
    [view loadRequest:[NSURLRequest requestWithURL:self.page]];
    [NSApp activateIgnoringOtherApps:YES];
}
- (void)webView:(WKWebView *)webView decidePolicyForNavigationAction:(WKNavigationAction *)action
    decisionHandler:(void (^)(WKNavigationActionPolicy))choose {
    NSURL *url = action.request.URL;
    if ([url.scheme isEqual:self.page.scheme] && [url.host isEqual:self.page.host] && [url.port isEqual:self.page.port]) {
        choose(WKNavigationActionPolicyAllow);
    } else {
        if (action.navigationType == WKNavigationTypeLinkActivated && [url.scheme isEqual:@"https"]
            && [url.host isEqual:@"levacloud.cc"]) [[NSWorkspace sharedWorkspace] openURL:url];
        choose(WKNavigationActionPolicyCancel);
    }
}
- (BOOL)applicationShouldHandleReopen:(NSApplication *)app hasVisibleWindows:(BOOL)visible {
    [self.window makeKeyAndOrderFront:nil]; return YES;
}
@end

static void menus(void) {
    NSMenu *bar = [[[NSMenu alloc] init] autorelease];
    [NSApp setMainMenu:bar];
    NSMenuItem *item = [bar addItemWithTitle:@"" action:nil keyEquivalent:@""];
    NSMenu *app = [[[NSMenu alloc] init] autorelease]; [item setSubmenu:app];
    [app addItemWithTitle:@"退出 Levacloud Gateway" action:@selector(terminate:) keyEquivalent:@"q"];
    NSMenuItem *edit = [bar addItemWithTitle:@"编辑" action:nil keyEquivalent:@""];
    NSMenu *menu = [[[NSMenu alloc] initWithTitle:@"编辑"] autorelease]; [edit setSubmenu:menu];
    [menu addItemWithTitle:@"剪切" action:@selector(cut:) keyEquivalent:@"x"];
    [menu addItemWithTitle:@"复制" action:@selector(copy:) keyEquivalent:@"c"];
    [menu addItemWithTitle:@"粘贴" action:@selector(paste:) keyEquivalent:@"v"];
    [menu addItemWithTitle:@"全选" action:@selector(selectAll:) keyEquivalent:@"a"];
}
void levaWindow(const char *url) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
        LevaWindow *owner = [[LevaWindow alloc] init];
        owner.page = [NSURL URLWithString:[NSString stringWithUTF8String:url]];
        NSApp.delegate = owner;
        menus();
        [NSApp run];
        [owner release];
    }
}
void levaError(const char *msg) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        NSAlert *alert = [[[NSAlert alloc] init] autorelease];
        alert.messageText = @"Levacloud Gateway";
        alert.informativeText = [NSString stringWithUTF8String:msg];
        [alert runModal];
    }
}
