//go:build !windowtest

package main

// windowE2EAdditionalBrowserArgs keeps the production build free of the
// WebView2 debugging switch; only the windowtest build tag may enable it.
func windowE2EAdditionalBrowserArgs() []string {
	return nil
}
