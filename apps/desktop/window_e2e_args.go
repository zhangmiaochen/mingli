//go:build windowtest

package main

import (
	"os"
	"strings"
)

// windowE2EAdditionalBrowserArgs is compiled only into test binaries built
// with -tags windowtest (see scripts/desktop-window-e2e.ps1). It enables a
// loopback WebView2 debugging port so the real-window E2E can attach
// Playwright to the embedded WebView2 and exercise the actual Wails runtime,
// embedded assets and Go bindings. Production builds compile
// window_e2e_args_default.go and never expose this switch.
func windowE2EAdditionalBrowserArgs() []string {
	port := strings.TrimSpace(os.Getenv("MINGLI_DESKTOP_WINDOW_E2E_PORT"))
	if port == "" {
		return nil
	}
	return []string{"--remote-debugging-port=" + port}
}
