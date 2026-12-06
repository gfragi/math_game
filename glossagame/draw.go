package glossagame

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"school_games/engine"
	"school_games/glossa"
)

const (
	sw = float64(engine.ScreenWidth)
	sh = float64(engine.ScreenHeight)
)

var (
	white   = color.RGBA{255, 255, 255, 255}
	ink     = color.RGBA{40, 44, 70, 255}
	soft    = color.RGBA{110, 110, 130, 255}
	navy    = color.RGBA{30, 70, 150, 255}
	green   = color.RGBA{46, 160, 90, 255}
	paleGrn = color.RGBA{220, 245, 228, 255}
	grey    = color.RGBA{215, 215, 222, 255}
	greyInk = color.RGBA{165, 165, 175, 255}
	bgPage  = color.RGBA{250, 247, 240, 255}
)

// ---- layout (shared by Update and Draw) ----

func exitButton() engine.Button { return engine.Button{X: 25, Y: 22, W: 150, H: 52, Label: "Αρχή"} }
func levelsButton() engine.Button {
	return engine.Button{X: 25, Y: 18, W: 150, H: 48, Label: "Επίπεδα"}
}
func backButton() engine.Button { return engine.Button{X: 25, Y: 22, W: 150, H: 52, Label: "Πίσω"} }
func reachedButton() engine.Button {
	return engine.Button{X: sw/2 - 190, Y: 628, W: 380, H: 56}
}

func levelCard(i int) engine.Button {
	const w, h, gap = 360.0, 190.0, 30.0
	if i < 3 {
		x := (sw - (3*w + 2*gap)) / 2
		return engine.Button{X: x + float64(i)*(w+gap), Y: 165, W: w, H: h}
	}
	x := (sw - (2*w + gap)) / 2
	return engine.Button{X: x + float64(i-3)*(w+gap), Y: 165 + h + 30, W: w, H: h}
}

func stepButton(i int) engine.Button {
	const cols, w, h, gap = 9, 104.0, 86.0, 14.0
	x0 := (sw - (cols*w + (cols-1)*gap)) / 2
	return engine.Button{X: x0 + float64(i%cols)*(w+gap), Y: 170 + float64(i/cols)*(h+gap), W: w, H: h}
}

func keyButton(i, n int) engine.Button {
	perRow := n
	if n > 12 {
		perRow = (n + 1) / 2
	}
	const gap = 10.0
	w := math.Min(92, (sw-80-float64(perRow-1)*gap)/float64(perRow))
	h := 78.0
	row, col := i/perRow, i%perRow
	inRow := perRow
	if row == 1 {
		inRow = n - perRow
	}
	x0 := (sw - (float64(inRow)*w + float64(inRow-1)*gap)) / 2
	y := 530.0
	if n > perRow {
		y = 500 + float64(row)*(h+gap)
	}
	return engine.Button{X: x0 + float64(col)*(w+gap), Y: y, W: w, H: h}
}

func gridCell(i, n int) engine.Button {
	cols := (n + 1) / 2
	const w, h, gap = 150.0, 150.0, 22.0
	x0 := (sw - (float64(cols)*w + float64(cols-1)*gap)) / 2
	return engine.Button{X: x0 + float64(i%cols)*(w+gap), Y: 220 + float64(i/cols)*(h+gap), W: w, H: h}
}

func doneButtons() (replay, levels, next engine.Button) {
	const w, h, gap = 215.0, 56.0, 20.0
	x0 := (sw - (3*w + 2*gap)) / 2
	y := (sh-460)/2 + 370
	return engine.Button{X: x0, Y: y, W: w, H: h, Label: "Ξανά"},
		engine.Button{X: x0 + w + gap, Y: y, W: w, H: h, Label: "Επίπεδα"},
		engine.Button{X: x0 + 2*(w+gap), Y: y, W: w, H: h, Label: "Επόμενο"}
}

// ---- drawing helpers ----

func rect(dst *ebiten.Image, b engine.Button, fill, border color.Color, thick float32) {
	vector.DrawFilledRect(dst, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), fill, true)
	if thick > 0 {
		vector.StrokeRect(dst, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), thick, border, true)
	}
}

func hover(b engine.Button) bool {
	mx, my := ebiten.CursorPosition()
	return b.Contains(float64(mx), float64(my))
}

// textMid draws str centred in b at the given size.
func (g *Game) textMid(dst *ebiten.Image, str string, b engine.Button, size string, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(b.X+b.W/2, b.Y+b.H/2)
	op.ColorScale.ScaleWithColor(clr)
	op.PrimaryAlign = text.AlignCenter
	op.SecondaryAlign = text.AlignCenter
	g.r.DrawTextWith(dst, str, size, op)
}

func (g *Game) navButton(dst *ebiten.Image, b engine.Button, icon string, clr color.RGBA) {
	border, thick := clr, float32(3)
	if hover(b) {
		border, thick = g.theme().AccentColor, 5
	}
	rect(dst, b, white, border, thick)
	switch icon {
	case "home":
		g.r.DrawHomeIcon(dst, b.X+28, b.Y+b.H/2, 12, border)
	case "list":
		g.r.DrawListIcon(dst, b.X+28, b.Y+b.H/2, 10, border)
	default:
		g.r.DrawPlayTriangle(dst, b.X+26, b.Y+b.H/2, -9, border)
	}
	g.textMid(dst, b.Label, engine.Button{X: b.X + 44, Y: b.Y, W: b.W - 50, H: b.H}, "medium", border)
}

func (g *Game) Draw(screen *ebiten.Image) {
	switch g.st {
	case stateLevels:
		g.drawLevels(screen)
	case stateSteps:
		g.drawSteps(screen)
	case statePlaying:
		g.drawPlaying(screen)
	case stateDone:
		g.drawPlaying(screen)
		g.drawDone(screen)
	}
	for _, p := range g.particles {
		c := color.RGBA{p.clr[0], p.clr[1], p.clr[2], uint8(255 * math.Max(0, p.life))}
		vector.DrawFilledRect(screen, float32(p.x), float32(p.y), 8, 8, c, true)
	}
}

func (g *Game) drawLevels(screen *ebiten.Image) {
	screen.Fill(bgPage)
	g.r.DrawText(screen, "Γλώσσα", sw/2, 30, "title", navy, text.AlignCenter)
	g.r.DrawText(screen, "Διάλεξε επίπεδο:", sw/2, 92, "large", soft, text.AlignCenter)
	g.drawVoiceButton(screen, navy)
	if g.OnExit != nil {
		g.navButton(screen, exitButton(), "home", navy)
	}

	for l := glossa.Level(0); l < glossa.NumLevels; l++ {
		th := engine.Themes[engine.ThemeOrder[int(l)%len(engine.ThemeOrder)]]
		card := levelCard(int(l))
		open := g.save.levelUnlocked(l)
		fill, border := th.CardBg, th.PrimaryColor
		titleClr, descClr := th.PrimaryColor, ink
		if !open {
			fill, border, titleClr, descClr = color.RGBA{246, 245, 247, 255}, grey, greyInk, greyInk
		} else if hover(card) {
			border = th.AccentColor
		}
		rect(screen, card, fill, border, 4)
		info := glossa.Levels[l]
		g.r.DrawText(screen, fmt.Sprintf("%d. %s", l+1, info.Title), card.X+card.W/2, card.Y+22, "large", titleClr, text.AlignCenter)
		g.r.DrawText(screen, info.Desc, card.X+card.W/2, card.Y+68, "small", descClr, text.AlignCenter)
		if !open {
			g.r.DrawLockIcon(screen, card.X+card.W/2, card.Y+135, 14, greyInk)
			continue
		}
		best := g.save.Best[int(l)]
		for s := 0; s < glossa.QuestionsPerRound; s++ {
			clr := color.RGBA{215, 220, 228, 255}
			if s < best {
				clr = color.RGBA{255, 200, 0, 255}
			}
			g.r.DrawStar(screen, card.X+card.W/2+float64(s-2)*44, card.Y+140, 17, clr)
		}
	}

	// Grown-ups: hold to say where the class has reached.
	b := reachedButton()
	rect(screen, b, color.RGBA{238, 243, 252, 255}, navy, 2)
	if g.holdFrames > 0 {
		fillW := b.W * float64(g.holdFrames) / HoldFrames
		vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(fillW), float32(b.H), color.RGBA{190, 210, 245, 255}, true)
	}
	g.textMid(screen, reachedLabel(g.save.Reached), b, "medium", navy)
	g.r.DrawText(screen, "για γονείς: κράτα πατημένο", sw/2, b.Y+b.H+6, "small", soft, text.AlignCenter)
}

func (g *Game) drawSteps(screen *ebiten.Image) {
	screen.Fill(bgPage)
	g.navButton(screen, backButton(), "back", navy)
	g.r.DrawText(screen, "Ως πού έχει φτάσει η τάξη;", sw/2, 36, "title", navy, text.AlignCenter)
	g.r.DrawText(screen, "Το παιχνίδι δείχνει μόνο λέξεις με γράμματα και ήχους που έχετε μάθει.", sw/2, 100, "medium", soft, text.AlignCenter)
	for i, s := range glossa.Steps {
		b := stepButton(i)
		fill, border, clr := white, navy, navy
		if i <= g.save.Reached {
			fill = color.RGBA{225, 236, 252, 255}
		}
		if i == g.save.Reached {
			fill, clr = navy, white
		}
		if hover(b) {
			border = color.RGBA{243, 156, 18, 255}
		}
		rect(screen, b, fill, border, 3)
		rs := []rune(s)
		label := strings.ToUpper(string(rs[0])) + string(rs[1:])
		g.textMid(screen, label, b, "title", clr)
	}
	g.r.DrawText(screen, fmt.Sprintf("Λέξεις που ταιριάζουν τώρα: %d", g.decodableCount()), sw/2, 600, "medium", soft, text.AlignCenter)
}

func (g *Game) decodableCount() int {
	n := 0
	for _, w := range glossa.Words {
		if glossa.Decodable(w.Text, g.save.Reached) {
			n++
		}
	}
	return n
}

func (g *Game) drawPlaying(screen *ebiten.Image) {
	th := g.theme()
	screen.Fill(th.BgColor)
	vector.DrawFilledRect(screen, 0, 0, float32(sw), 84, th.BannerColor, true)
	vector.StrokeLine(screen, 0, 84, float32(sw), 84, 3, th.PrimaryColor, true)
	g.navButton(screen, levelsButton(), "list", th.PrimaryColor)
	g.r.DrawText(screen, glossa.Levels[g.level].Title, sw/2, 25, "large", th.PrimaryColor, text.AlignCenter)
	g.r.DrawStarMeter(screen, sw-285, 42, g.grades)
	g.r.DrawText(screen, fmt.Sprintf("%d/%d", min(g.qi+1, len(g.qs)), len(g.qs)), sw-45, 31, "small", th.TextColor, text.AlignStart)

	g.drawVoiceButton(screen, th.PrimaryColor)
	g.r.DrawText(screen, g.q.Prompt(), sw/2, 104, "title", th.TextColor, text.AlignCenter)
	g.drawReplayButton(screen, th)
	if g.hint {
		g.r.DrawText(screen, g.q.Hint(), sw/2, 158, "medium", th.AccentColor, text.AlignCenter)
	}

	if g.q.Level == glossa.LevelFindLetter {
		g.drawGrid(screen, th)
		return
	}
	g.drawWord(screen, th)
	g.drawKeys(screen, th)
}

func (g *Game) drawGrid(screen *ebiten.Image, th *engine.Theme) {
	n := len(g.q.Grid)
	for i, l := range g.q.Grid {
		b := gridCell(i, n)
		fill, border, clr := white, th.PrimaryColor, ink
		switch {
		case g.found[i]:
			fill, border, clr = paleGrn, green, green
		case g.wrong[i]:
			fill, border, clr = grey, greyInk, greyInk
		case hover(b):
			border = th.AccentColor
		}
		if g.wrong[i] && g.wobble > 0 {
			b.X += math.Sin(float64(g.wobble)) * 6
		}
		rect(screen, b, fill, border, 4)
		g.textMid(screen, l, b, "huge", clr)
	}
}

func (g *Game) drawWord(screen *ebiten.Image, th *engine.Theme) {
	// Picture card on the left.
	card := pictureCard()
	rect(screen, card, white, th.PrimaryColor, 4)
	if img := g.picture(g.q.Word); img != nil {
		op := &ebiten.DrawImageOptions{}
		s := 230 / float64(img.Bounds().Dx())
		op.GeoM.Scale(s, s)
		op.GeoM.Translate(card.X+20, card.Y+20)
		op.Filter = ebiten.FilterLinear
		screen.DrawImage(img, op)
	}

	// Letter slots on the right. «Πρώτο γράμμα» shows only the first slot,
	// so the rest of the word does not give the answer away.
	letters := g.q.Shown
	if g.q.Level == glossa.LevelFirstLetter {
		letters = letters[:1]
	}
	n := float64(len(letters))
	const areaX, areaW, gap = 410.0, 800.0, 10.0
	w := math.Min(84, (areaW-(n-1)*gap)/n)
	x0 := areaX + (areaW-(n*w+(n-1)*gap))/2
	for i, l := range letters {
		b := engine.Button{X: x0 + float64(i)*(w+gap), Y: 270, W: w, H: 120}
		current := g.filled < len(g.blanks) && g.blanks[g.filled] == i
		border := th.PrimaryColor
		if current {
			border = th.AccentColor
		}
		if l == "" {
			rect(screen, b, color.RGBA{255, 255, 255, 200}, border, 4)
			if current {
				vector.StrokeLine(screen, float32(b.X+12), float32(b.Y+b.H-18), float32(b.X+b.W-12), float32(b.Y+b.H-18), 4, th.AccentColor, true)
			}
			continue
		}
		rect(screen, b, white, border, 2)
		size := "huge"
		if w < 64 {
			size = "title"
		}
		g.textMid(screen, l, b, size, ink) // slots are white in every world
	}
}

func (g *Game) drawKeys(screen *ebiten.Image, th *engine.Theme) {
	n := len(g.q.Keys)
	for i, k := range g.q.Keys {
		b := keyButton(i, n)
		fill, border, clr := white, th.PrimaryColor, ink
		if g.disabled[k] {
			fill, border, clr = grey, greyInk, greyInk
			if k == g.wobbleKey && g.wobble > 0 {
				b.X += math.Sin(float64(g.wobble)) * 6
			}
		} else if hover(b) {
			border = th.AccentColor
		}
		rect(screen, b, fill, border, 3)
		g.textMid(screen, k, b, "title", clr)
	}
}

func (g *Game) drawDone(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, float32(sw), float32(sh), color.RGBA{0, 0, 0, 120}, true)
	th := g.theme()
	card := engine.Button{X: (sw - 760) / 2, Y: (sh - 460) / 2, W: 760, H: 460}
	rect(screen, card, white, th.PrimaryColor, 5)
	stars := 0
	for _, s := range g.grades {
		if s > 0 {
			stars++
		}
	}
	title := "Μπράβο!"
	if stars < LevelPassStars {
		title = "Καλή προσπάθεια!"
	}
	g.r.DrawText(screen, title, sw/2, card.Y+30, "title", th.PrimaryColor, text.AlignCenter)
	for i, s := range g.grades {
		clr := color.RGBA{215, 220, 228, 255}
		switch s {
		case 2:
			clr = color.RGBA{255, 200, 0, 255}
		case 1:
			clr = color.RGBA{190, 205, 220, 255}
		}
		g.r.DrawStar(screen, sw/2+float64(i-2)*80, card.Y+150, 24, clr)
	}
	g.r.DrawText(screen, fmt.Sprintf("Αστέρια: %d/%d", stars, len(g.grades)), sw/2, card.Y+215, "large", ink, text.AlignCenter)
	switch {
	case g.justUnlocked:
		g.r.DrawText(screen, "Άνοιξε το επόμενο επίπεδο!", sw/2, card.Y+265, "large", green, text.AlignCenter)
	case stars < LevelPassStars && g.level+1 < glossa.NumLevels && !g.save.levelUnlocked(g.level+1):
		g.r.DrawText(screen, fmt.Sprintf("Μάζεψε %d αστέρια για το επόμενο επίπεδο.", LevelPassStars), sw/2, card.Y+265, "medium", soft, text.AlignCenter)
	}
	replay, levels, next := doneButtons()
	for _, b := range []engine.Button{replay, levels, next} {
		fill, clr := th.PrimaryColor, white
		if b == next && g.level+1 < glossa.NumLevels && !g.save.levelUnlocked(g.level+1) {
			fill, clr = grey, greyInk
		}
		rect(screen, b, fill, th.PrimaryColor, 0)
		if hover(b) {
			rect(screen, b, color.RGBA{255, 255, 255, 40}, th.AccentColor, 3)
		}
		g.textMid(screen, b.Label, b, "medium", clr)
	}
}

// voiceButton is the speaker on/off toggle for a screen.
func voiceButton(st state) engine.Button {
	switch st {
	case stateLevels:
		return engine.Button{X: sw - 100, Y: 22, W: 64, H: 52}
	case statePlaying:
		return engine.Button{X: 190, Y: 18, W: 60, H: 48}
	}
	return engine.Button{}
}

// replayButton says the instruction again.
func replayButton() engine.Button { return engine.Button{X: sw - 110, Y: 98, W: 60, H: 60} }

// pictureCard is the word's picture; tapping it says the word again.
func pictureCard() engine.Button { return engine.Button{X: 90, Y: 200, W: 270, H: 270} }

func (g *Game) drawVoiceButton(screen *ebiten.Image, clr color.RGBA) {
	b := voiceButton(g.st)
	border := clr
	if hover(b) {
		border = g.theme().AccentColor
	}
	rect(screen, b, white, border, 3)
	engine.DrawSpeakerIcon(screen, b.X+b.W/2-6, b.Y+b.H/2, 13, border, g.voice.Enabled)
}

func (g *Game) drawReplayButton(screen *ebiten.Image, th *engine.Theme) {
	if !g.voice.Enabled {
		return
	}
	b := replayButton()
	bg := th.PrimaryColor
	if hover(b) || g.voice.Speaking() {
		bg = th.AccentColor
	}
	vector.DrawFilledCircle(screen, float32(b.X+b.W/2), float32(b.Y+b.H/2), float32(b.W/2), bg, true)
	engine.DrawSpeakerIcon(screen, b.X+b.W/2-6, b.Y+b.H/2, 13, white, true)
}
