#import "macos/PigeonMainWindow.h"
#import <math.h>

// Shared by the installed gateway and its isolated design preview.
@implementation PigeonMainWindow
- (instancetype)initWithContent:(NSView *)view settingsTarget:(id)target action:(SEL)action {
    self = [super initWithContentRect:NSMakeRect(0, 0, 440, 456)
                            styleMask:NSWindowStyleMaskTitled | NSWindowStyleMaskClosable |
                                      NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable
                              backing:NSBackingStoreBuffered defer:NO];
    if (!self) return nil;
    self.title = @"Pigeon";
    self.movable = YES;
    self.movableByWindowBackground = YES;
    self.releasedWhenClosed = NO;
    self.contentMinSize = NSMakeSize(340, 175);
    self.contentView = view;

    NSImage *mark = [[NSBundle mainBundle] imageForResource:@"pigeon-template"];
    mark.template = YES;
    if (mark) {
        NSImageView *bird = [NSImageView imageViewWithImage:mark];
        bird.imageScaling = NSImageScaleProportionallyUpOrDown;
        bird.frame = NSMakeRect(0, 0, 22, 18);
        NSTitlebarAccessoryViewController *leading = [[[NSTitlebarAccessoryViewController alloc] init] autorelease];
        leading.layoutAttribute = NSLayoutAttributeLeft;
        leading.view = bird;
        [self addTitlebarAccessoryViewController:leading];
    }
    NSImage *gear = [NSImage imageWithSystemSymbolName:@"gearshape" accessibilityDescription:@"Pigeon 设置"];
    NSButton *settings = [NSButton buttonWithImage:gear target:target action:action];
    settings.bordered = NO;
    settings.toolTip = @"Pigeon 设置 (⌘,)";
    settings.frame = NSMakeRect(0, 0, 36, 24);
    NSTitlebarAccessoryViewController *trailing = [[[NSTitlebarAccessoryViewController alloc] init] autorelease];
    trailing.layoutAttribute = NSLayoutAttributeRight;
    trailing.view = settings;
    [self addTitlebarAccessoryViewController:trailing];

    if (![self setFrameUsingName:@"PigeonMainWindow"]) [self center];
    [self setFrameAutosaveName:@"PigeonMainWindow"];
    return self;
}
- (void)bringForward {
    if (self.miniaturized) [self deminiaturize:nil];
    // AppKit normally moves windows when displays change. Recover a saved
    // frame as well if its title bar is completely outside all usable screens.
    BOOL reachable = NO;
    for (NSScreen *screen in NSScreen.screens) {
        NSRect top = NSMakeRect(NSMinX(self.frame), NSMaxY(self.frame)-24, NSWidth(self.frame), 24);
        if (NSWidth(NSIntersectionRect(top, screen.visibleFrame)) >= 70) { reachable = YES; break; }
    }
    if (!reachable) [self center];
    [NSApp activateIgnoringOtherApps:YES];
    [self makeKeyAndOrderFront:nil];
}
- (void)fitContentHeight:(CGFloat)height {
    if (!isfinite(height) || height <= 0 || self.inLiveResize || self.miniaturized ||
        [[NSUserDefaults standardUserDefaults] boolForKey:@"PigeonMainManuallySized"]) return;
    NSScreen *screen = self.screen ?: NSScreen.mainScreen;
    if (!screen) return;
    NSRect old = self.frame;
    CGFloat chrome = NSHeight(old) - NSHeight([self contentRectForFrameRect:old]);
    CGFloat desired = MIN(screen.visibleFrame.size.height, MAX(self.contentMinSize.height, ceil(height)) + chrome);
    if (fabs(desired - NSHeight(old)) < 1) return;
    NSRect next = NSMakeRect(old.origin.x, NSMaxY(old)-desired, old.size.width, desired);
    // A growing panel at the screen bottom must stay reachable.
    next.origin.y = MAX(next.origin.y, NSMinY(screen.visibleFrame));
    [self setFrame:next display:YES animate:NO];
}
@end
