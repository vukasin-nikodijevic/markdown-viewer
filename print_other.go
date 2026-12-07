//go:build !darwin

package main

// nativePrint is a no-op outside macOS: WebKitGTK and WebView2 honor
// window.print() directly, so the page JS never calls this there.
func nativePrint() {}
