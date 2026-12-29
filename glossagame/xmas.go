package glossagame

import (
	"fmt"
	"image/color"
	"math/rand"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"school_games/engine"
	"school_games/glossa"
	"school_games/xmas"
	"school_games/xmasart"
)

// The Christmas round of Γλώσσα: glossa.XmasRound on the shared story.

func xmasButton() engine.Button {
	return engine.Button{X: sw - 370, Y: 628, W: 330, H: 56, Label: xmas.Title}
}
func xmasStartButton() engine.Button {
	return engine.Button{X: sw/2 - 110, Y: 640, W: 220, H: 60, Label: xmas.Start}
}
func xmasDoneButtons() (replay, train engine.Button) {
	return engine.Button{X: sw/2 - 235, Y: 648, W: 215, H: 56, Label: "Ξανά"},
		engine.Button{X: sw/2 + 20, Y: 648, W: 215, H: 56, Label: "Τρένο"}
}

func (g *Game) openXmas() {
	g.xmas = true
	g.st = stateXmasStory
	g.voice.Say(glossa.VXmasStory)
}

func (g *Game) startXmasRound() {
	g.xmas = true
	g.gen.Reached = g.save.Reached
	g.gen.Focus = glossa.FocusAll
	g.qs, g.save.XmasSeen = g.gen.XmasRound(g.save.XmasSeen)
	g.save.store()
	g.qi = 0
	g.grades = make([]int, len(g.qs))
	g.loadQuestion()
	g.st = statePlaying
}

func (g *Game) leaveXmas() {
	g.xmas = false
	g.st = stateStations
	g.voice.Say(glossa.VStations)
}

// settleXmas updates the save for a finished Christmas round. Stars are
// tickets, as in every round; the best score has its own place.
func (g *Game) settleXmas(stars int) {
	wasOpen := g.save.stationOpen(len(Stations) - 1)
	g.save.XmasBest = max(g.save.XmasBest, stars*glossa.QuestionsPerRound/xmas.Jobs)
	g.lastTickets = stars
	g.save.Tickets += stars
	g.justUnlocked, g.newWagons = false, nil
	g.reviewOpened = !wasOpen && g.save.stationOpen(len(Stations)-1)
	g.save.store()
}

func (g *Game) finishXmas(stars int) {
	g.settleXmas(stars)
	g.st = stateDone
	g.audio.PlayFanfare()
	keys := []string{glossa.VXmasEnd}
	if g.reviewOpened {
		keys = append(keys, glossa.VReviewOpen)
	}
	g.voice.Say(keys...)
	g.confetti(sw/2, 300, 120)
}

// praise is said after a finished question.
func (g *Game) praise() string {
	if g.xmas {
		return glossa.VXmasLamps[rand.Intn(len(glossa.VXmasLamps))]
	}
	return []string{glossa.VPraise1, glossa.VPraise2, glossa.VPraise3}[rand.Intn(3)]
}

// xmasLit is how many lamps are on: one for each finished job.
func (g *Game) xmasLit() int {
	if g.successTimer > 0 {
		return g.qi + 1
	}
	return g.qi
}

func (g *Game) updateXmasStory(x, y float64, clicked bool) {
	switch {
	case !clicked:
	case trainButton().Contains(x, y):
		g.audio.PlayClick()
		g.leaveXmas()
	case xmasStartButton().Contains(x, y):
		g.audio.PlayClick()
		g.startXmasRound()
	}
}

func (g *Game) updateXmasDone(x, y float64, clicked bool) {
	replay, train := xmasDoneButtons()
	switch {
	case !clicked:
	case replay.Contains(x, y):
		g.audio.PlayClick()
		g.startXmasRound()
	case train.Contains(x, y):
		g.audio.PlayClick()
		g.leaveXmas()
	}
}

// xmasPicture draws a word's picture, if it is one of ours.
func xmasPicture(w glossa.Word) *ebiten.Image {
	kind, ok := strings.CutPrefix(w.Picture, glossa.XmasPicture)
	if !ok || !xmasart.Has(kind) {
		return nil
	}
	img := ebiten.NewImage(384, 384)
	xmasart.Draw(img, kind, 192, 192, 175)
	return img
}

// solidButton is a button in the round's main colour, or white.
func (g *Game) solidButton(screen *ebiten.Image, b engine.Button, main bool) {
	th := g.theme()
	fill, clr := white, th.PrimaryColor
	if main {
		fill, clr = th.PrimaryColor, white
	}
	border, thick := th.PrimaryColor, float32(3)
	if hover(b) {
		border, thick = th.AccentColor, 5
	}
	rect(screen, b, fill, border, thick)
	g.textMid(screen, b.Label, b, "medium", clr)
}

func (g *Game) drawXmasButton(screen *ebiten.Image) {
	b := xmasButton()
	th := &xmasart.Theme
	border, thick := th.PrimaryColor, float32(3)
	if hover(b) {
		border, thick = th.AccentColor, 5
	}
	rect(screen, b, white, border, thick)
	xmasart.Draw(screen, "tree", b.X+34, b.Y+b.H/2, 25)
	g.textMid(screen, b.Label, engine.Button{X: b.X + 50, Y: b.Y, W: b.W - 56, H: b.H}, "large", border)
}

func (g *Game) drawXmasStory(screen *ebiten.Image) {
	xmasart.DrawScene(screen, 0)
	th := g.theme()
	rect(screen, engine.Button{X: 150, Y: 82, W: 980, H: 84}, white, th.PrimaryColor, 3)
	g.r.DrawText(screen, xmas.StoryTop, sw/2, 92, "medium", ink, text.AlignCenter)
	g.r.DrawText(screen, xmas.StoryBottom, sw/2, 126, "medium", ink, text.AlignCenter)
	g.navButton(screen, trainButton(), "back", th.PrimaryColor)
	g.solidButton(screen, xmasStartButton(), true)
}

func (g *Game) drawXmasDone(screen *ebiten.Image) {
	xmasart.DrawScene(screen, xmas.Jobs)
	th := g.theme()
	rect(screen, engine.Button{X: 240, Y: 20, W: 800, H: 128}, white, th.PrimaryColor, 3)
	g.r.DrawText(screen, xmas.End, sw/2, 28, "title", th.PrimaryColor, text.AlignCenter)
	xmasart.DrawStarBand(screen)
	g.r.DrawStarMeter(screen, 438, 110, g.grades)
	drawTicket(screen, 786, 110, 0.9)
	g.r.DrawText(screen, fmt.Sprintf("+%d   Σύνολο: %d", g.lastTickets, g.save.Tickets), 818, 97, "medium", navy, text.AlignStart)
	if g.reviewOpened {
		b := engine.Button{X: 390, Y: 596, W: 500, H: 42}
		rect(screen, b, white, green, 3)
		g.textMid(screen, "Άνοιξε ο σταθμός «Η Γιορτή»!", b, "medium", green)
	}
	replay, train := xmasDoneButtons()
	g.solidButton(screen, replay, false)
	g.solidButton(screen, train, true)
}

// drawOrnament is a letter's cell in «find the letter»: a ball to hang.
func (g *Game) drawOrnament(screen *ebiten.Image, b engine.Button, fill, border color.RGBA) {
	cx, cy, r := float32(b.X+b.W/2), float32(b.Y+b.H/2), float32(b.H/2-6)
	vector.DrawFilledRect(screen, cx-12, cy-r-10, 24, 16, color.RGBA{190, 135, 20, 255}, true)
	vector.DrawFilledCircle(screen, cx, cy, r, fill, true)
	vector.StrokeCircle(screen, cx, cy, r, 5, border, true)
}
