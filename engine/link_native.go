//go:build !js || !wasm

package engine

import (
	"log"
	"os/exec"
	"runtime"
)

func (l Link) Show() {}
func (l Link) Hide() {}

// browserCommand is the command that opens url in the default browser.
func browserCommand(goos, url string) []string {
	switch goos {
	case "darwin":
		return []string{"open", url}
	case "windows":
		return []string{"rundll32", "url.dll,FileProtocolHandler", url}
	}
	return []string{"xdg-open", url}
}

// Click opens the page in the default browser.
func (l Link) Click() {
	args := browserCommand(runtime.GOOS, l.URL)
	cmd := exec.Command(args[0], args[1:]...)
	if err := cmd.Start(); err != nil {
		log.Printf("could not open %s: %v", l.URL, err)
		return
	}
	go func() { _ = cmd.Wait() }()
}
