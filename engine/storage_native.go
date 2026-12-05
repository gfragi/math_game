//go:build !js || !wasm

package engine

import (
	"os"
	"path/filepath"
)

// saveDir is where native saves go; tests point it at a temp folder.
var saveDir = func() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return home
}

func savePath(key string) string {
	return filepath.Join(saveDir(), "."+key+".json")
}

func readSave(key string) ([]byte, bool) {
	b, err := os.ReadFile(savePath(key))
	return b, err == nil
}

func writeSave(key string, b []byte) {
	_ = os.WriteFile(savePath(key), b, 0644)
}
