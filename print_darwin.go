package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework WebKit
#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>

// Completion sink for runOperationModalForWindow:. The delegate must be kept
// alive for the duration of the operation and must implement the selector,
// so a static shared instance is used instead of a nil delegate.
@interface MDPrintDelegate : NSObject
- (void)printOperationDidRun:(NSPrintOperation *)operation success:(BOOL)success contextInfo:(void *)contextInfo;
@end
@implementation MDPrintDelegate
- (void)printOperationDidRun:(NSPrintOperation *)operation success:(BOOL)success contextInfo:(void *)contextInfo {
    // Nothing to do: the print result is not needed.
}
@end

static MDPrintDelegate *g_printDelegate = nil;

// Finds the viewer's WKWebView. webview sets it as the window's contentView,
// but search one level of subviews as a fallback.
static WKWebView *mdFindWebView(NSView *view, int depth) {
	if ([view isKindOfClass:[WKWebView class]]) return (WKWebView *)view;
	if (depth <= 0) return nil;
	for (NSView *sub in [view subviews]) {
		WKWebView *found = mdFindWebView(sub, depth - 1);
		if (found) return found;
	}
	return nil;
}

// Runs on the main queue: shows the native print panel for the web view.
// WKWebView ignores window.print() (webview installs no UI delegate for it),
// so the page routes its print button here instead. Signature must match
// dispatch_function_t (void (*)(void *)).
static void mdPrintOnMainQueue(void *context) {
	@autoreleasepool {
		NSWindow *window = [NSApp keyWindow];
		if (!window) window = [NSApp mainWindow];
		if (!window) return;
		WKWebView *web = mdFindWebView([window contentView], 2);
		if (!web) return;

		NSPrintInfo *info = [NSPrintInfo sharedPrintInfo];
		NSPrintOperation *op = nil;
		if (@available(macOS 11.0, *)) {
			op = [web printOperationWithPrintInfo:info];
		} else {
			// Pre-11 systems only have the private SPI.
			SEL sel = NSSelectorFromString(@"_printOperationWithPrintInfo:");
			if ([web respondsToSelector:sel]) {
				op = [web performSelector:sel withObject:info];
			}
		}
		if (!op) return;

		op.showsPrintPanel = YES;
		op.showsProgressPanel = NO;
		// Without a frame the operation crashes inside knowsPageRange:.
		op.view.frame = [web bounds];

		if (!g_printDelegate) g_printDelegate = [[MDPrintDelegate alloc] init];
		// runOperation would block/misbehave with WKWebView; the modal form
		// runs the job asynchronously and needs a live run loop.
		[op runOperationModalForWindow:window
							  delegate:g_printDelegate
						didRunSelector:@selector(printOperationDidRun:success:contextInfo:)
						 contextInfo:NULL];
	}
}

// Must be safe to call from any thread: hop to the main queue.
static void mdPrintRequest(void) {
	dispatch_async_f(dispatch_get_main_queue(), NULL, mdPrintOnMainQueue);
}
*/
import "C"

// nativePrint shows the native print dialog for the viewer's WKWebView.
func nativePrint() {
	C.mdPrintRequest()
}
