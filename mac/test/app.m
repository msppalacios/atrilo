// Loaded into the packaged app by app.sh: gives its web view app.js, and prints what that says.
#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
static NSDate *beat;
@interface Ear : NSObject <WKScriptMessageHandler> @end
@implementation Ear
- (void)userContentController:(WKUserContentController *)c didReceiveScriptMessage:(WKScriptMessage *)m {
  beat = NSDate.date;
  if ([m.body isEqual:@"beat"]) return;
  fprintf(stderr, "APP %s\n", [[m.body description] UTF8String]); fflush(stderr);
}
@end
static WKWebView *look(NSView *v) {
  if ([v isKindOfClass:WKWebView.class]) return (WKWebView *)v;
  for (NSView *s in v.subviews) { WKWebView *w = look(s); if (w) return w; }
  return nil;
}
// The page stands still: what it, the process that draws for it and the app are doing.
// On a thread of its own, since the app may be waiting too.
static void watch(void) {
  [NSThread detachNewThreadWithBlock:^{
    for (int looks = 0; looks < 3;) {
      usleep(500000);
      if (!beat || beat.timeIntervalSinceNow > -3) continue;
      looks++;
      system("for p in $(pgrep -f 'com.apple.WebKit.(WebContent|GPU)') $(pgrep -x Atrilo); do sample $p 1 -mayDie -file /tmp/still.$p >/dev/null 2>&1; "
             "awk '/^Process:/||/^Call graph/,/^Total number/' /tmp/still.$p | cut -c1-220 | head -${LINES_EACH:-70} | sed 's/^/STILL /'; done 1>&2");
      beat = [NSDate dateWithTimeIntervalSinceNow:15];
    }
  }];
}
__attribute__((constructor)) static void begin(void) {
  if (![NSProcessInfo.processInfo.processName isEqual:@"Atrilo"]) return;
  // What the app starts gets its own trouble, not this.
  const char *next = getenv("APP_NEXT");
  if (next && *next) setenv("DYLD_INSERT_LIBRARIES", next, 1); else unsetenv("DYLD_INSERT_LIBRARIES");
  [NSTimer scheduledTimerWithTimeInterval:0.01 repeats:YES block:^(NSTimer *t) {
    for (NSWindow *w in NSApp.windows) {
      WKWebView *v = w.contentView ? look(w.contentView) : nil;
      if (!v) continue;
      [t invalidate];
      NSString *js = [NSString stringWithContentsOfFile:@(getenv("APP_JS")) encoding:NSUTF8StringEncoding error:nil];
      NSData *book = [NSData dataWithContentsOfFile:@(getenv("APP_BOOK"))];
      js = [NSString stringWithFormat:@"window.__epub='%@';\n%@", [book base64EncodedStringWithOptions:0], js];
      [v.configuration.userContentController addScriptMessageHandler:[Ear new] name:@"app"];
      [v.configuration.userContentController addUserScript:[[WKUserScript alloc] initWithSource:js injectionTime:WKUserScriptInjectionTimeAtDocumentStart forMainFrameOnly:YES]];
      fprintf(stderr, "APP hooked\n");
      // Where the window's buttons stand, from its top left corner.
      [NSTimer scheduledTimerWithTimeInterval:3 repeats:NO block:^(NSTimer *t) {
        for (NSWindowButton b = NSWindowCloseButton; b <= NSWindowZoomButton; b++) {
          NSButton *one = [w standardWindowButton:b];
          NSRect r = [one convertRect:one.bounds toView:nil];
          fprintf(stderr, "APP window button %ld: %.0f from the left, %.0f from the top, %.0f wide\n", (long)b, r.origin.x, w.frame.size.height - NSMaxY(r), r.size.width);
        }
        NSView *under = [w.contentView.superview hitTest:NSMakePoint(200, w.frame.size.height - 58)];
        fprintf(stderr, "APP a press 58 below the top reaches %s, the page may start at %.0f\n", under.className.UTF8String, w.frame.size.height - NSMaxY(w.contentLayoutRect));
      }];
      watch();
      return;
    }
  }];
}
