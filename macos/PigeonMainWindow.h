#import <AppKit/AppKit.h>

NS_ASSUME_NONNULL_BEGIN
@interface PigeonMainWindow : NSWindow
- (instancetype)initWithContent:(NSView *)view settingsTarget:(id)target action:(SEL)action;
- (void)bringForward;
- (void)fitContentHeight:(CGFloat)height;
@end
NS_ASSUME_NONNULL_END
