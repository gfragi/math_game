//go:build js && wasm

package engine

import (
	"fmt"
	"syscall/js"
)

const linkID = "game-link"

// Show keeps the real link over the button. Call it on every frame the button
// is visible, so it follows a resized or rotated screen.
func (l Link) Show() {
	doc := js.Global().Get("document")
	canvas := doc.Call("querySelector", "canvas")
	if !canvas.Truthy() {
		return
	}
	a := doc.Call("getElementById", linkID)
	if !a.Truthy() {
		a = doc.Call("createElement", "a")
		a.Set("id", linkID)
		a.Set("href", l.URL)
		a.Set("target", "_blank")
		a.Set("rel", "noopener noreferrer")
		a.Call("setAttribute", "aria-label", l.Label)
		doc.Get("body").Call("appendChild", a)
	}
	r := canvas.Call("getBoundingClientRect")
	b := fitScreen(l.Button, r.Get("left").Float(), r.Get("top").Float(), r.Get("width").Float(), r.Get("height").Float())
	a.Get("style").Set("cssText", fmt.Sprintf("position:fixed;left:%.1fpx;top:%.1fpx;width:%.1fpx;height:%.1fpx", b.X, b.Y, b.W, b.H))
}

// Hide removes the link; call it when the button leaves the screen.
func (l Link) Hide() {
	doc := js.Global().Get("document")
	if a := doc.Call("getElementById", linkID); a.Truthy() {
		a.Call("remove")
	}
	if canvas := doc.Call("querySelector", "canvas"); canvas.Truthy() {
		canvas.Call("focus") // the link may have taken the keyboard
	}
}

// Click does nothing on the web: the browser follows the real link.
func (l Link) Click() {}
