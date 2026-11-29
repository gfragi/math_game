package game

import "image/color"

type ThemeID int

const (
	ThemeForest ThemeID = iota
	ThemeSpace
	ThemeBakery
	ThemeDino
	ThemePirate
	ThemeUnicorn
)

type GameMode int

const (
	ModeCount GameMode = iota
	ModeBondsSmall
	ModeBondsAll
	ModeFillTen
	ModeCompare
	NumModes // number of levels; keep last
)

type GameState int

const (
	StateThemeSelect GameState = iota
	StateLevelSelect
	StatePlaying
	StateRoundSuccess
	StateHelp
)

type CountItem struct {
	X        float64
	Y        float64
	Radius   float64
	Tapped   bool
	TapOrder int
	Scale    float64
}

type Question struct {
	Prompt          string
	SubPrompt       string
	CorrectAnswer   int
	TargetTotal     int
	PartA           int
	PartB           int
	CompareA        int
	CompareB        int
	CompareIsMore   bool
	Mode            GameMode
	Items           []CountItem
	Attempts        int
	DisabledNumbers map[int]bool
}

type Particle struct {
	X, Y   float64
	VX, VY float64
	Life   float64
	Color  color.RGBA
	Size   float64
}
