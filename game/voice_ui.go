package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"school_games/engine"

	"school_games/game/voice"
)

// Tap targets that replay the spoken prompt during play.
var (
	promptBubble = Button{X: 220, Y: 115, W: 880, H: 90}
	replayButton = Button{X: 1115, Y: 130, W: 60, H: 60}
	mascotArea   = Button{X: 50, Y: 160, W: 140, H: 160}
)

// voiceButton is the speaker on/off toggle, placed next to the "?" button.
func (g *Game) voiceButton() Button {
	screenState := g.state
	if screenState == StateHelp {
		screenState = g.prevState
	}
	if screenState == StateThemeSelect {
		return Button{X: ScreenWidth - 170, Y: 24, W: 64, H: 52}
	}
	return g.btnVoice
}

func (g *Game) voiceButtonVisible() bool { return g.helpButtonVisible() }

// toggleVoice mutes or unmutes the narration and remembers the choice.
func (g *Game) toggleVoice() {
	g.audio.PlayClick()
	g.voice.Enabled = !g.voice.Enabled
	g.saveData.VoiceOff = !g.voice.Enabled
	SaveGame(g.saveData)
	if !g.voice.Enabled {
		g.voice.Stop()
		return
	}
	switch g.state {
	case StatePlaying:
		g.sayQuestion()
	case StateThemeSelect:
		g.voice.Say(voice.MenuWorld)
	case StateLevelSelect:
		g.voice.Say(voice.MenuLevel)
	}
}

// speakOnEnter speaks a screen's instruction the first tick after we enter it.
func (g *Game) speakOnEnter() {
	if g.state == g.lastState {
		return
	}
	prev := g.lastState
	g.lastState = g.state
	switch g.state {
	case StateThemeSelect:
		g.voice.Say(voice.MenuWorld)
	case StateLevelSelect:
		g.voice.Say(voice.MenuLevel)
	case StateXmasStory:
		g.voice.Say(voice.XmasStory)
	case StateRoundSuccess:
		g.voice.Say(g.roundEndVoice()...)
	case StateHelp:
		g.voice.Say(voice.Help)
	case StatePlaying:
		if prev == StateHelp {
			g.sayQuestion() // StartRound already spoke when coming from the level list
		}
	}
}

// roundEndVoice follows the same choice of title as drawRoundSuccess.
func (g *Game) roundEndVoice() []string {
	var keys []string
	if g.isXmas() {
		if keys = append(keys, voice.XmasEnd); g.justUnlocked != nil {
			keys = append(keys, voice.WinNewWorld)
		}
		return keys
	}
	switch {
	case g.justUnlocked != nil:
		keys = append(keys, voice.WinNewWorld)
	case g.justUnlockedLevel:
		keys = append(keys, voice.WinNewLevel)
	case g.totalGoldStars == roundLength(g.mode):
		if roundLength(g.mode) == ReviewQuestions {
			keys = append(keys, voice.WinPerfect10)
		} else {
			keys = append(keys, voice.WinPerfect)
		}
	case savedStars(g.totalGoldStars, roundLength(g.mode)) >= 3:
		keys = append(keys, voice.WinGood)
	default:
		keys = append(keys, voice.WinTry)
	}
	if _, action := g.afterRound(); action == nextLocked && g.saveData.LevelHighScores[int(g.mode)] < LevelPassStars {
		keys = append(keys, voice.WinRetryA, voice.N(LevelPassStars), voice.WinRetryB)
	}
	return keys
}

func (g *Game) drawVoiceButton(screen *ebiten.Image, btn Button, clr color.RGBA) {
	mx, my := ebiten.CursorPosition()
	border := clr
	thick := float32(3)
	if btn.Contains(float64(mx), float64(my)) {
		thick = 5
		border = g.theme.AccentColor
	}
	vector.DrawFilledRect(screen, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), color.RGBA{255, 255, 255, 255}, true)
	vector.StrokeRect(screen, float32(btn.X), float32(btn.Y), float32(btn.W), float32(btn.H), thick, border, true)
	engine.DrawSpeakerIcon(screen, btn.X+btn.W/2-6, btn.Y+btn.H/2, 13, border, g.voice.Enabled)
}

// drawReplayButton is the round speaker next to the prompt: tap to hear it again.
func (g *Game) drawReplayButton(screen *ebiten.Image) {
	b := replayButton
	cx, cy, r := b.X+b.W/2, b.Y+b.H/2, b.W/2
	mx, my := ebiten.CursorPosition()
	bg := g.theme.PrimaryColor
	if b.Contains(float64(mx), float64(my)) || g.voice.Speaking() {
		bg = g.theme.AccentColor
	}
	vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(r), bg, true)
	engine.DrawSpeakerIcon(screen, cx-6, cy, 13, color.RGBA{255, 255, 255, 255}, true)
}
