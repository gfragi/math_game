package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"school_games/game/voice"
	"school_games/xmas"
	"school_games/xmasart"
)

const (
	RoundsPerGame = 5

	// LevelPassStars is how many stars (gold + silver) out of 5 a level needs
	// before the next level opens.
	LevelPassStars = 4
)

// Level describes one math level on the level-select screen.
type Level struct {
	Mode  GameMode
	Title string
	Desc  string
}

// Unit is what one world teaches: a lesson unit (Ενότητα) or a review.
type Unit struct {
	ID     UnitID
	World  ThemeID
	Title  string
	Review bool
	Focus  UnitID // review: the lesson unit most questions come from
	Levels []Level
}

var Units = []Unit{
	{ID: UnitNumbers10, World: ThemeForest, Title: "Αριθμοί ως το 10", Levels: []Level{
		{ModeCount, "1. Μέτρησε ως το 10!", "Μαθαίνουμε να μετράμε αντικείμενα (1 ως 10)"},
		{ModeBondsSmall, "2. Ζευγαράκια ως το 5", "Ανάλυση των μικρών αριθμών (2, 3, 4, 5 & το 0)"},
		{ModeBondsAll, "3. Ζευγαράκια 6 ως 10", "Ανάλυση όλων των αριθμών (6, 7, 8, 9, 10 & το 0)"},
		{ModeFillTen, "4. Συμπλήρωσε το 10", "Πόσα λείπουν για να γεμίσει το κουτί των 10;"},
		{ModeCompare, "5. Περισσότερα ή Λιγότερα;", "Συγκρίνουμε ποσότητες & αριθμούς (0 ως 10)"},
	}},
	{ID: UnitOperations10, World: ThemeSpace, Title: "Πράξεις (+ και -)", Levels: []Level{
		{ModeAdd, "1. Πρόσθεση: Ενώνουμε ομάδες", "Ενώνουμε δύο ποσότητες και βρίσκουμε πόσα είναι όλα"},
		{ModeSub, "2. Αφαίρεση: Πόσα έμειναν;", "Βγάζουμε αντικείμενα και βρίσκουμε πόσα έμειναν"},
		{ModeFamilies, "3. Οικογένειες πράξεων", "Η αφαίρεση είναι το αντίστροφο της πρόσθεσης"},
		{ModeStory, "4. Προβληματάκια", "Μικρές ιστορίες με τον ήρωα του κόσμου"},
		{ModeMixed, "5. Μικτές πράξεις (+ και -)", "Γρήγοροι υπολογισμοί πρόσθεσης & αφαίρεσης"},
	}},
	{ID: UnitPractice10, World: ThemeBakery, Title: "Εξάσκηση ως το 10", Levels: []Level{
		{ModeSymbols, "1. Βάλε το σύμβολο", "Μικρότερο <, ίσο = ή μεγαλύτερο >"},
		{ModeNeighbours, "2. Οι γείτονες των αριθμών", "Ποιος αριθμός είναι πριν και ποιος μετά;"},
		{ModeMushroom, "3. Το μανιτάρι των αριθμών", "Όλα τα ζευγαράκια του 6, 7, 8, 9 και 10"},
		{ModeColumn, "4. Κάθετη πρόσθεση", "Ο ένας αριθμός κάτω από τον άλλο"},
		{ModePictureStory, "5. Προβλήματα με εικόνες", "Διαβάζουμε, μετράμε και βρίσκουμε πόσα είναι όλα μαζί"},
	}},
	{ID: UnitReviewDino, World: ThemeDino, Title: "Επανάληψη: Αριθμοί", Review: true, Focus: UnitNumbers10, Levels: []Level{
		{ModeReviewDino, "1. Η μεγάλη επανάληψη", "10 ερωτήσεις απ' όλα όσα έμαθες, με ζευγαράκια"},
	}},
	{ID: UnitReviewPirate, World: ThemePirate, Title: "Επανάληψη: Πράξεις", Review: true, Focus: UnitOperations10, Levels: []Level{
		{ModeReviewPirate, "1. Η μεγάλη επανάληψη", "10 ερωτήσεις απ' όλα όσα έμαθες, με προσθέσεις"},
	}},
	{ID: UnitReviewUnicorn, World: ThemeUnicorn, Title: "Επανάληψη: Εξάσκηση", Review: true, Focus: UnitPractice10, Levels: []Level{
		{ModeReviewUnicorn, "1. Η μεγάλη επανάληψη", "10 ερωτήσεις απ' όλα όσα έμαθες, με σύμβολα"},
	}},
}

// unitOf returns the unit that contains the given level.
func unitOf(m GameMode) UnitID {
	for _, u := range Units {
		for _, lv := range u.Levels {
			if lv.Mode == m {
				return u.ID
			}
		}
	}
	return UnitNumbers10
}

// levelInfo returns the level entry for a mode.
func levelInfo(m GameMode) Level {
	for _, u := range Units {
		for _, lv := range u.Levels {
			if lv.Mode == m {
				return lv
			}
		}
	}
	return Level{}
}

// levelCardRect is the clickable card for level i (shared by update and draw).
func levelCardRect(i int) Button {
	cardW, cardH, gap := 620.0, 78.0, 14.0
	startX := (float64(ScreenWidth) - cardW) / 2.0
	return Button{X: startX, Y: 155.0 + float64(i)*(cardH+gap), W: cardW, H: cardH}
}

// themeCardRect is the clickable card for world i in a 3x2 grid.
func themeCardRect(i int) Button {
	cardW, cardH, gapX, gapY := 380.0, 215.0, 24.0, 20.0
	startX := (float64(ScreenWidth) - (3*cardW + 2*gapX)) / 2.0
	col, row := i%3, i/3
	return Button{X: startX + float64(col)*(cardW+gapX), Y: 196.0 + float64(row)*(cardH+gapY), W: cardW, H: cardH}
}

type Game struct {
	// OnExit, when set, adds an «Αρχή» button on the world screen that
	// returns to the app's subject picker.
	OnExit func()
	// OtherResets lists other subjects the parent view can reset, set by
	// the app so this package never touches another game's save.
	OtherResets []ProgressReset

	state            GameState
	theme            *Theme
	unit             UnitID
	mode             GameMode
	review           []Question // the questions of a review round, nil in a lesson
	currentRound     int
	starGrades       []int // one per question of the round
	totalGoldStars   int
	totalSilverStars int
	question         Question
	nextCountOrder   int

	renderer  *Renderer
	audio     *AudioManager
	voice     *Narrator
	lastState GameState // state seen last tick, to speak a line on entering a screen

	// Persistence / Save data
	saveData          SaveData
	justUnlocked      *Theme    // world unlocked by the round that just finished
	justUnlockedLevel bool      // next level unlocked by the round that just finished
	lastDiamonds      int       // diamonds earned in the round that just finished
	prevState         GameState // screen to return to when the help overlay closes
	lockHintTimer     int
	lockHintMsg       string
	parentHold        int    // frames the grown-ups button has been held
	parentUnit        UnitID // unit shown in the parent view
	resetStep         int    // reset dialog step in the parent view (reset.go)
	resetIdx          int    // subject picked in the reset dialog
	resetHold         int    // frames the reset confirm button has been held
	resetMsg          string // "reset done" note, shown for resetMsgTimer frames
	resetMsgTimer     int

	// Timers
	wobbleTimer  int
	wobbleBtnIdx int
	successTimer int

	// Particles
	particles []Particle

	// Navigation buttons
	btnHome    Button
	btnTheme   Button
	btnHelp    Button
	btnVoice   Button
	btnReplay  Button
	btnLevels  Button
	btnNextLvl Button

	// The 0-10 Number Bar buttons
	numberButtons []Button
}

func NewGame() (*Game, error) {
	rnd, err := NewRenderer()
	if err != nil {
		return nil, err
	}
	snd := NewAudioManager()
	save := LoadSave()
	nar := NewNarrator(snd.Context())
	nar.Enabled = !save.VoiceOff

	g := &Game{
		state:        StateThemeSelect,
		theme:        Themes[ThemeForest],
		mode:         ModeCount,
		renderer:     rnd,
		audio:        snd,
		voice:        nar,
		lastState:    -1,
		saveData:     save,
		wobbleBtnIdx: -1,
		btnHome:      Button{X: 25, Y: 18, W: 135, H: 48, Label: "Επίπεδα"},
		btnTheme:     Button{X: 175, Y: 18, W: 130, H: 48, Label: "Κόσμοι"},
		btnHelp:      Button{X: 320, Y: 18, W: 60, H: 48, Label: "?"},
		btnVoice:     Button{X: 395, Y: 18, W: 60, H: 48}, // GUESS: placement, check it doesn't crowd the world name
	}

	btnW := 88.0
	btnH := 86.0
	gap := 14.0
	totalW := 11*btnW + 10*gap
	startX := (float64(ScreenWidth) - totalW) / 2.0
	startY := 572.0

	for i := 0; i <= 10; i++ {
		bx := startX + float64(i)*(btnW+gap)
		g.numberButtons = append(g.numberButtons, Button{
			X:     bx,
			Y:     startY,
			W:     btnW,
			H:     btnH,
			Label: fmt.Sprintf("%d", i),
			Tag:   i,
		})
	}

	return g, nil
}

// exitButton is the «Αρχή» button, top-left on the world screen.
func exitButton() Button { return Button{X: 25, Y: 24, W: 135, H: 52, Label: "Αρχή"} }

// Show returns to the world screen; the app calls it when the child picks math.
func (g *Game) Show() { g.state = StateThemeSelect }

func (g *Game) StartRound(mode GameMode) {
	g.mode = mode
	g.unit = unitOf(mode)
	u := Units[g.unit]
	g.theme = Themes[u.World]
	g.review = nil
	if u.Review {
		g.review = reviewRound(u.Focus, g.saveData.learnedLevels(), g.theme)
	}
	g.beginRound()
}

// beginRound starts the round of g.mode from its first question.
func (g *Game) beginRound() {
	g.currentRound = 0
	g.starGrades = make([]int, roundLength(g.mode))
	g.totalGoldStars = 0
	g.totalSilverStars = 0
	g.justUnlocked = nil
	g.justUnlockedLevel = false
	g.loadQuestion()
	g.state = StatePlaying
}

func (g *Game) loadQuestion() {
	if g.review != nil {
		g.question = g.review[g.currentRound]
	} else {
		g.question = GenerateQuestion(g.mode, g.currentRound, g.theme)
	}
	g.nextCountOrder = 1
	g.wobbleTimer = 0
	g.wobbleBtnIdx = -1
	g.sayQuestion()
}

// sayQuestion speaks the current prompt and its sub-prompt (or latest hint).
func (g *Game) sayQuestion() {
	keys := append([]string{}, g.question.PromptVoice...)
	g.voice.Say(append(keys, g.question.SubVoice...)...)
}

func (g *Game) onRoundComplete() {
	nextMode, hasNext := nextLevel(g.mode)
	nextWasLocked := hasNext && !g.isLevelUnlocked(nextMode)

	lockedBefore := map[ThemeID]bool{}
	for _, id := range ThemeOrder {
		lockedBefore[id] = !g.isThemeUnlocked(Themes[id])
	}

	roundStars := savedStars(g.totalGoldStars+g.totalSilverStars, roundLength(g.mode))
	if g.isXmas() {
		g.saveData.XmasBest = max(g.saveData.XmasBest, roundStars)
	} else if roundStars > g.saveData.LevelHighScores[int(g.mode)] {
		g.saveData.LevelHighScores[int(g.mode)] = roundStars
	}

	total := 0
	for _, s := range g.saveData.LevelHighScores {
		total += s
	}
	g.saveData.TotalStars = total

	// Every gold star is a diamond, and diamonds always add up (replays too)
	g.lastDiamonds = g.totalGoldStars
	g.saveData.Diamonds += g.totalGoldStars

	for _, id := range ThemeOrder {
		if lockedBefore[id] && g.isThemeUnlocked(Themes[id]) {
			g.justUnlocked = Themes[id]
			break
		}
	}
	g.justUnlockedLevel = nextWasLocked && g.isLevelUnlocked(nextMode)

	if g.justUnlocked != nil || g.justUnlockedLevel {
		g.spawnCelebrationConfetti()
	}
	SaveGame(g.saveData)
}

func (g *Game) Update() error {
	mx, my := ebiten.CursorPosition()
	fmx, fmy := float64(mx), float64(my)
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	touchIDs := inpututil.AppendJustPressedTouchIDs(nil)
	if len(touchIDs) > 0 {
		tx, ty := ebiten.TouchPosition(touchIDs[0])
		fmx, fmy = float64(tx), float64(ty)
		clicked = true
	}

	g.voice.Update()
	defer g.speakOnEnter()

	if g.wobbleTimer > 0 {
		g.wobbleTimer--
	}
	if g.lockHintTimer > 0 {
		g.lockHintTimer--
	}
	if g.successTimer > 0 {
		g.successTimer--
		if g.successTimer == 0 {
			g.currentRound++
			if g.currentRound >= len(g.starGrades) {
				g.state = StateRoundSuccess
				g.onRoundComplete()
				g.audio.PlayFanfare()
				g.spawnCelebrationConfetti()
			} else {
				g.loadQuestion()
			}
		}
	}

	for i := len(g.particles) - 1; i >= 0; i-- {
		p := &g.particles[i]
		p.X += p.VX
		p.Y += p.VY
		p.VY += 0.2
		p.Life -= 0.02
		if p.Life <= 0 {
			g.particles = append(g.particles[:i], g.particles[i+1:]...)
		}
	}

	if g.state == StateParent {
		g.updateParent(fmx, fmy, clicked)
		return nil
	}
	if g.state == StateThemeSelect && clicked && g.OnExit != nil && exitButton().Contains(fmx, fmy) {
		g.voice.Stop()
		g.audio.PlayClick()
		g.OnExit()
		return nil
	}
	if g.state == StateThemeSelect && g.updateParentGate(fmx, fmy, clicked) {
		return nil
	}

	if g.state == StateHelp {
		if clicked {
			g.audio.PlayClick()
			g.state = g.prevState
		}
		return nil
	}
	if clicked && g.voiceButtonVisible() && g.voiceButton().Contains(fmx, fmy) {
		g.toggleVoice()
		return nil
	}
	if clicked && g.helpButtonVisible() && g.helpButton().Contains(fmx, fmy) {
		g.audio.PlayClick()
		g.prevState = g.state
		g.state = StateHelp
		return nil
	}

	if clicked && g.state != StateThemeSelect {
		if !g.isXmas() && g.btnHome.Contains(fmx, fmy) {
			g.audio.PlayClick()
			g.state = StateLevelSelect
			return nil
		}
		if g.btnTheme.Contains(fmx, fmy) && !(g.isXmas() && g.state == StateRoundSuccess) {
			g.audio.PlayClick()
			if g.isXmas() {
				g.leaveXmas()
				return nil
			}
			g.state = StateThemeSelect
			return nil
		}
	}

	switch g.state {
	case StateThemeSelect:
		g.updateThemeSelect(fmx, fmy, clicked)
	case StateLevelSelect:
		g.updateLevelSelect(fmx, fmy, clicked)
	case StatePlaying:
		g.updatePlaying(fmx, fmy, clicked)
	case StateXmasStory:
		if clicked && xmasStartButton.Contains(fmx, fmy) {
			g.audio.PlayClick()
			g.startXmasRound()
		}
	case StateRoundSuccess:
		if g.isXmas() {
			g.updateXmasDone(fmx, fmy, clicked)
			return nil
		}
		g.updateRoundSuccess(fmx, fmy, clicked)
	}

	return nil
}

func (g *Game) updateThemeSelect(mx, my float64, clicked bool) {
	if !clicked {
		return
	}
	if xmasart.Open() && xmasButton.Contains(mx, my) {
		g.audio.PlayClick()
		g.openXmas()
		return
	}
	for i, id := range ThemeOrder {
		th := Themes[id]
		if card := themeCardRect(i); !card.Contains(mx, my) {
			continue
		}
		if !g.isThemeUnlocked(th) {
			g.audio.PlayWrong()
			g.lockHintTimer = 180
			if prev, ok := previousUnit(id); ok {
				g.lockHintMsg = fmt.Sprintf("Μάζεψε %d αστέρια σε κάθε επίπεδο στον κόσμο «%s»!", LevelPassStars, Themes[prev.World].Name)
				g.voice.Say(voice.LockWorldStars)
				return
			}
			needed := th.RequiredDiamonds - g.saveData.Diamonds
			g.lockHintMsg = fmt.Sprintf("Χρειάζεσαι ακόμα %d διαμάντια για «%s»!", needed, th.Name)
			g.voice.Say(voice.LockWorld)
			return
		}
		g.audio.PlayClick()
		g.theme = th
		g.unit = unitOfWorld(id).ID
		g.lockHintTimer = 0
		g.state = StateLevelSelect
		return
	}
}

func (g *Game) updateLevelSelect(mx, my float64, clicked bool) {
	if !clicked {
		return
	}
	for i, lv := range Units[g.unit].Levels {
		if !levelCardRect(i).Contains(mx, my) {
			continue
		}
		if !g.isLevelUnlocked(lv.Mode) {
			g.audio.PlayWrong()
			g.lockHintTimer = 180
			g.lockHintMsg = fmt.Sprintf("Μάζεψε %d αστέρια στο Επίπεδο %d για να ανοίξει!", LevelPassStars, i)
			g.voice.Say(voice.LockLevelA, voice.N(LevelPassStars), voice.LockLevelB)
			return
		}
		g.audio.PlayClick()
		g.lockHintTimer = 0
		g.StartRound(lv.Mode)
		return
	}
}

func (g *Game) updatePlaying(mx, my float64, clicked bool) {
	if g.successTimer > 0 {
		return
	}

	if clicked && (promptBubble.Contains(mx, my) || replayButton.Contains(mx, my) || mascotArea.Contains(mx, my)) {
		g.sayQuestion()
		return
	}

	if g.question.Mode == ModeCount && clicked {
		for i := range g.question.Items {
			it := &g.question.Items[i]
			dist := math.Hypot(mx-it.X, my-it.Y)
			if dist <= it.Radius*1.2 && !it.Tapped {
				it.Tapped = true
				it.TapOrder = g.nextCountOrder
				g.audio.PlayCount(g.nextCountOrder)
				if g.nextCountOrder <= voice.MaxNumber {
					g.voice.Say(voice.N(g.nextCountOrder)) // the child hears the count
				}
				g.nextCountOrder++
				g.spawnItemSparkles(it.X, it.Y, g.theme.ItemColor)
				return
			}
		}
	}

	for k := 0; k <= 9 && g.question.Mode != ModeSymbols; k++ {
		key := ebiten.Key(int(ebiten.Key0) + k)
		if inpututil.IsKeyJustPressed(key) {
			g.handleNumberInput(k, k)
			return
		}
	}

	for i, btn := range answerButtons(g.question.Mode, g.numberButtons) {
		if btn.Contains(mx, my) && clicked {
			g.handleNumberInput(btn.Tag, i)
			return
		}
	}
}

func (g *Game) handleNumberInput(val int, btnIdx int) {
	if g.question.DisabledNumbers[val] {
		return
	}

	if val == g.question.CorrectAnswer {
		g.saveData.RecordAnswered(g.question.stepFact())
		SaveGame(g.saveData) // keep the parent view's data even if the round is left unfinished
		if g.question.hasMoreSteps() {
			g.audio.PlayCount(g.question.Step + 1)
			g.question.setStep(g.question.Step + 1)
			g.wobbleTimer = 0
			g.voice.Say(g.question.PromptVoice...)
			return
		}
		g.audio.PlayCorrect()
		if g.question.Attempts == 0 {
			g.starGrades[g.currentRound] = 2
			g.totalGoldStars++
		} else if g.question.Attempts == 1 {
			g.starGrades[g.currentRound] = 1
			g.totalSilverStars++
		} else {
			g.starGrades[g.currentRound] = 0
		}

		g.successTimer = 50
		if g.isXmas() {
			g.voice.Say(voice.XmasLamp(rand.Intn(len(xmas.LampLines))))
		} else {
			g.voice.Say([]string{voice.Praise1, voice.Praise2, voice.Praise3}[rand.Intn(3)])
		}
		g.spawnCelebrationConfetti()
	} else {
		g.saveData.RecordWrong(g.question, val)
		g.audio.PlayWrong()
		g.question.Attempts++
		g.question.StepAttempts++
		g.question.DisabledNumbers[val] = true
		g.wobbleBtnIdx = btnIdx
		g.wobbleTimer = 25

		if g.question.Xmas != nil {
			g.question.setXmasHint(val)
			g.voice.Say(g.question.SubVoice...)
			return
		}
		switch g.question.Mode {
		case ModeBondsSmall, ModeBondsAll:
			if g.question.Attempts == 1 {
				g.question.SubPrompt = fmt.Sprintf("Όχι %d! Κοίταξε τις κενές θέσεις στον πίνακα!", val)
				g.question.SubVoice = []string{voice.No, voice.N(val), voice.HintBond1}
			} else {
				g.question.SubPrompt = fmt.Sprintf("Σκέψου: πόσα θέλει το %d για να φτάσει το %d;", g.question.PartA, g.question.TargetTotal)
				g.question.SubVoice = []string{voice.HintBond2A, voice.N(g.question.PartA), voice.HintBond2B, voice.N(g.question.TargetTotal)}
			}
		case ModeFillTen:
			g.question.SubPrompt = fmt.Sprintf("Όχι %d! Μέτρησε πόσες κενές θέσεις έχει το κουτί των 10!", val)
			g.question.SubVoice = []string{voice.No, voice.N(val), voice.HintFill}
		case ModeCount:
			g.question.SubPrompt = fmt.Sprintf("Όχι %d! Πάτησε πάνω σε κάθε αντικείμενο για να τα μετρήσεις ένα-ένα!", val)
			g.question.SubVoice = []string{voice.No, voice.N(val), voice.HintCount}
		case ModeCompare:
			g.question.SubPrompt = fmt.Sprintf("Όχι %d! Σύγκρινε προσεκτικά ποια ομάδα έχει τα περισσότερα!", val)
			g.question.SubVoice = []string{voice.No, voice.N(val), voice.HintCompare}
		case ModeFamilies:
			g.question.SubPrompt = fmt.Sprintf("Όχι %d! Κοίτα την πρόσθεση: ποιος αριθμός λείπει;", val)
			g.question.SubVoice = []string{voice.No, voice.N(val), voice.HintFam}
		case ModeAdd, ModeSub, ModeStory, ModeMixed:
			if g.question.OpSymbol == "+" {
				g.question.SubPrompt = fmt.Sprintf("Όχι %d! Μέτρησε όλα τα %s και από τις δύο ομάδες!", val, g.theme.ItemNamePlural)
				g.question.SubVoice = []string{voice.No, voice.N(val), voice.HintAddA, voice.Item(themeVoiceKey(g.theme), 2), voice.HintAddB}
			} else {
				g.question.SubPrompt = fmt.Sprintf("Όχι %d! Μέτρησε μόνο όσα δεν έχουν κόκκινο Χ!", val)
				g.question.SubVoice = []string{voice.No, voice.N(val), voice.HintSub}
			}
		default:
			g.question.setPracticeHint(val, g.theme)
		}
		g.voice.Say(g.question.SubVoice...) // only the new hint; the prompt is unchanged
	}
}

func (g *Game) updateRoundSuccess(mx, my float64, clicked bool) {
	popupW := 760.0
	px := (float64(ScreenWidth) - popupW) / 2
	py := (float64(ScreenHeight) - 500.0) / 2

	btnW := 215.0
	btnH := 56.0
	gap := 20.0
	totalBtnW := 3*btnW + 2*gap
	startX := px + (popupW-totalBtnW)/2
	by := py + 410.0

	g.btnReplay = Button{X: startX, Y: by, W: btnW, H: btnH, Label: "Ξανά"}
	g.btnLevels = Button{X: startX + btnW + gap, Y: by, W: btnW, H: btnH, Label: "Επίπεδα"}
	g.btnNextLvl = Button{X: startX + 2*(btnW+gap), Y: by, W: btnW, H: btnH, Label: "Επόμενο"}

	if clicked {
		if g.btnReplay.Contains(mx, my) {
			g.audio.PlayClick()
			g.StartRound(g.mode)
			return
		}
		if g.btnLevels.Contains(mx, my) {
			g.audio.PlayClick()
			g.state = StateLevelSelect
			return
		}
		if g.btnNextLvl.Contains(mx, my) {
			nextMode, action := g.afterRound()
			switch action {
			case nextLocked:
				g.audio.PlayWrong()
			case nextWorlds:
				g.audio.PlayClick()
				g.state = StateThemeSelect
			default:
				g.audio.PlayClick()
				g.StartRound(nextMode)
			}
			return
		}
	}
}

func (g *Game) spawnCelebrationConfetti() {
	colors := []color.RGBA{
		{255, 215, 0, 255},
		{255, 105, 180, 255},
		{50, 205, 50, 255},
		{30, 144, 255, 255},
		{255, 69, 0, 255},
	}
	for i := 0; i < 40; i++ {
		angle := rand.Float64() * 2 * math.Pi
		speed := rand.Float64()*7 + 3
		g.particles = append(g.particles, Particle{
			X:     float64(ScreenWidth) / 2,
			Y:     300,
			VX:    math.Cos(angle) * speed,
			VY:    math.Sin(angle)*speed - 4,
			Life:  1.0,
			Color: colors[rand.Intn(len(colors))],
			Size:  rand.Float64()*8 + 4,
		})
	}
}

func (g *Game) spawnItemSparkles(x, y float64, clr color.RGBA) {
	for i := 0; i < 12; i++ {
		angle := rand.Float64() * 2 * math.Pi
		speed := rand.Float64()*3 + 1
		g.particles = append(g.particles, Particle{
			X:     x,
			Y:     y,
			VX:    math.Cos(angle) * speed,
			VY:    math.Sin(angle) * speed,
			Life:  0.8,
			Color: clr,
			Size:  4,
		})
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(g.theme.BgColor)

	switch g.state {
	case StateThemeSelect:
		g.drawThemeSelect(screen)
	case StateLevelSelect:
		g.drawLevelSelect(screen)
	case StatePlaying:
		g.drawPlaying(screen)
	case StateXmasStory:
		g.drawXmasStory(screen)
	case StateRoundSuccess:
		if g.isXmas() {
			g.drawXmasDone(screen)
		} else {
			g.drawRoundSuccess(screen)
		}
	case StateParent:
		g.drawParent(screen)
	case StateHelp:
		switch g.prevState {
		case StateThemeSelect:
			g.drawThemeSelect(screen)
		case StateLevelSelect:
			g.drawLevelSelect(screen)
		case StatePlaying:
			g.drawPlaying(screen)
		}
		g.drawHelp(screen)
	}

	for _, p := range g.particles {
		alpha := float64(p.Color.A) * p.Life / 255.0
		clr := color.RGBA{
			R: uint8(float64(p.Color.R) * alpha),
			G: uint8(float64(p.Color.G) * alpha),
			B: uint8(float64(p.Color.B) * alpha),
			A: uint8(alpha * 255),
		}
		vector.DrawFilledCircle(screen, float32(p.X), float32(p.Y), float32(p.Size), clr, true)
	}
}

func (g *Game) drawTopBar(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, ScreenWidth, 84, g.theme.BannerColor, true)
	vector.StrokeLine(screen, 0, 84, ScreenWidth, 84, 3, g.theme.PrimaryColor, true)

	mx, my := ebiten.CursorPosition()
	hHome := g.btnHome.Contains(float64(mx), float64(my))
	hTheme := g.btnTheme.Contains(float64(mx), float64(my))

	if !g.isXmas() {
		g.drawNavButton(screen, g.btnHome, "list", g.theme.PrimaryColor, hHome)
	}
	g.drawNavButton(screen, g.btnTheme, "palette", g.theme.PrimaryColor, hTheme)
	g.drawHelpButton(screen, g.btnHelp, g.theme.PrimaryColor)
	g.drawVoiceButton(screen, g.btnVoice, g.theme.PrimaryColor)

	g.renderer.DrawText(screen, g.theme.Name, ScreenWidth/2, 25, "large", g.theme.PrimaryColor, text.AlignCenter)

}

func (g *Game) drawNavButton(screen *ebiten.Image, btn Button, iconType string, clr color.RGBA, hover bool) {
	bg := color.RGBA{255, 255, 255, 255}
	border := clr
	thick := float32(3)
	if hover {
		thick = 5
		border = g.theme.AccentColor
	}

	vector.DrawFilledRect(screen, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), bg, true)
	vector.StrokeRect(screen, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), thick, border, true)

	iconX := btn.X + 24
	iconY := btn.Y + btn.H/2
	if iconType == "home" {
		g.renderer.DrawHomeIcon(screen, iconX, iconY, 12, border)
	} else if iconType == "list" {
		g.renderer.DrawListIcon(screen, iconX, iconY, 10, border)
	} else if iconType == "palette" {
		g.renderer.DrawPaletteIcon(screen, iconX, iconY, 11, border)
	}

	g.renderer.DrawText(screen, btn.Label, btn.X+74, btn.Y+12, "medium", border, text.AlignCenter)
}

func (g *Game) drawThemeSelect(screen *ebiten.Image) {
	g.renderer.DrawText(screen, "Μαθηματικά", ScreenWidth/2, 45, "title", color.RGBA{30, 70, 150, 255}, text.AlignCenter)
	g.renderer.DrawText(screen, "Διάλεξε τον κόσμο που θέλεις να παίξεις:", ScreenWidth/2, 100, "large", color.RGBA{70, 70, 90, 255}, text.AlignCenter)

	// Diamond badge: the currency that opens worlds
	pillW, pillH := 260.0, 38.0
	pillX := (float64(ScreenWidth) - pillW) / 2.0
	pillY := 142.0
	vector.DrawFilledRect(screen, float32(pillX), float32(pillY), float32(pillW), float32(pillH), color.RGBA{232, 245, 255, 255}, true)
	vector.StrokeRect(screen, float32(pillX), float32(pillY), float32(pillW), float32(pillH), 2, color.RGBA{60, 140, 220, 255}, true)
	g.renderer.DrawGem(screen, pillX+28, pillY+19, 13)
	g.renderer.DrawText(screen, fmt.Sprintf("Διαμάντια: %d", g.saveData.Diamonds), pillX+pillW/2+12, pillY+8, "medium", color.RGBA{30, 80, 150, 255}, text.AlignCenter)

	g.drawHelpButton(screen, g.helpButton(), color.RGBA{30, 70, 150, 255})
	g.drawVoiceButton(screen, g.voiceButton(), color.RGBA{30, 70, 150, 255})

	mx, my := ebiten.CursorPosition()

	if g.OnExit != nil {
		b := exitButton()
		g.drawNavButton(screen, b, "home", color.RGBA{30, 70, 150, 255}, b.Contains(float64(mx), float64(my)))
	}

	for i, id := range ThemeOrder {
		th := Themes[id]
		card := themeCardRect(i)
		bx, by, cardW, cardH := card.X, card.Y, card.W, card.H
		hover := card.Contains(float64(mx), float64(my))
		unlocked := g.isThemeUnlocked(th)

		bgClr := th.CardBg
		borderClr := th.PrimaryColor
		if !unlocked {
			// Dimmed locked style
			bgClr = color.RGBA{248, 246, 248, 255}
			borderClr = color.RGBA{200, 185, 195, 255}
			if hover {
				borderClr = color.RGBA{170, 150, 165, 255}
			}
		} else if hover {
			borderClr = th.AccentColor
		}

		vector.DrawFilledRect(screen, float32(bx), float32(by), float32(cardW), float32(cardH), bgClr, true)
		vector.StrokeRect(screen, float32(bx), float32(by), float32(cardW), float32(cardH), 4, borderClr, true)

		// Mascot on the left
		g.renderer.DrawMascot(screen, th.ID, bx+88, by+cardH/2+8)

		// Text column on the right
		tx := bx + 258
		titleClr := th.PrimaryColor
		subClr := th.AccentColor
		if !unlocked {
			titleClr = color.RGBA{150, 130, 140, 255}
			subClr = color.RGBA{170, 150, 160, 255}
		}
		g.renderer.DrawText(screen, th.TitleLine1, tx, by+22, "large", titleClr, text.AlignCenter)
		g.renderer.DrawText(screen, th.TitleLine2, tx, by+54, "large", titleClr, text.AlignCenter)
		g.renderer.DrawText(screen, th.MascotName, tx, by+92, "small", subClr, text.AlignCenter)
		g.renderer.DrawText(screen, unitOfWorld(id).Title, tx, by+114, "small", titleClr, text.AlignCenter)

		// Start pill or lock pill
		pillW, pillH := 196.0, 46.0
		px := tx - pillW/2
		py := by + 140

		if unlocked {
			vector.DrawFilledRect(screen, float32(px), float32(py), float32(pillW), float32(pillH), th.PrimaryColor, true)
			g.renderer.DrawText(screen, "Έναρξη", px+pillW/2-14, py+10, "medium", color.RGBA{255, 255, 255, 255}, text.AlignCenter)
			g.renderer.DrawPlayTriangle(screen, px+pillW/2+44, py+pillH/2, 8, color.RGBA{255, 255, 255, 255})
		} else {
			vector.DrawFilledRect(screen, float32(px), float32(py), float32(pillW), float32(pillH), color.RGBA{235, 228, 232, 255}, true)
			vector.StrokeRect(screen, float32(px), float32(py), float32(pillW), float32(pillH), 3, color.RGBA{180, 150, 165, 255}, true)
			g.renderer.DrawLockIcon(screen, px+24, py+pillH/2, 10, color.RGBA{150, 110, 130, 255})
			lockText := fmt.Sprintf("%d/%d", g.saveData.Diamonds, th.RequiredDiamonds)
			prev, byStars := previousUnit(id)
			if byStars {
				lockText = fmt.Sprintf("%d/%d", g.saveData.passedLevels(prev), len(prev.Levels))
			}
			g.renderer.DrawText(screen, lockText, px+pillW/2+4, py+11, "medium", color.RGBA{130, 90, 110, 255}, text.AlignCenter)
			if byStars {
				g.renderer.DrawStar(screen, px+pillW-30, py+pillH/2, 11, color.RGBA{255, 205, 0, 255})
			} else {
				g.renderer.DrawGem(screen, px+pillW-30, py+pillH/2, 12)
			}
		}
	}

	g.drawParentGate(screen)
	if xmasart.Open() {
		g.drawXmasButton(screen)
	}

	// Lock hint banner if clicked
	if g.lockHintTimer > 0 {
		bannerW := 900.0
		bannerH := 48.0
		bannerX := (float64(ScreenWidth) - bannerW) / 2.0
		bannerY := 664.0
		vector.DrawFilledRect(screen, float32(bannerX), float32(bannerY), float32(bannerW), float32(bannerH), color.RGBA{255, 245, 225, 255}, true)
		vector.StrokeRect(screen, float32(bannerX), float32(bannerY), float32(bannerW), float32(bannerH), 3, color.RGBA{230, 130, 40, 255}, true)
		g.renderer.DrawText(screen, g.lockHintMsg, ScreenWidth/2, bannerY+11, "medium", color.RGBA{150, 70, 20, 255}, text.AlignCenter)
	}
}

func (g *Game) drawLevelSelect(screen *ebiten.Image) {
	g.drawTopBar(screen)

	g.renderer.DrawText(screen, unitHeading(Units[g.unit]), ScreenWidth/2, 104, "large", g.theme.TextColor, text.AlignCenter)

	mx, my := ebiten.CursorPosition()
	greyText := color.RGBA{150, 130, 140, 255}

	for i, lv := range Units[g.unit].Levels {
		card := levelCardRect(i)
		x, by, cardW, cardH := card.X, card.Y, card.W, card.H
		hover := card.Contains(float64(mx), float64(my))
		unlocked := g.isLevelUnlocked(lv.Mode)

		bgClr := g.theme.CardBg
		borderClr := g.theme.PrimaryColor
		titleClr := g.theme.PrimaryColor
		descClr := color.RGBA{110, 110, 130, 255}
		if !unlocked {
			bgClr = color.RGBA{248, 246, 248, 255}
			borderClr = color.RGBA{200, 185, 195, 255}
			titleClr = greyText
			descClr = color.RGBA{170, 160, 170, 255}
		} else if hover {
			borderClr = g.theme.AccentColor
		}

		vector.DrawFilledRect(screen, float32(x), float32(by), float32(cardW), float32(cardH), bgClr, true)
		vector.StrokeRect(screen, float32(x), float32(by), float32(cardW), float32(cardH), 3, borderClr, true)

		g.renderer.DrawText(screen, lv.Title, x+24, by+12, "large", titleClr, text.AlignStart)
		g.renderer.DrawText(screen, lv.Desc, x+26, by+44, "small", descClr, text.AlignStart)

		if !unlocked {
			g.renderer.DrawText(screen, fmt.Sprintf("Θέλει %d/5", LevelPassStars), x+cardW-60, by+28, "medium", greyText, text.AlignEnd)
			g.renderer.DrawLockIcon(screen, x+cardW-34, by+cardH/2, 11, color.RGBA{150, 110, 130, 255})
			continue
		}

		// Show best stars for this level if played
		best := g.saveData.LevelHighScores[int(lv.Mode)]
		if best > 0 {
			starX := x + cardW - 130
			for s := 0; s < best; s++ {
				g.renderer.DrawStar(screen, starX+float64(s)*18, by+cardH/2, 7, color.RGBA{255, 205, 0, 255})
			}
		}

		g.renderer.DrawPlayTriangle(screen, x+cardW-36, by+cardH/2, 10, g.theme.AccentColor)
	}

	if g.lockHintTimer > 0 {
		bannerW, bannerH := 760.0, 48.0
		bannerX := (float64(ScreenWidth) - bannerW) / 2.0
		bannerY := 640.0
		vector.DrawFilledRect(screen, float32(bannerX), float32(bannerY), float32(bannerW), float32(bannerH), color.RGBA{255, 245, 225, 255}, true)
		vector.StrokeRect(screen, float32(bannerX), float32(bannerY), float32(bannerW), float32(bannerH), 3, color.RGBA{230, 130, 40, 255}, true)
		g.renderer.DrawText(screen, g.lockHintMsg, ScreenWidth/2, bannerY+11, "medium", color.RGBA{150, 70, 20, 255}, text.AlignCenter)
	}
}

func (g *Game) drawPlaying(screen *ebiten.Image) {
	g.drawTopBar(screen)
	n := len(g.starGrades)
	g.renderer.DrawStarMeter(screen, ScreenWidth-285, 42, g.starGrades)
	g.renderer.DrawText(screen, fmt.Sprintf("%d/%d", min(g.currentRound+1, n), n), ScreenWidth-38, 31, "small", g.theme.TextColor, text.AlignCenter)

	if g.isXmas() {
		xmasart.DrawTree(screen, 125, 110, 330, g.xmasLit())
	} else {
		g.renderer.DrawMascot(screen, g.theme.ID, 120, 240)
	}

	bubbleX := 220.0
	bubbleY := 115.0
	bubbleW := 880.0
	bubbleH := 90.0
	vector.DrawFilledRect(screen, float32(bubbleX), float32(bubbleY), float32(bubbleW), float32(bubbleH), color.RGBA{255, 255, 255, 255}, true)
	vector.StrokeRect(screen, float32(bubbleX), float32(bubbleY), float32(bubbleW), float32(bubbleH), 3, g.theme.PrimaryColor, true)

	g.renderer.DrawText(screen, g.question.Prompt, bubbleX+bubbleW/2, bubbleY+14, "large", g.theme.PrimaryColor, text.AlignCenter)
	g.renderer.DrawText(screen, g.question.SubPrompt, bubbleX+bubbleW/2, bubbleY+52, "medium", color.RGBA{100, 110, 120, 255}, text.AlignCenter)
	if g.voice.Enabled {
		g.drawReplayButton(screen)
	}

	mode := g.question.Mode
	if t := g.question.Xmas; t != nil && t.Skill == voice.XmasPairs {
		g.drawXmasPairs(screen)
		mode = -1 // already drawn
	}
	switch mode {
	case ModeCount:
		if t := g.question.Xmas; t != nil {
			xmasart.Draw(screen, t.Holder, 1040, 380, 80)
		}
		for _, it := range g.question.Items {
			g.drawItem(screen, it.X, it.Y, it.Radius, it.TapOrder, it.Tapped)
		}

	case ModeNumberWord:
		g.drawNumberWord(screen)

	case ModeBondsSmall, ModeBondsAll:
		totalW := 5*86.0 + 4*12.0
		frameX := (float64(ScreenWidth) - totalW) / 2.0
		frameY := 235.0
		g.renderer.DrawTenFrame(screen, frameX, frameY, g.question.PartA, g.question.TargetTotal, g.theme)

		eqY := 475.0
		g.renderer.DrawText(screen, fmt.Sprintf("%d  +", g.question.PartA), ScreenWidth/2-80, eqY, "title", g.theme.PrimaryColor, text.AlignEnd)
		vector.DrawFilledRect(screen, float32(ScreenWidth/2-32), float32(eqY-8), 64, 52, g.theme.AccentColor, true)
		vector.StrokeRect(screen, float32(ScreenWidth/2-32), float32(eqY-8), 64, 52, 2, color.RGBA{255, 255, 255, 255}, true)
		g.renderer.DrawText(screen, "?", ScreenWidth/2, eqY-2, "title", color.RGBA{255, 255, 255, 255}, text.AlignCenter)
		g.renderer.DrawText(screen, fmt.Sprintf("=  %d", g.question.TargetTotal), ScreenWidth/2+56, eqY, "title", g.theme.PrimaryColor, text.AlignStart)

	case ModeFillTen:
		totalW := 5*86.0 + 4*12.0
		frameX := (float64(ScreenWidth) - totalW) / 2.0
		frameY := 235.0
		g.renderer.DrawTenFrame(screen, frameX, frameY, g.question.PartA, 10, g.theme)

		eqY := 475.0
		g.renderer.DrawText(screen, fmt.Sprintf("Έχουμε %d  +  πόσα λείπουν;  =  10", g.question.PartA), ScreenWidth/2, eqY, "large", g.theme.PrimaryColor, text.AlignCenter)

	case ModeCompare:
		leftX := 440.0
		rightX := 840.0
		stageY := 350.0

		vector.DrawFilledRect(screen, float32(leftX-140), float32(stageY-80), 220, 160, color.RGBA{255, 255, 255, 230}, true)
		vector.StrokeRect(screen, float32(leftX-140), float32(stageY-80), 220, 160, 3, g.theme.PrimaryColor, true)
		g.renderer.DrawText(screen, g.theme.ItemCount(g.question.CompareA), leftX-30, stageY-60, "medium", g.theme.PrimaryColor, text.AlignCenter)
		for k := 0; k < g.question.CompareA; k++ {
			ix := leftX - 110 + float64(k%5)*40
			iy := stageY - 15 + float64(k/5)*45
			g.drawItem(screen, ix, iy, 18, 0, false)
		}

		vector.DrawFilledRect(screen, float32(rightX-80), float32(stageY-80), 220, 160, color.RGBA{255, 255, 255, 230}, true)
		vector.StrokeRect(screen, float32(rightX-80), float32(stageY-80), 220, 160, 3, g.theme.PrimaryColor, true)
		g.renderer.DrawText(screen, g.theme.ItemCount(g.question.CompareB), rightX+30, stageY-60, "medium", g.theme.PrimaryColor, text.AlignCenter)
		for k := 0; k < g.question.CompareB; k++ {
			ix := rightX - 50 + float64(k%5)*40
			iy := stageY - 15 + float64(k/5)*45
			g.drawItem(screen, ix, iy, 18, 0, false)
		}

	case ModeFamilies:
		boxX := (ScreenWidth - 560.0) / 2
		vector.DrawFilledRect(screen, float32(boxX), 245, 560, 190, color.RGBA{255, 255, 255, 240}, true)
		vector.StrokeRect(screen, float32(boxX), 245, 560, 190, 3, g.theme.PrimaryColor, true)
		g.renderer.DrawText(screen, "Οικογένεια πράξεων:", ScreenWidth/2, 262, "large", g.theme.PrimaryColor, text.AlignCenter)
		addEq := fmt.Sprintf("%d  +  %d  =  %d", g.question.PartA, g.question.PartB, g.question.TargetTotal)
		g.renderer.DrawText(screen, addEq, ScreenWidth/2, 310, "title", g.theme.AccentColor, text.AlignCenter)
		subEq := fmt.Sprintf("%d  -  %d  =  %s", g.question.TargetTotal, g.question.PartB, g.resultLabel())
		g.renderer.DrawText(screen, subEq, ScreenWidth/2, 368, "title", g.theme.PrimaryColor, text.AlignCenter)

	case ModeAdd, ModeSub, ModeStory, ModeMixed:
		if g.question.OpSymbol == "+" {
			g.drawItemGroup(screen, g.question.ItemsA, 290, 240, 300, 170, g.question.PartA)
			g.renderer.DrawText(screen, "+", ScreenWidth/2, 300, "title", g.theme.AccentColor, text.AlignCenter)
			g.drawItemGroup(screen, g.question.ItemsB, 690, 240, 300, 170, g.question.PartB)
		} else {
			vector.DrawFilledRect(screen, 380, 240, 520, 180, color.RGBA{255, 255, 255, 230}, true)
			vector.StrokeRect(screen, 380, 240, 520, 180, 3, g.theme.PrimaryColor, true)
			for _, it := range g.question.Items {
				g.drawItem(screen, it.X, it.Y, it.Radius, 0, false)
				if it.Removed {
					g.renderer.DrawCrossOut(screen, it.X, it.Y, it.Radius)
				}
			}
		}
		eq := fmt.Sprintf("%d  %s  %d  =  %s", g.question.PartA, g.question.OpSymbol, g.question.PartB, g.resultLabel())
		g.renderer.DrawText(screen, eq, ScreenWidth/2, 455, "title", g.theme.PrimaryColor, text.AlignCenter)
	}

	if unitOf(g.question.Mode) == UnitPractice10 {
		g.drawPracticeQuestion(screen)
	}

	ask := "Διάλεξε τον σωστό αριθμό:"
	if g.question.Mode == ModeSymbols {
		ask = "Διάλεξε το σωστό σύμβολο:"
	}
	g.renderer.DrawText(screen, ask, ScreenWidth/2, 538, "medium", g.theme.TextColor, text.AlignCenter)

	mx, my := ebiten.CursorPosition()
	for i, btn := range answerButtons(g.question.Mode, g.numberButtons) {
		disabled := g.question.DisabledNumbers[btn.Tag]
		hover := btn.Contains(float64(mx), float64(my)) && !disabled

		bg := g.theme.CardBg
		border := g.theme.PrimaryColor
		textClr := g.theme.PrimaryColor

		if disabled {
			bg = color.RGBA{235, 235, 240, 200}
			border = color.RGBA{200, 200, 210, 255}
			textClr = color.RGBA{180, 180, 190, 255}
		} else if hover {
			border = g.theme.AccentColor
			textClr = g.theme.AccentColor
		}

		offsetX := 0.0
		if g.wobbleTimer > 0 && g.wobbleBtnIdx == i {
			offsetX = math.Sin(float64(g.wobbleTimer)*0.8) * 6.0
		}

		bCopy := btn
		bCopy.X += offsetX
		g.drawNumberPadButton(screen, bCopy, bg, border, textClr, hover, disabled)
	}
}

func (g *Game) drawNumberPadButton(screen *ebiten.Image, btn Button, bg, border, txtClr color.RGBA, hover, disabled bool) {
	vector.DrawFilledRect(screen, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), bg, true)
	thick := float32(3)
	if hover {
		thick = 5
	}
	vector.StrokeRect(screen, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), thick, border, true)

	cx := btn.X + btn.W/2
	cy := btn.Y + (btn.H-34)/2
	g.renderer.DrawText(screen, btn.Label, cx, cy, "title", txtClr, text.AlignCenter)

	if disabled {
		vector.StrokeLine(screen, float32(btn.X+14), float32(btn.Y+btn.H-14), float32(btn.X+btn.W-14), float32(btn.Y+14), 2, color.RGBA{220, 80, 80, 160}, true)
	}
}

func (g *Game) drawRoundSuccess(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, ScreenWidth, ScreenHeight, color.RGBA{0, 0, 0, 130}, true)

	popupW := 760.0
	popupH := 500.0
	px := (float64(ScreenWidth) - popupW) / 2
	py := (float64(ScreenHeight) - popupH) / 2

	vector.DrawFilledRect(screen, float32(px), float32(py), float32(popupW), float32(popupH), color.RGBA{255, 255, 255, 255}, true)
	vector.StrokeRect(screen, float32(px), float32(py), float32(popupW), float32(popupH), 6, g.theme.PrimaryColor, true)

	mascotID := g.theme.ID
	if g.justUnlocked != nil {
		mascotID = g.justUnlocked.ID
	}
	g.renderer.DrawMascot(screen, mascotID, px+popupW/2, py+70)

	nextMode, action := g.afterRound()

	// Clean celebration title without overlapping stars
	if g.justUnlocked != nil {
		th := g.justUnlocked
		g.renderer.DrawText(screen, "ΞΕΚΛΕΙΔΩΣΕΣ ΝΕΟ ΚΟΣΜΟ!", px+popupW/2, py+138, "title", th.AccentColor, text.AlignCenter)
		msg := fmt.Sprintf("«%s»: ο/η %s σε περιμένει!", th.Name, th.MascotName)
		g.renderer.DrawText(screen, msg, px+popupW/2, py+192, "large", th.PrimaryColor, text.AlignCenter)
	} else if g.justUnlockedLevel {
		g.renderer.DrawText(screen, "ΝΕΟ ΕΠΙΠΕΔΟ ΞΕΚΛΕΙΔΩΘΗΚΕ!", px+popupW/2, py+138, "title", g.theme.AccentColor, text.AlignCenter)
		g.renderer.DrawText(screen, "Σειρά έχει: "+levelInfo(nextMode).Title, px+popupW/2, py+192, "large", g.theme.PrimaryColor, text.AlignCenter)
	} else if n := len(g.starGrades); g.totalGoldStars == n {
		g.renderer.DrawText(screen, fmt.Sprintf("ΑΡΙΣΤΑ! %d/%d ΧΡΥΣΑ ΑΣΤΕΡΙΑ!", n, n), px+popupW/2, py+138, "title", g.theme.PrimaryColor, text.AlignCenter)
		g.renderer.DrawText(screen, "Σκέφτηκες εξαιρετικά με την 1η προσπάθεια σε όλα!", px+popupW/2, py+192, "large", g.theme.AccentColor, text.AlignCenter)
	} else if savedStars(g.totalGoldStars, n) >= 3 {
		g.renderer.DrawText(screen, "ΜΠΡΑΒΟ! ΠΟΛΥ ΚΑΛΗ ΣΚΕΨΗ!", px+popupW/2, py+138, "title", g.theme.PrimaryColor, text.AlignCenter)
		msg := fmt.Sprintf("Κέρδισες %d Χρυσά και %d Ασημένια Αστέρια!", g.totalGoldStars, g.totalSilverStars)
		g.renderer.DrawText(screen, msg, px+popupW/2, py+192, "large", g.theme.AccentColor, text.AlignCenter)
	} else {
		g.renderer.DrawText(screen, "ΚΑΛΗ ΠΡΟΣΠΑΘΕΙΑ!", px+popupW/2, py+138, "title", g.theme.PrimaryColor, text.AlignCenter)
		msg := fmt.Sprintf("Κέρδισες %d Χρυσά και %d Ασημένια Αστέρια!", g.totalGoldStars, g.totalSilverStars)
		g.renderer.DrawText(screen, msg, px+popupW/2, py+192, "large", g.theme.AccentColor, text.AlignCenter)
	}

	starStartX := px + (popupW-float64(len(g.starGrades))*56)/2 + 28
	for s := range g.starGrades {
		sx := starStartX + float64(s)*56.0
		sy := py + 255
		switch g.starGrades[s] {
		case 2:
			g.renderer.DrawStar(screen, sx, sy, 22, color.RGBA{255, 215, 0, 255})
		case 1:
			g.renderer.DrawStar(screen, sx, sy, 20, color.RGBA{195, 215, 230, 255})
		default:
			g.renderer.DrawStar(screen, sx, sy, 18, color.RGBA{190, 200, 210, 160})
		}
	}

	g.renderer.DrawText(screen, "Χρυσό = Σωστό με την 1η  |  Ασημένιο = Σωστό με τη 2η", px+popupW/2, py+308, "small", color.RGBA{120, 130, 140, 255}, text.AlignCenter)
	diamondMsg := fmt.Sprintf("+%d διαμάντια!   Σύνολο: %d", g.lastDiamonds, g.saveData.Diamonds)
	if g.lastDiamonds == 1 {
		diamondMsg = fmt.Sprintf("+1 διαμάντι!   Σύνολο: %d", g.saveData.Diamonds)
	}
	g.renderer.DrawGem(screen, px+popupW/2-170, py+354, 13)
	g.renderer.DrawText(screen, diamondMsg, px+popupW/2+10, py+342, "medium", color.RGBA{30, 80, 150, 255}, text.AlignCenter)

	mx, my := ebiten.CursorPosition()
	hReplay := g.btnReplay.Contains(float64(mx), float64(my))
	hLevels := g.btnLevels.Contains(float64(mx), float64(my))
	hNext := g.btnNextLvl.Contains(float64(mx), float64(my))

	if action == nextLocked {
		need := fmt.Sprintf("Χρειάζεσαι %d αστέρια για το επόμενο επίπεδο, δοκίμασε ξανά!", LevelPassStars)
		if _, ok := nextLevel(g.mode); !ok {
			need = fmt.Sprintf("Ο επόμενος κόσμος ανοίγει με %d αστέρια σε κάθε επίπεδο!", LevelPassStars)
		}
		g.renderer.DrawText(screen, need, px+popupW/2, py+376, "small", g.theme.AccentColor, text.AlignCenter)
		// "Again" becomes the main button; "Next" is greyed out with a lock
		g.drawActionButton(screen, g.btnReplay, "retry", g.theme.PrimaryColor, g.theme.PrimaryColor, color.RGBA{255, 255, 255, 255}, hReplay)
		g.drawActionButton(screen, g.btnLevels, "list", color.RGBA{242, 246, 255, 255}, g.theme.PrimaryColor, g.theme.PrimaryColor, hLevels)
		b := g.btnNextLvl
		grey := color.RGBA{170, 160, 170, 255}
		vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), color.RGBA{238, 234, 238, 255}, true)
		vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), 3, color.RGBA{200, 190, 200, 255}, true)
		g.renderer.DrawText(screen, b.Label, b.X+b.W/2-14, b.Y+(b.H-24)/2, "medium", grey, text.AlignCenter)
		g.renderer.DrawLockIcon(screen, b.X+b.W-30, b.Y+b.H/2, 9, grey)
		return
	}

	g.drawActionButton(screen, g.btnReplay, "retry", color.RGBA{242, 246, 255, 255}, g.theme.PrimaryColor, g.theme.PrimaryColor, hReplay)
	g.drawActionButton(screen, g.btnLevels, "list", color.RGBA{242, 246, 255, 255}, g.theme.PrimaryColor, g.theme.PrimaryColor, hLevels)
	g.drawActionButton(screen, g.btnNextLvl, "next", g.theme.PrimaryColor, g.theme.PrimaryColor, color.RGBA{255, 255, 255, 255}, hNext)
}

func (g *Game) drawActionButton(screen *ebiten.Image, btn Button, icon string, bg, border, txtClr color.RGBA, hover bool) {
	thick := float32(3)
	if hover {
		thick = 5
		border = g.theme.AccentColor
	}
	vector.DrawFilledRect(screen, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), bg, true)
	vector.StrokeRect(screen, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), thick, border, true)

	cx := btn.X + btn.W/2
	cy := btn.Y + (btn.H-24)/2

	if icon == "retry" {
		g.renderer.DrawRetryIcon(screen, btn.X+30, btn.Y+btn.H/2, 9, txtClr)
		g.renderer.DrawText(screen, btn.Label, cx+12, cy, "medium", txtClr, text.AlignCenter)
	} else if icon == "list" {
		g.renderer.DrawListIcon(screen, btn.X+28, btn.Y+btn.H/2, 9, txtClr)
		g.renderer.DrawText(screen, btn.Label, cx+12, cy, "medium", txtClr, text.AlignCenter)
	} else if icon == "next" {
		g.renderer.DrawText(screen, btn.Label, cx-14, cy, "medium", txtClr, text.AlignCenter)
		g.renderer.DrawNextIcon(screen, btn.X+btn.W-30, btn.Y+btn.H/2, 8, txtClr)
	} else {
		g.renderer.DrawText(screen, btn.Label, cx, cy, "medium", txtClr, text.AlignCenter)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

// helpButton is the "?" button: top-right on the world screen, in the top bar elsewhere.
func (g *Game) helpButton() Button {
	screenState := g.state
	if screenState == StateHelp {
		screenState = g.prevState // drawn behind the help card
	}
	if screenState == StateThemeSelect {
		return Button{X: ScreenWidth - 96, Y: 24, W: 64, H: 52, Label: "?"}
	}
	return g.btnHelp
}

func (g *Game) helpButtonVisible() bool {
	return g.state == StateThemeSelect || g.state == StateLevelSelect || g.state == StatePlaying
}

func (g *Game) drawHelpButton(screen *ebiten.Image, btn Button, clr color.RGBA) {
	mx, my := ebiten.CursorPosition()
	border := clr
	thick := float32(3)
	if btn.Contains(float64(mx), float64(my)) {
		thick = 5
		border = g.theme.AccentColor
	}
	vector.DrawFilledRect(screen, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), color.RGBA{255, 255, 255, 255}, true)
	vector.StrokeRect(screen, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), thick, border, true)
	g.renderer.DrawText(screen, "?", btn.X+btn.W/2, btn.Y+btn.H/2-21, "title", border, text.AlignCenter)
}

// drawHelp shows the short "how it works" card for children and parents.
func (g *Game) drawHelp(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, ScreenWidth, ScreenHeight, color.RGBA{0, 0, 0, 140}, true)

	w, h := 940.0, 520.0
	x := (float64(ScreenWidth) - w) / 2
	y := (float64(ScreenHeight) - h) / 2
	ink := color.RGBA{40, 45, 70, 255}
	blue := color.RGBA{30, 70, 150, 255}
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), color.RGBA{255, 255, 255, 255}, true)
	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 6, blue, true)

	g.renderer.DrawText(screen, "Πώς παίζουμε;", x+w/2, y+24, "title", blue, text.AlignCenter)

	iconX := x + 70
	textX := x + 110
	rowY := y + 110
	row := func(i int) float64 { return rowY + float64(i)*66 }

	g.renderer.DrawStar(screen, iconX, row(0)+13, 15, color.RGBA{255, 205, 0, 255})
	g.renderer.DrawText(screen, "Χρυσό αστέρι: σωστή απάντηση με την 1η προσπάθεια.", textX, row(0), "medium", ink, text.AlignStart)

	g.renderer.DrawStar(screen, iconX, row(1)+13, 15, color.RGBA{185, 205, 225, 255})
	g.renderer.DrawText(screen, "Ασημένιο αστέρι: σωστή απάντηση με τη 2η προσπάθεια.", textX, row(1), "medium", ink, text.AlignStart)

	g.renderer.DrawLockIcon(screen, iconX, row(2)+15, 13, color.RGBA{150, 110, 130, 255})
	g.renderer.DrawText(screen, fmt.Sprintf("Με %d από τα 5 αστέρια ανοίγει το επόμενο επίπεδο.", LevelPassStars), textX, row(2)-10, "medium", ink, text.AlignStart)
	g.renderer.DrawText(screen, fmt.Sprintf("Με %d αστέρια σε κάθε επίπεδο ανοίγει ο επόμενος κόσμος.", LevelPassStars), textX, row(2)+18, "medium", ink, text.AlignStart)

	g.renderer.DrawGem(screen, iconX, row(3)+13, 17)
	g.renderer.DrawText(screen, "Κάθε χρυσό αστέρι σου δίνει 1 διαμάντι. Τα διαμάντια", textX, row(3)-10, "medium", ink, text.AlignStart)
	g.renderer.DrawText(screen, "μαζεύονται πάντα, ακόμα κι όταν ξαναπαίζεις ένα επίπεδο!", textX, row(3)+18, "medium", ink, text.AlignStart)

	g.renderer.DrawPaletteIcon(screen, iconX, row(4)+20, 14, blue)
	worlds := ""
	for _, id := range ThemeOrder {
		if th := Themes[id]; th.RequiredDiamonds > 0 {
			if worlds != "" {
				worlds += " · "
			}
			worlds += fmt.Sprintf("%s %d", th.TitleLine2, th.RequiredDiamonds)
		}
	}
	g.renderer.DrawText(screen, "Με τα διαμάντια ανοίγουν οι κόσμοι της επανάληψης:", textX, row(4)+4, "medium", ink, text.AlignStart)
	g.renderer.DrawText(screen, worlds, textX, row(4)+34, "small", blue, text.AlignStart)

	g.renderer.DrawText(screen, "Πάτησε οπουδήποτε για να συνεχίσεις", x+w/2, y+h-40, "small", color.RGBA{120, 125, 140, 255}, text.AlignCenter)
}

// drawItemGroup draws one addition group in a white box with its count above.
func (g *Game) drawItemGroup(screen *ebiten.Image, items []CountItem, x, y, w, h float64, count int) {
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), color.RGBA{255, 255, 255, 230}, true)
	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 3, g.theme.PrimaryColor, true)
	g.renderer.DrawText(screen, fmt.Sprintf("%d", count), x+w/2, y-32, "large", g.theme.PrimaryColor, text.AlignCenter)
	for _, it := range items {
		g.drawItem(screen, it.X, it.Y, it.Radius, 0, false)
	}
}

// unitHeading names what a world teaches, above its levels.
func unitHeading(u Unit) string {
	if u.Review {
		return u.Title
	}
	return fmt.Sprintf("Ενότητα %d: %s", int(u.ID)+1, u.Title)
}
