package game

import (
	"image/color"

	"school_games/game/voice"
)

// UnitID is a teaching unit (Ενότητα) and its index in Units. Each world
// teaches one unit.
type UnitID int

const (
	UnitNumbers10     UnitID = iota // Ενότητα 1: Οι Αριθμοί ως το 10
	UnitOperations10                // Ενότητα 2: Πράξεις (+ και -) ως το 10
	UnitPractice10                  // Ενότητα 3: Εξάσκηση ως το 10
	UnitReviewDino                  // review, mostly unit 1
	UnitReviewPirate                // review, mostly unit 2
	UnitReviewUnicorn               // review, mostly unit 3
)

// GameMode is one level. Its number is a key in the save file: never change
// or reuse one.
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

	// Unit 3: Practice up to 10 (practice.go)
	ModeSymbols      // put <, = or > between two numbers
	ModeNeighbours   // the numbers just before and after
	ModeMushroom     // fill the missing number bonds of one number
	ModeColumn       // addition written in a column
	ModePictureStory // word problems with pictures

	NumModes // number of lesson levels; keep last
)

// Review levels. Each review world has a block of 100 numbers, so it can
// grow into a real unit without touching older saves.
const (
	ModeReviewDino    GameMode = 100
	ModeReviewPirate  GameMode = 200
	ModeReviewUnicorn GameMode = 300

	numReviews = 3

	// ModeNumberWord (read «εφτά», tap 7) is asked only in reviews, so it
	// has no level and no stars of its own.
	ModeNumberWord GameMode = 400

	// ModeXmas is the Christmas round (xmas.go). Its best score is
	// SaveData.XmasBest, so it does not count in TotalStars.
	ModeXmas GameMode = 500
)

type GameState int

const (
	StateThemeSelect GameState = iota
	StateLevelSelect
	StatePlaying
	StateRoundSuccess
	StateHelp
	StateXmasStory // the Christmas story, before its round
	StateParent    // parent/teacher progress view, behind a press-and-hold gate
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

	Word string // number words: the word to read

	Xmas *voice.XmasText // the Christmas round: this job's text and pictures

	// Unit 3 (practice.go)
	ShowItems    bool   // symbols: show the objects under the numbers
	Object       string // stories: which picture to draw
	BlankRows    []int  // mushroom: first parts of the rows with a blank
	Answers      []int  // questions with several blanks: the answers in order
	Step         int    // the blank being asked
	StepAttempts int    // wrong taps on this blank (Attempts counts them all)
}

type Particle struct {
	X, Y   float64
	VX, VY float64
	Life   float64
	Color  color.RGBA
	Size   float64
}
