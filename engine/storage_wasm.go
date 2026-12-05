//go:build js && wasm

package engine

import "syscall/js"

func localStorage() (js.Value, bool) {
	s := js.Global().Get("localStorage")
	return s, !s.IsUndefined() && !s.IsNull()
}

func readSave(key string) ([]byte, bool) {
	s, ok := localStorage()
	if !ok {
		return nil, false
	}
	item := s.Call("getItem", key)
	if item.IsNull() || item.IsUndefined() {
		return nil, false
	}
	return []byte(item.String()), true
}

func writeSave(key string, b []byte) {
	if s, ok := localStorage(); ok {
		s.Call("setItem", key, string(b))
	}
}
