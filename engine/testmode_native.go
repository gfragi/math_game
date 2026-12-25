//go:build !js || !wasm

package engine

import "os"

func testRequested() bool { return os.Getenv("TSANTA_TEST") == "1" }
