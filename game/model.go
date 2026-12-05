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

// UnitID is a teaching unit (Ενότητα). Every unit is playable in every world.
type UnitID int

const (
	UnitNumbers10    UnitID = iota // Ενότητα 1: Οι Αριθμοί ως το 10
	UnitOperations10               // Ενότητα 2: Πράξεις (+ και -) ως το 10
)

// GameMode is one level. Modes are numbered across units in teaching order,
// so the first level of a unit opens after the last level of the previous one.
type GameMode int

const (
	// Unit 1: Numbers up to 10
	ModeCount GameMode = iota
	ModeBondsSmall
	ModeBondsAll
	ModeFillTen
	ModeCompare

	// Unit 2: Operations up to 10 (+ and -)
	ModeAdd
	ModeSub
	ModeFamilies
	ModeStory
	ModeMixed

	NumModes // number of levels; keep last
)

type GameState int

const (
	StateThemeSelect GameState = iota
	StateLevelSelect
	StatePlaying
	StateRoundSuccess
	StateHelp
	StateParent // parent/teacher progress view, behind a press-and-hold gate
)

type CountItem struct {
	X        float64
	Y        float64
	Radius   float64
	Tapped   bool
	TapOrder int
	Scale    float64
	Removed  bool // crossed out in subtraction
}

type Question struct {
	Prompt          string
	SubPrompt       string
	PromptVoice     []string // voice clips for Prompt (see game/voice)
	SubVoice        []string // voice clips for SubPrompt; replaced by hints
	CorrectAnswer   int
	TargetTotal     int
	PartA           int
	PartB           int
	CompareA        int
	CompareB        int
	CompareIsMore   bool
	OpSymbol        string      // "+" or "-" (unit 2)
	ItemsA          []CountItem // left group for addition
	ItemsB          []CountItem // right group for addition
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
