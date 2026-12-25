//go:build js && wasm

package engine

import "syscall/js"

func testRequested() bool {
	loc := js.Global().Get("location")
	return loc.Truthy() && testInQuery(loc.Get("search").String())
}
