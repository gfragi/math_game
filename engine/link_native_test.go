//go:build !js || !wasm

package engine

import (
	"slices"
	"testing"
)

func TestBrowserCommand(t *testing.T) {
	const url = "https://example.com/a?b=1&c=2"
	for goos, name := range map[string]string{"darwin": "open", "windows": "rundll32", "linux": "xdg-open"} {
		args := browserCommand(goos, url)
		if args[0] != name || !slices.Contains(args, url) {
			t.Errorf("%s: %v", goos, args)
		}
	}
}
