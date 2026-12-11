module md-viewer

go 1.22.2

require (
	github.com/fsnotify/fsnotify v1.7.0
	github.com/webview/webview_go v0.0.0-20240831120633-6173450d4dd6
	github.com/yuin/goldmark v1.8.5
)

require golang.org/x/sys v0.4.0 // indirect

// Vendored copy of webview_go (v0.0.0-20240831120633 = latest upstream,
// dormant since 2024-08) with a one-line fix in libs/webview/include/webview.h:
// the GTK eval path looked up "libwebkit2gtk-4.1.so" via dlopen(RTLD_NOLOAD),
// which never matches the loaded SONAME on runtime-only systems, making
// w.Eval() a silent no-op on Linux. See third_party/webview_go.
replace github.com/webview/webview_go => ./third_party/webview_go
