package game

import "school_games/engine"

// The math game uses the shared engine under its old names, so this file
// is the only place that knows they moved.
type (
	Renderer     = engine.Renderer
	AudioManager = engine.AudioManager
	Theme        = engine.Theme
	ThemeID      = engine.ThemeID
	Button       = engine.Button
)

const (
	sampleRate   = engine.SampleRate
	ScreenWidth  = engine.ScreenWidth
	ScreenHeight = engine.ScreenHeight

	ThemeForest  = engine.ThemeForest
	ThemeSpace   = engine.ThemeSpace
	ThemeBakery  = engine.ThemeBakery
	ThemeDino    = engine.ThemeDino
	ThemePirate  = engine.ThemePirate
	ThemeUnicorn = engine.ThemeUnicorn
)

var (
	Themes          = engine.Themes
	ThemeOrder      = engine.ThemeOrder
	NewRenderer     = engine.NewRenderer
	NewAudioManager = engine.NewAudioManager
)
