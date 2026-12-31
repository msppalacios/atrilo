// Loaded into the packaged app: gives its own web view a script and prints what the page says.
#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
@interface Ear : NSObject <WKScriptMessageHandler> @end
@implementation Ear
- (void)userContentController:(WKUserContentController *)c didReceiveScriptMessage:(WKScriptMessage *)m {
  fprintf(stderr, "DRIVE %s\n", [[m.body description] UTF8String]); fflush(stderr);
}
@end
static WKWebView *look(NSView *v) {
  if ([v isKindOfClass:WKWebView.class]) return (WKWebView *)v;
  for (NSView *s in v.subviews) { WKWebView *w = look(s); if (w) return w; }
  return nil;
}
__attribute__((constructor)) static void begin(void) {
  if (![NSProcessInfo.processInfo.processName isEqual:@"Atrilo"]) return;
  // What the app starts gets its own trouble, not this.
  const char *next = getenv("DRIVE_NEXT");
  if (next && *next) setenv("DYLD_INSERT_LIBRARIES", next, 1); else unsetenv("DYLD_INSERT_LIBRARIES");
  [NSTimer scheduledTimerWithTimeInterval:0.01 repeats:YES block:^(NSTimer *t) {
    for (NSWindow *w in NSApp.windows) {
      WKWebView *v = w.contentView ? look(w.contentView) : nil;
      if (!v) continue;
      [t invalidate];
      NSString *js = [NSString stringWithContentsOfFile:@(getenv("DRIVE_JS")) encoding:NSUTF8StringEncoding error:nil];
      NSData *book = [NSData dataWithContentsOfFile:@(getenv("DRIVE_BOOK"))];
      js = [NSString stringWithFormat:@"window.__epub='%@';\n%@", [book base64EncodedStringWithOptions:0], js];
      [v.configuration.userContentController addScriptMessageHandler:[Ear new] name:@"drive"];
      [v.configuration.userContentController addUserScript:[[WKUserScript alloc] initWithSource:js injectionTime:WKUserScriptInjectionTimeAtDocumentStart forMainFrameOnly:YES]];
      fprintf(stderr, "DRIVE hooked\n");
      return;
    }
  }];
}
