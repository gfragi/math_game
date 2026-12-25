//go:build !js || !wasm

package engine

import "testing"

func TestSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	saveDir = func() string { return dir }
	type s struct{ N int }
	var got s
	if LoadJSON("k", &got) {
		t.Fatal("no save yet, LoadJSON should report false")
	}
	SaveJSON("k", s{N: 7})
	if !LoadJSON("k", &got) || got.N != 7 {
		t.Fatalf("got %+v", got)
	}
	if savePath("mikroi_mathimatikoi_save") != dir+"/.mikroi_mathimatikoi_save.json" {
		t.Error("native save path for the math game changed; old saves would be lost")
	}
}

// Test mode reads the real save but must never change it.
func TestTestModeSavesNothing(t *testing.T) {
	dir := t.TempDir()
	saveDir = func() string { return dir }
	SaveJSON("k", 7)
	TestMode = true
	defer func() { TestMode = false }()
	SaveJSON("k", 99)
	var got int
	if !LoadJSON("k", &got) || got != 7 {
		t.Fatalf("test mode changed the save: %d", got)
	}
}
