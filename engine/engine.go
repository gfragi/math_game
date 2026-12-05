// Package engine holds what every subject game shares: screen size,
// drawing, worlds (themes) and mascots, sounds, buttons and on-device
// saves. Subject packages (game for math, glossagame for Γλώσσα) import
// engine and never each other, so a subject can later ship as its own app
// with just its own cmd/ entry point.
package engine

const (
	ScreenWidth  = 1280
	ScreenHeight = 720
)

// Button is a rectangular tap target.
type Button struct {
	X, Y, W, H float64
	Label      string
	Tag        int
}

func (b Button) Contains(px, py float64) bool {
	return px >= b.X && px <= b.X+b.W && py >= b.Y && py <= b.Y+b.H
}
