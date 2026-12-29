// Package glossagame is the Γλώσσα game: screens and input on top of the
// shared engine, with content from package glossa. It does not import the
// math game.
package glossagame

import (
	"bytes"
	"embed"
	"image"
	_ "image/png"
	"io/fs"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"school_games/engine"
	"school_games/glossa"
	"school_games/xmasart"
)

type state int

const (
	stateStations state = iota // the train: pick a station
	stateLevels                // a station's levels
	statePlaying
	stateDone
	stateSteps     // grown-ups: where the class has reached
	stateXmasStory // the Christmas story, before its round
	stateHelp      // «Πώς παίζουμε;» card over the screen in prevState
)

// HoldFrames is how long a grown-up holds the «Φτάσαμε στο» button (2 s).
const HoldFrames = 120

type particle struct {
	x, y, vx, vy, life float64
	clr                [4]uint8
}

// Voice clips (see glossa/voice.go), embedded so the game works offline.
//
//go:embed assets/voice
var voiceFS embed.FS

func voiceClips() fs.FS {
	sub, err := fs.Sub(voiceFS, "assets/voice")
	if err != nil {
		return nil
	}
	return sub
}

// Game is the Γλώσσα game. OnExit, when set, is called by the «Αρχή»
// button so the app can show the subject picker again.
type Game struct {
	OnExit func()

	r     *engine.Renderer
	audio *engine.AudioManager
	voice *engine.Narrator
	save  SaveData
	gen   glossa.Generator
	st    state
	prev  state // screen under the help card

	xmas     bool // the Christmas round (xmas.go) is on
	station  int
	level    glossa.Level
	qs       []glossa.Question
	qi       int
	q        glossa.Question
	blanks   []int    // letter positions still to fill, in order
	orig     []string // the word's letters as displayed
	filled   int
	attempts int
	disabled map[string]bool
	found    map[int]bool
	wrong    map[int]bool
	grades   []int
	hint     bool

	wobble           int
	wobbleKey        string
	successTimer     int
	holdFrames       int
	justUnlocked     bool
	lastTickets      int      // tickets earned by the round that just finished
	newWagons        []string // steps whose wagon the round just earned
	reviewOpened     bool     // the round just opened the review station
	roundStartWagons map[int]bool
	particles        []particle
	pictures         map[string]*ebiten.Image
}

// New creates the Γλώσσα game with its saved progress.
func New() (*Game, error) {
	r, err := engine.NewRenderer()
	if err != nil {
		return nil, err
	}
	snd := engine.NewAudioManager()
	g := &Game{
		r:        r,
		audio:    snd,
		voice:    engine.NewNarrator(snd.Context(), voiceClips()),
		save:     loadSave(),
		pictures: map[string]*ebiten.Image{},
	}
	g.voice.Enabled = !g.save.VoiceOff
	g.gen = glossa.Generator{Rand: rand.New(rand.NewSource(time.Now().UnixNano())), Reached: g.save.Reached}
	g.station = g.save.Station
	return g, nil
}

// Show returns to the train; the app calls it when the child picks Γλώσσα.
func (g *Game) Show() {
	g.st = stateStations
	g.voice.Say(glossa.VStations)
}

// theme is the colours of the station the child is in.
func (g *Game) theme() *engine.Theme {
	if g.xmas {
		return &xmasart.Theme
	}
	return &Stations[g.station].Theme
}

// enterStation opens station i's levels.
func (g *Game) enterStation(i int) {
	g.station = i
	g.save.Station = i
	g.save.store()
	g.st = stateLevels
	g.voice.Say(glossa.StationVoice(i), glossa.VMenu)
}

func (g *Game) startRound(l glossa.Level) {
	g.level = l
	g.save.focusFor(&g.gen, g.station)
	g.qs = g.gen.Round(l)
	g.qi = 0
	g.grades = make([]int, len(g.qs))
	g.justUnlocked = false
	g.roundStartWagons = g.wagonSnapshot()
	g.loadQuestion()
	g.st = statePlaying
}

func (g *Game) loadQuestion() {
	g.q = g.qs[g.qi]
	g.orig = g.q.Full
	if g.orig == nil {
		for _, r := range g.q.Word.Text {
			g.orig = append(g.orig, string(r))
		}
	}
	g.blanks = nil
	for i, s := range g.q.Shown {
		if s == "" {
			g.blanks = append(g.blanks, i)
		}
	}
	if g.q.Level == glossa.LevelAccent {
		at, _ := strconv.Atoi(g.q.Answer[0])
		g.blanks = []int{at} // shown without its accent rather than left empty
	}
	g.filled, g.attempts = 0, 0
	g.disabled = map[string]bool{}
	g.found = map[int]bool{}
	g.wrong = map[int]bool{}
	g.hint = false
	g.voice.Say(g.q.PromptVoice()...)
}

func (g *Game) grade() {
	switch g.attempts {
	case 0:
		g.grades[g.qi] = 2
	case 1:
		g.grades[g.qi] = 1
	default:
		g.grades[g.qi] = 0
	}
	g.recordDigraphs()
	g.audio.PlayCorrect()
	g.voice.Say(g.praise())
	g.confetti(engine.ScreenWidth/2, 300, 40)
	g.successTimer = 50
	g.save.store()
}

// recordDigraphs counts a finished word for each digraph in it (right
// only at the first try): digraph keys are never pressed alone, so this
// is how μπ or ου earn their wagons.
func (g *Game) recordDigraphs() {
	if g.q.Level == glossa.LevelFindLetter || g.q.Level >= glossa.LevelAccent {
		return // the later levels do not ask the child to spell the word
	}
	for _, gr := range glossa.Graphemes(g.q.Word.Text) {
		if glossa.IsDigraph(gr) {
			g.save.record(gr, g.attempts == 0)
		}
	}
}

// settleRound updates the save for a finished round: best stars, tickets,
// and which wagons and stations it opened. It has no sound or drawing, so
// tests can drive it.
func (g *Game) settleRound(stars int, hadWagon map[int]bool) {
	next := g.level + 1
	wasLocked := next < glossa.NumLevels && !g.save.levelUnlocked(g.station, next)
	reviewWasOpen := g.save.stationOpen(len(Stations) - 1)
	g.save.setBest(g.station, g.level, stars)
	g.lastTickets = stars
	g.save.Tickets += stars
	g.justUnlocked = wasLocked && g.save.levelUnlocked(g.station, next)
	g.reviewOpened = !reviewWasOpen && g.save.stationOpen(len(Stations)-1)
	g.newWagons = nil
	for _, i := range g.save.stationSteps(g.station) {
		if !hadWagon[i] && g.save.hasWagon(i) {
			g.newWagons = append(g.newWagons, glossa.Steps[i])
		}
	}
	g.save.store()
}

// wagonSnapshot remembers which wagons a station had when a round began.
func (g *Game) wagonSnapshot() map[int]bool {
	m := map[int]bool{}
	for _, i := range g.save.stationSteps(g.station) {
		m[i] = g.save.hasWagon(i)
	}
	return m
}

func (g *Game) finishRound() {
	stars := 0
	for _, s := range g.grades {
		if s > 0 {
			stars++
		}
	}
	if g.xmas {
		g.finishXmas(stars)
		return
	}
	g.settleRound(stars, g.roundStartWagons)
	g.st = stateDone
	g.audio.PlayFanfare()
	g.voice.Say(g.doneVoice(stars)...)
	g.confetti(engine.ScreenWidth/2, 200, 120)
}

// pointer returns where the pointer is and whether it was just pressed.
func pointer() (float64, float64, bool) {
	mx, my := ebiten.CursorPosition()
	x, y := float64(mx), float64(my)
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
		tx, ty := ebiten.TouchPosition(ids[0])
		x, y, clicked = float64(tx), float64(ty), true
	}
	return x, y, clicked
}

// held reports whether the pointer is held down inside b.
func held(b engine.Button) bool {
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		if b.Contains(float64(mx), float64(my)) {
			return true
		}
	}
	for _, id := range ebiten.AppendTouchIDs(nil) {
		tx, ty := ebiten.TouchPosition(id)
		if b.Contains(float64(tx), float64(ty)) {
			return true
		}
	}
	return false
}

func (g *Game) Update() error {
	g.voice.Update()
	x, y, clicked := pointer()
	if g.st == stateHelp {
		if clicked {
			g.audio.PlayClick()
			g.voice.Stop()
			g.st = g.prev
		}
		return nil
	}
	if clicked && helpButton(g.st).Contains(x, y) && g.successTimer == 0 {
		g.audio.PlayClick()
		g.prev = g.st
		g.st = stateHelp
		g.voice.Say(glossa.VHelp)
		return nil
	}
	if clicked && g.st != stateSteps && voiceButton(g.st).Contains(x, y) {
		g.toggleVoice()
		return nil
	}
	if g.wobble > 0 {
		g.wobble--
	}
	for i := len(g.particles) - 1; i >= 0; i-- {
		p := &g.particles[i]
		p.x += p.vx
		p.y += p.vy
		p.vy += 0.2
		p.life -= 0.02
		if p.life <= 0 {
			g.particles = append(g.particles[:i], g.particles[i+1:]...)
		}
	}
	if g.successTimer > 0 {
		g.successTimer--
		if g.successTimer == 0 {
			g.qi++
			if g.qi >= len(g.qs) {
				g.finishRound()
			} else {
				g.loadQuestion()
			}
		}
		return nil
	}

	switch g.st {
	case stateStations:
		g.updateStations(x, y, clicked)
	case stateLevels:
		g.updateLevels(x, y, clicked)
	case statePlaying:
		g.updatePlaying(x, y, clicked)
	case stateXmasStory:
		g.updateXmasStory(x, y, clicked)
	case stateDone:
		if g.xmas {
			g.updateXmasDone(x, y, clicked)
			return nil
		}
		g.updateDone(x, y, clicked)
	case stateSteps:
		g.updateSteps(x, y, clicked)
	}
	return nil
}

func (g *Game) updateStations(x, y float64, clicked bool) {
	if held(reachedButton()) {
		g.holdFrames++
		if g.holdFrames >= HoldFrames {
			g.holdFrames = 0
			g.audio.PlayClick()
			g.st = stateSteps
		}
		return
	}
	g.holdFrames = 0
	if !clicked {
		return
	}
	if g.OnExit != nil && exitButton().Contains(x, y) {
		g.voice.Stop()
		g.audio.PlayClick()
		g.OnExit()
		return
	}
	if xmasart.Open() && xmasButton().Contains(x, y) {
		g.audio.PlayClick()
		g.openXmas()
		return
	}
	for i := range Stations {
		if stationCard(i).Contains(x, y) {
			if !g.save.stationOpen(i) {
				g.audio.PlayWrong()
				g.voice.Say(g.lockedVoice(i)...)
				return
			}
			g.audio.PlayClick()
			g.enterStation(i)
			return
		}
	}
}

func (g *Game) updateLevels(x, y float64, clicked bool) {
	if !clicked {
		return
	}
	if trainButton().Contains(x, y) {
		g.audio.PlayClick()
		g.st = stateStations
		g.voice.Say(glossa.VStations)
		return
	}
	if w, ok := mascotWord(Stations[g.station]); ok && mascotSpot().Contains(x, y) {
		g.voice.Say(glossa.WordVoice(w))
		return
	}
	for l := glossa.Level(0); l < glossa.NumLevels; l++ {
		if levelCard(int(l)).Contains(x, y) {
			if !g.save.levelUnlocked(g.station, l) {
				g.audio.PlayWrong()
				return
			}
			g.audio.PlayClick()
			g.startRound(l)
			return
		}
	}
}

func (g *Game) updateSteps(x, y float64, clicked bool) {
	if !clicked {
		return
	}
	if backButton().Contains(x, y) {
		g.audio.PlayClick()
		g.st = stateStations
		return
	}
	for i := range glossa.Steps {
		if stepButton(i).Contains(x, y) {
			g.audio.PlayClick()
			g.save.Reached = i
			g.save.store()
			g.st = stateStations
			return
		}
	}
}

func (g *Game) updatePlaying(x, y float64, clicked bool) {
	if clicked && levelsButton().Contains(x, y) {
		g.audio.PlayClick()
		if g.xmas {
			g.leaveXmas()
			return
		}
		g.st = stateLevels
		g.voice.Say(glossa.VMenu)
		return
	}
	if clicked && (replayButton().Contains(x, y) || (g.q.Level.HasPicture() && pictureCard().Contains(x, y))) {
		g.voice.Say(g.q.PromptVoice()...)
		return
	}
	if g.q.Level == glossa.LevelFindLetter {
		if !clicked {
			return
		}
		for i := range g.q.Grid {
			if gridCell(i, len(g.q.Grid)).Contains(x, y) {
				g.tapCell(i)
				return
			}
		}
		return
	}
	if g.q.Level == glossa.LevelAccent {
		for i := range g.q.Shown {
			if clicked && letterSlot(i, len(g.q.Shown)).Contains(x, y) {
				if pos, ok := g.q.AccentTap(i); ok {
					g.press(strconv.Itoa(pos))
				}
				return
			}
		}
		return
	}
	// Typed letters work too, for a keyboard with a Greek layout.
	for _, r := range ebiten.AppendInputChars(nil) {
		k := glossa.Key(string(r))
		if g.q.Level == glossa.LevelSigma {
			k = string(r) // Key would turn ς into σ
		}
		for _, key := range g.q.Keys {
			if key == k {
				g.press(k)
			}
		}
	}
	if !clicked {
		return
	}
	for i, k := range g.q.Keys {
		if g.keyRect(i).Contains(x, y) {
			g.press(k)
			return
		}
	}
}

func (g *Game) tapCell(i int) {
	if g.found[i] || g.wrong[i] {
		return
	}
	if g.q.IsTarget[i] {
		g.found[i] = true
		g.save.record(g.q.Target, true)
		g.audio.PlayClick()
		g.voice.Say(glossa.LetterVoice(g.q.Target))
		c := gridCell(i, len(g.q.Grid))
		g.confetti(c.X+c.W/2, c.Y+c.H/2, 10)
		for j, t := range g.q.IsTarget {
			if t && !g.found[j] {
				return
			}
		}
		g.grade()
		return
	}
	g.wrong[i] = true
	g.attempts++
	g.save.record(g.q.Target, false)
	g.mistake()
}

// recordLetter keeps letter statistics for the levels answered with letters.
func (g *Game) recordLetter(key string, right bool) {
	if g.q.Level < glossa.LevelAccent {
		g.save.record(key, right)
	}
}

// placed reports whether a word tile already sits in the sentence.
func (g *Game) placed(k string) bool {
	if g.q.Level != glossa.LevelSentence {
		return false
	}
	for _, w := range g.q.Answer[:g.filled] {
		if w == k {
			return true
		}
	}
	return false
}

type result int

const (
	ignored result = iota
	wrongKey
	rightKey
	wordDone
)

// answer applies one key to the current word and says what happened. It
// has no sound or drawing, so tests can drive it.
func (g *Game) answer(k string) result {
	if g.disabled[k] || g.filled >= len(g.q.Answer) || g.placed(k) {
		return ignored
	}
	want := g.q.Answer[g.filled]
	if k != want {
		g.disabled[k] = true
		g.wobbleKey = k
		g.attempts++
		g.recordLetter(want, false)
		return wrongKey
	}
	g.recordLetter(want, true)
	pos := g.blanks[g.filled]
	g.q.Shown[pos] = g.orig[pos]
	g.filled++
	g.disabled = map[string]bool{}
	if g.filled == len(g.q.Answer) {
		return wordDone
	}
	return rightKey
}

func (g *Game) press(k string) {
	switch g.answer(k) {
	case wrongKey:
		g.mistake()
	case rightKey:
		g.audio.PlayClick()
	case wordDone:
		g.grade()
	}
}

// mistake shows the hint and plays the wrong sound; the caller has
// already counted the attempt.
func (g *Game) mistake() {
	g.hint = true
	g.wobble = 25
	g.audio.PlayWrong()
	g.voice.Say(g.q.HintVoice()...)
}

func (g *Game) updateDone(x, y float64, clicked bool) {
	if !clicked {
		return
	}
	replay, levels, next := doneButtons()
	switch {
	case replay.Contains(x, y):
		g.audio.PlayClick()
		g.startRound(g.level)
	case levels.Contains(x, y):
		g.audio.PlayClick()
		g.st = stateLevels
		g.voice.Say(glossa.VMenu)
	case next.Contains(x, y):
		n := g.level + 1
		if n >= glossa.NumLevels {
			g.audio.PlayClick()
			g.st = stateLevels
			return
		}
		if !g.save.levelUnlocked(g.station, n) {
			g.audio.PlayWrong()
			return
		}
		g.audio.PlayClick()
		g.startRound(n)
	}
}

func (g *Game) confetti(x, y float64, n int) {
	palette := [][4]uint8{{255, 99, 132, 255}, {54, 162, 235, 255}, {255, 206, 86, 255}, {75, 192, 192, 255}, {153, 102, 255, 255}}
	for i := 0; i < n; i++ {
		a := rand.Float64() * 2 * math.Pi
		sp := 2 + rand.Float64()*5
		g.particles = append(g.particles, particle{
			x: x, y: y, vx: math.Cos(a) * sp, vy: math.Sin(a)*sp - 3, life: 1,
			clr: palette[rand.Intn(len(palette))],
		})
	}
}

func (g *Game) picture(w glossa.Word) *ebiten.Image {
	if img, ok := g.pictures[w.Picture]; ok {
		return img
	}
	img := xmasPicture(w)
	if b, err := glossa.PicturePNG(w); err == nil {
		if decoded, _, err := image.Decode(bytes.NewReader(b)); err == nil {
			img = ebiten.NewImageFromImage(decoded)
		}
	}
	g.pictures[w.Picture] = img
	return img
}

func (g *Game) Layout(int, int) (int, int) { return engine.ScreenWidth, engine.ScreenHeight }

func reachedLabel(i int) string {
	return "Φτάσαμε στο: " + strings.ToUpper(glossa.Steps[i])
}

// doneVoice follows the end-of-round card: title, then unlocked or retry.
func (g *Game) doneVoice(stars int) []string {
	keys := []string{glossa.VDoneGood}
	if stars < LevelPassStars {
		keys = []string{glossa.VDoneTry}
	}
	switch {
	case g.justUnlocked:
		keys = append(keys, glossa.VDoneOpen)
	case stars < LevelPassStars && g.level+1 < glossa.NumLevels && !g.save.levelUnlocked(g.station, g.level+1):
		keys = append(keys, glossa.VDoneRetry)
	}
	if len(g.newWagons) > 0 {
		keys = append(keys, glossa.VNewWagon)
	}
	if g.reviewOpened {
		keys = append(keys, glossa.VReviewOpen)
	}
	return keys
}

// lockedVoice is said when the child taps a closed station.
func (g *Game) lockedVoice(i int) []string {
	if Stations[i].Unit < 0 {
		return []string{glossa.VLockedTickets}
	}
	return []string{glossa.VLocked}
}

// toggleVoice mutes or unmutes the narration and remembers the choice.
func (g *Game) toggleVoice() {
	g.audio.PlayClick()
	g.voice.Enabled = !g.voice.Enabled
	g.save.VoiceOff = !g.voice.Enabled
	g.save.store()
	if !g.voice.Enabled {
		g.voice.Stop()
	} else if g.st == statePlaying {
		g.voice.Say(g.q.PromptVoice()...)
	}
}

// ResetProgress wipes the Γλώσσα progress on this device (see resetSave).
// The parent view in the math game calls it through the app.
func (g *Game) ResetProgress() {
	g.save = resetSave(g.save)
	g.level, g.station, g.xmas = 0, 0, false
	g.justUnlocked = false
	g.st = stateStations
	g.save.store()
}
