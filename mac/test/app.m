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
// The page stands still: what it and the process that draws for it are doing.
static void watch(WKWebView *v) {
  __block int looks = 0;
  [NSTimer scheduledTimerWithTimeInterval:0.5 repeats:YES block:^(NSTimer *t) {
    if (!beat || beat.timeIntervalSinceNow > -3 || looks >= 3) return;
    beat = [NSDate dateWithTimeIntervalSinceNow:20];
    looks++;
    NSString *look = @"for p in $(pgrep -f 'com.apple.WebKit.(WebContent|GPU)'); do sample $p 1 -mayDie -file /tmp/still.$p >/dev/null 2>&1; awk '/^Process:/||/^Call graph/,/^Total number/' /tmp/still.$p | cut -c1-220 | head -${LINES_EACH:-70} | sed 's/^/STILL /'; done 1>&2";
    NSTask *task = [NSTask new];
    task.executableURL = [NSURL fileURLWithPath:@"/bin/sh"];
    task.arguments = @[@"-c", look];
    [task launchAndReturnError:nil];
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
      watch(v);
      return;
    }
  }];
}
