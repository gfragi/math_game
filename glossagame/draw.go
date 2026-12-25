package glossagame

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"school_games/engine"
	"school_games/glossa"
	"school_games/xmasart"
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

// trainButton goes from a station back to the train.
func trainButton() engine.Button {
	return engine.Button{X: 25, Y: 22, W: 150, H: 52, Label: "Τρένο"}
}

// mascotSpot is the station's mascot, top right; tapping it says its name.
func mascotSpot() engine.Button { return engine.Button{X: sw - 272, Y: 12, W: 80, H: 80} }

// helpButton is the «?» button: next to the speaker on the train and
// station screens, in the top bar while playing. Other screens have none.
func helpButton(st state) engine.Button {
	switch st {
	case stateStations, stateLevels:
		return engine.Button{X: sw - 178, Y: 22, W: 64, H: 52}
	case statePlaying:
		return engine.Button{X: 265, Y: 18, W: 60, H: 48}
	}
	return engine.Button{}
}

// stationCard is station i's card in a 3x2 grid.
func stationCard(i int) engine.Button {
	const w, h, gapX, gapY = 370.0, 205.0, 28.0, 22.0
	x := (sw - (3*w + 2*gapX)) / 2
	return engine.Button{X: x + float64(i%3)*(w+gapX), Y: 150 + float64(i/3)*(h+gapY), W: w, H: h}
}

// levelCard is level i's card, four to a row.
func levelCard(i int) engine.Button {
	const w, h, gapX, gapY = 296.0, 140.0, 12.0, 8.0
	x := (sw - (4*w + 3*gapX)) / 2
	return engine.Button{X: x + float64(i%4)*(w+gapX), Y: 100 + float64(i/4)*(h+gapY), W: w, H: h}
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

// wordKey is word tile i of n, for the levels answered with whole words.
func wordKey(i, n int) engine.Button {
	const gap, h = 14.0, 84.0
	w := math.Min(210, (sw-80-float64(n-1)*gap)/float64(n))
	x0 := (sw - (float64(n)*w + float64(n-1)*gap)) / 2
	return engine.Button{X: x0 + float64(i)*(w+gap), Y: 520, W: w, H: h}
}

// keyRect is answer key i of the current question.
func (g *Game) keyRect(i int) engine.Button {
	if g.q.Level.WholeWords() {
		return wordKey(i, len(g.q.Keys))
	}
	return keyButton(i, len(g.q.Keys))
}

// letterSlot is letter i of an n-letter word, right of the picture.
func letterSlot(i, n int) engine.Button {
	const areaX, areaW, gap = 410.0, 800.0, 10.0
	w := math.Min(84, (areaW-float64(n-1)*gap)/float64(n))
	x0 := areaX + (areaW-(float64(n)*w+float64(n-1)*gap))/2
	return engine.Button{X: x0 + float64(i)*(w+gap), Y: 270, W: w, H: 120}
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
	g.drawScreen(screen, g.st)
	for _, p := range g.particles {
		c := color.RGBA{p.clr[0], p.clr[1], p.clr[2], uint8(255 * math.Max(0, p.life))}
		vector.DrawFilledRect(screen, float32(p.x), float32(p.y), 8, 8, c, true)
	}
}

func (g *Game) drawScreen(screen *ebiten.Image, st state) {
	if st != stateHelp && st != stateSteps && st != stateDone && st != stateXmasStory {
		defer g.drawHelpButton(screen, st)
	}
	switch st {
	case stateStations:
		g.drawStations(screen)
	case stateLevels:
		g.drawLevels(screen)
	case stateSteps:
		g.drawSteps(screen)
	case statePlaying:
		g.drawPlaying(screen)
	case stateXmasStory:
		g.drawXmasStory(screen)
	case stateDone:
		if g.xmas {
			g.drawXmasDone(screen)
			return
		}
		g.drawPlaying(screen)
		g.drawDone(screen)
	case stateHelp:
		g.drawScreen(screen, g.prev)
		g.drawHelp(screen)
	}
}

func (g *Game) drawHelpButton(screen *ebiten.Image, st state) {
	b := helpButton(st)
	clr := g.theme().PrimaryColor
	if st == stateStations {
		clr = navy
	}
	border, thick := clr, float32(3)
	if hover(b) {
		border, thick = g.theme().AccentColor, 5
	}
	rect(screen, b, white, border, thick)
	g.textMid(screen, "?", b, "title", border)
}

// drawHelp is the «Πώς παίζουμε;» card. Its words follow the VHelp clip.
func (g *Game) drawHelp(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, float32(sw), float32(sh), color.RGBA{0, 0, 0, 140}, true)
	const w, h = 1000.0, 560.0
	x, y := (sw-w)/2, (sh-h)/2
	th := g.theme()
	rect(screen, engine.Button{X: x, Y: y, W: w, H: h}, white, navy, 6)
	g.r.DrawText(screen, "Πώς παίζουμε;", x+w/2, y+22, "title", navy, text.AlignCenter)
	iconX, textX := x+60, x+105
	row := func(i int) float64 { return y + 100 + float64(i)*72 }

	g.r.DrawStar(screen, iconX, row(0)+13, 15, color.RGBA{255, 200, 0, 255})
	g.r.DrawText(screen, "Κάθε σωστή λέξη σου δίνει ένα αστέρι. Χρυσό με την 1η προσπάθεια,", textX, row(0)-10, "medium", ink, text.AlignStart)
	g.r.DrawText(screen, fmt.Sprintf("ασημένιο με τη 2η. Με %d από τα 5 ανοίγει το επόμενο επίπεδο.", LevelPassStars), textX, row(0)+18, "medium", ink, text.AlignStart)

	drawTicket(screen, iconX, row(1)+13, 1)
	g.r.DrawText(screen, "Κάθε αστέρι είναι κι ένα εισιτήριο. Μαζεύονται πάντα, και όταν", textX, row(1)-10, "medium", ink, text.AlignStart)
	g.r.DrawText(screen, fmt.Sprintf("ξαναπαίζεις. Με %d εισιτήρια ανοίγει ο σταθμός «Η Γιορτή».", ReviewTickets), textX, row(1)+18, "medium", ink, text.AlignStart)

	g.drawWagon(screen, engine.Button{X: iconX - 20, Y: row(2) - 6, W: 40, H: 30}, "Α", true, th)
	g.r.DrawText(screen, fmt.Sprintf("Κάθε γράμμα είναι ένα βαγόνι. Όταν το βρίσκεις σωστά %d φορές", WagonRight), textX, row(2)-10, "medium", ink, text.AlignStart)
	g.r.DrawText(screen, fmt.Sprintf("στις %d, το βαγόνι παίρνει χρώμα!", RecentAnswers), textX, row(2)+18, "medium", ink, text.AlignStart)

	g.r.DrawLockIcon(screen, iconX, row(3)+15, 13, greyInk)
	g.r.DrawText(screen, "Κάθε σταθμός έχει τα γράμματα μιας ενότητας του βιβλίου.", textX, row(3)-10, "medium", ink, text.AlignStart)
	g.r.DrawText(screen, "Ανοίγει όταν η τάξη μάθει το πρώτο του γράμμα.", textX, row(3)+18, "medium", ink, text.AlignStart)

	engine.DrawSpeakerIcon(screen, iconX-6, row(4)+13, 13, navy, true)
	g.r.DrawText(screen, "Πάτα το ηχείο ή την εικόνα για να ξανακούσεις τι ζητάμε.", textX, row(4)+2, "medium", ink, text.AlignStart)

	g.r.DrawText(screen, "Για γονείς: στην αρχική οθόνη κρατήστε πατημένο το «Φτάσαμε στο…» για να", x+w/2, y+h-72, "small", soft, text.AlignCenter)
	g.r.DrawText(screen, "δηλώσετε ως πού έχει φτάσει η τάξη. Πάτησε οπουδήποτε για να συνεχίσεις.", x+w/2, y+h-44, "small", soft, text.AlignCenter)
}

func (g *Game) drawStations(screen *ebiten.Image) {
	screen.Fill(bgPage)
	g.r.DrawText(screen, "Το Τρενάκι των Γραμμάτων", sw/2, 26, "title", navy, text.AlignCenter)
	g.drawTickets(screen, sw/2, 92)
	g.drawVoiceButton(screen, navy)
	if g.OnExit != nil {
		g.navButton(screen, exitButton(), "home", navy)
	}
	cur := g.save.currentStation()
	for i, st := range Stations {
		g.drawStationCard(screen, i, st, i == cur)
	}

	if xmasart.Open() {
		g.drawXmasButton(screen)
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

// drawTickets is the ticket count pill centred at x.
func (g *Game) drawTickets(screen *ebiten.Image, x, y float64) {
	const w, h = 250.0, 40.0
	pill := engine.Button{X: x - w/2, Y: y, W: w, H: h}
	rect(screen, pill, color.RGBA{255, 246, 220, 255}, color.RGBA{220, 160, 40, 255}, 2)
	drawTicket(screen, pill.X+34, pill.Y+h/2, 0.9)
	g.textMid(screen, fmt.Sprintf("Εισιτήρια: %d", g.save.Tickets), engine.Button{X: pill.X + 56, Y: pill.Y, W: w - 66, H: h}, "medium", color.RGBA{150, 90, 10, 255})
}

func (g *Game) drawStationCard(screen *ebiten.Image, i int, st Station, current bool) {
	card := stationCard(i)
	th := st.Theme
	open := g.save.stationOpen(i)
	fill, border, titleClr := th.BgColor, th.PrimaryColor, th.PrimaryColor
	if !open {
		fill, border, titleClr = color.RGBA{246, 245, 247, 255}, grey, greyInk
	} else if hover(card) {
		border = th.AccentColor
	}
	rect(screen, card, fill, border, 4)
	if open {
		vector.DrawFilledRect(screen, float32(card.X+2), float32(card.Y+2), float32(card.W-4), 50, th.BannerColor, true)
	}
	g.r.DrawText(screen, st.Name, card.X+card.W/2, card.Y+12, "medium", titleClr, text.AlignCenter)

	// Mascot (or every mascot, for the review station).
	pic := engine.Button{X: card.X + 18, Y: card.Y + 64, W: 110, H: 110}
	if w, ok := mascotWord(st); ok {
		g.drawPicture(screen, w, pic, !open)
	} else {
		k := 0
		for _, other := range Stations {
			if w, ok := mascotWord(other); ok {
				g.drawPicture(screen, w, engine.Button{X: pic.X + float64(k%3)*40, Y: pic.Y + 8 + float64(k/3)*52, W: 52, H: 52}, !open)
				k++
			}
		}
	}

	infoX := card.X + 150
	switch {
	case !open && st.Unit < 0:
		drawTicket(screen, infoX+18, card.Y+105, 1.2)
		g.r.DrawText(screen, fmt.Sprintf("%d/%d", g.save.Tickets, st.Tickets), infoX+50, card.Y+90, "large", greyInk, text.AlignStart)
		g.r.DrawLockIcon(screen, card.X+card.W-36, card.Y+170, 12, greyInk)
	case !open:
		first, _ := glossa.UnitRange(st.Unit)
		g.r.DrawText(screen, "Ανοίγει στο", infoX, card.Y+78, "small", greyInk, text.AlignStart)
		g.r.DrawText(screen, upperStep(glossa.Steps[first]), infoX, card.Y+104, "title", greyInk, text.AlignStart)
		g.r.DrawLockIcon(screen, card.X+card.W-36, card.Y+170, 12, greyInk)
	default:
		steps := g.save.stationSteps(i)
		g.r.DrawText(screen, "Βαγόνια", infoX, card.Y+74, "small", soft, text.AlignStart)
		g.r.DrawText(screen, fmt.Sprintf("%d/%d", g.save.wagons(steps), len(steps)), infoX, card.Y+98, "large", th.PrimaryColor, text.AlignStart)
		stars := 0
		for l := glossa.Level(0); l < glossa.NumLevels; l++ {
			stars += g.save.best(i, l)
		}
		g.r.DrawStar(screen, infoX+12, card.Y+165, 12, color.RGBA{255, 200, 0, 255})
		g.r.DrawText(screen, fmt.Sprintf("%d/%d", stars, int(glossa.NumLevels)*glossa.QuestionsPerRound), infoX+30, card.Y+153, "small", ink, text.AlignStart)
	}
	if current && open {
		drawEngine(screen, card.X+card.W-70, card.Y+150, 0.55, th.PrimaryColor, th.AccentColor)
	}
}

// drawPicture draws a word's Twemoji picture inside b, faded when locked.
func (g *Game) drawPicture(screen *ebiten.Image, w glossa.Word, b engine.Button, faded bool) {
	img := g.picture(w)
	if img == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	s := b.W / float64(img.Bounds().Dx())
	op.GeoM.Scale(s, s)
	op.GeoM.Translate(b.X, b.Y)
	op.Filter = ebiten.FilterLinear
	if faded {
		op.ColorScale.ScaleAlpha(0.3)
	}
	screen.DrawImage(img, op)
}

func (g *Game) drawLevels(screen *ebiten.Image) {
	st := Stations[g.station]
	th := &st.Theme
	screen.Fill(th.BgColor)
	g.r.DrawText(screen, st.Name, sw/2, 30, "title", th.PrimaryColor, text.AlignCenter)
	g.drawVoiceButton(screen, th.PrimaryColor)
	g.navButton(screen, trainButton(), "back", th.PrimaryColor)
	if w, ok := mascotWord(st); ok {
		g.drawPicture(screen, w, mascotSpot(), false)
	}

	for l := glossa.Level(0); l < glossa.NumLevels; l++ {
		card := levelCard(int(l))
		open := g.save.levelUnlocked(g.station, l)
		fill, border := th.CardBg, th.PrimaryColor
		titleClr, descClr := th.PrimaryColor, ink
		if !open {
			fill, border, titleClr, descClr = color.RGBA{246, 245, 247, 255}, grey, greyInk, greyInk
		} else if hover(card) {
			border = th.AccentColor
		}
		rect(screen, card, fill, border, 4)
		info := glossa.Levels[l]
		title, size, dy := fmt.Sprintf("%d. %s", l+1, info.Title), "large", 12.0
		if g.r.TextWidth(title, size) > card.W-16 {
			size, dy = "medium", 16
		}
		g.r.DrawText(screen, title, card.X+card.W/2, card.Y+dy, size, titleClr, text.AlignCenter)
		g.r.DrawText(screen, info.Desc, card.X+card.W/2, card.Y+52, "small", descClr, text.AlignCenter)
		if !open {
			g.r.DrawLockIcon(screen, card.X+card.W/2, card.Y+110, 14, greyInk)
			continue
		}
		best := g.save.best(g.station, l)
		for s := 0; s < glossa.QuestionsPerRound; s++ {
			clr := color.RGBA{215, 220, 228, 255}
			if s < best {
				clr = color.RGBA{255, 200, 0, 255}
			}
			g.r.DrawStar(screen, card.X+card.W/2+float64(s-2)*44, card.Y+112, 16, clr)
		}
	}
	g.drawTrain(screen, th, 640)
}

// drawTrain draws the station's train along the bottom: the engine, then
// one wagon per step the class has reached, coloured once earned.
func (g *Game) drawTrain(screen *ebiten.Image, th *engine.Theme, railY float64) {
	vector.StrokeLine(screen, 20, float32(railY+34), float32(sw-20), float32(railY+34), 4, color.RGBA{140, 120, 100, 255}, true)
	steps := g.save.stationSteps(g.station)
	n := float64(len(steps))
	const engineW, gap = 150.0, 8.0
	avail := sw - 60 - engineW
	w := math.Min(92, (avail-(n-1)*gap)/math.Max(n, 1))
	x := sw - 30 - engineW
	drawEngine(screen, x+engineW/2, railY, 1, th.PrimaryColor, th.AccentColor)
	for k := len(steps) - 1; k >= 0; k-- {
		x -= gap + w
		g.drawWagon(screen, engine.Button{X: x, Y: railY - 36, W: w, H: 58}, upperStep(glossa.Steps[steps[k]]), g.save.hasWagon(steps[k]), th)
	}
}

func (g *Game) drawWagon(screen *ebiten.Image, b engine.Button, label string, earned bool, th *engine.Theme) {
	fill, border, clr := white, greyInk, greyInk
	if earned {
		fill, border, clr = th.AccentColor, th.PrimaryColor, white
	}
	rect(screen, b, fill, border, 3)
	for _, wx := range []float64{b.X + b.W*0.25, b.X + b.W*0.75} {
		vector.DrawFilledCircle(screen, float32(wx), float32(b.Y+b.H+4), float32(math.Min(10, b.W/7)), color.RGBA{60, 60, 70, 255}, true)
	}
	size := "large"
	if b.W < 48 {
		size = "small"
	} else if b.W < 70 {
		size = "medium"
	}
	g.textMid(screen, label, b, size, clr)
}

// drawEngine draws the locomotive centred at cx, its wheels on y (scale 1
// is about 150 px wide), facing right.
func drawEngine(screen *ebiten.Image, cx, y, s float64, body, trim color.RGBA) {
	f := func(v float64) float32 { return float32(v) }
	x0 := cx - 75*s
	// boiler, cabin, roof, chimney
	vector.DrawFilledRect(screen, f(x0+40*s), f(y-40*s), f(100*s), f(50*s), body, true)
	vector.DrawFilledRect(screen, f(x0), f(y-80*s), f(50*s), f(90*s), body, true)
	vector.DrawFilledRect(screen, f(x0-6*s), f(y-88*s), f(62*s), f(10*s), trim, true)
	vector.DrawFilledRect(screen, f(x0+110*s), f(y-66*s), f(18*s), f(26*s), trim, true)
	vector.DrawFilledRect(screen, f(x0+10*s), f(y-68*s), f(30*s), f(24*s), color.RGBA{230, 245, 255, 255}, true)
	// front light
	vector.DrawFilledCircle(screen, f(x0+140*s), f(y-22*s), f(7*s), color.RGBA{255, 220, 90, 255}, true)
	for _, wx := range []float64{20, 62, 108} {
		vector.DrawFilledCircle(screen, f(x0+wx*s), f(y+14*s), f(15*s), color.RGBA{60, 60, 70, 255}, true)
		vector.DrawFilledCircle(screen, f(x0+wx*s), f(y+14*s), f(5*s), trim, true)
	}
}

// drawTicket draws a small ticket icon centred at (cx, cy).
func drawTicket(screen *ebiten.Image, cx, cy, s float64) {
	f := func(v float64) float32 { return float32(v) }
	vector.DrawFilledRect(screen, f(cx-18*s), f(cy-11*s), f(36*s), f(22*s), color.RGBA{250, 190, 60, 255}, true)
	vector.DrawFilledCircle(screen, f(cx-18*s), f(cy), f(5*s), color.RGBA{255, 246, 220, 255}, true)
	vector.DrawFilledCircle(screen, f(cx+18*s), f(cy), f(5*s), color.RGBA{255, 246, 220, 255}, true)
	vector.StrokeLine(screen, f(cx+6*s), f(cy-8*s), f(cx+6*s), f(cy+8*s), 2, color.RGBA{200, 120, 20, 255}, true)
}

// upperStep is a step as shown on a wagon: capital first letter (Α, Μπ).
func upperStep(step string) string {
	rs := []rune(step)
	return strings.ToUpper(string(rs[0])) + string(rs[1:])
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
	title, back, icon := glossa.Levels[g.level].Title, levelsButton(), "list"
	if g.xmas {
		title, icon, back.Label = th.Name, "back", "Τρένο"
		xmasart.DrawTree(screen, 75, 90, 106, g.xmasLit())
	}
	g.navButton(screen, back, icon, th.PrimaryColor)
	g.r.DrawText(screen, title, sw/2, 25, "large", th.PrimaryColor, text.AlignCenter)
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
		if g.xmas {
			g.drawOrnament(screen, b, fill, border)
		} else {
			rect(screen, b, fill, border, 4)
		}
		g.textMid(screen, l, b, "huge", clr)
	}
}

func (g *Game) drawWord(screen *ebiten.Image, th *engine.Theme) {
	// Picture card on the left.
	card := pictureCard()
	if g.q.Level.HasPicture() {
		rect(screen, card, white, th.PrimaryColor, 4)
	}
	if img := g.picture(g.q.Word); g.q.Level.HasPicture() && img != nil {
		op := &ebiten.DrawImageOptions{}
		s := 230 / float64(img.Bounds().Dx())
		op.GeoM.Scale(s, s)
		op.GeoM.Translate(card.X+20, card.Y+20)
		op.Filter = ebiten.FilterLinear
		screen.DrawImage(img, op)
	}

	if g.q.Level.WholeWords() {
		g.drawWholeWords(screen, th)
		return
	}

	// Letter slots on the right. «Πρώτο γράμμα» shows only the first slot,
	// so the rest of the word does not give the answer away.
	letters := g.q.Shown
	if g.q.Level == glossa.LevelFirstLetter {
		letters = letters[:1]
	}
	accent := g.q.Level == glossa.LevelAccent
	for i, l := range letters {
		b := letterSlot(i, len(letters))
		current := g.filled < len(g.blanks) && g.blanks[g.filled] == i
		border := th.PrimaryColor
		if current && !accent { // for the accent this would give the answer away
			border = th.AccentColor
		}
		if l == "" {
			rect(screen, b, color.RGBA{255, 255, 255, 200}, border, 4)
			if current {
				vector.StrokeLine(screen, float32(b.X+12), float32(b.Y+b.H-18), float32(b.X+b.W-12), float32(b.Y+b.H-18), 4, th.AccentColor, true)
			}
			continue
		}
		fill, clr := white, ink
		if accent {
			k := strconv.Itoa(i)
			switch {
			case g.filled > 0 && g.blanks[0] == i:
				fill, border, clr = paleGrn, green, green
			case g.disabled[k]:
				fill, border, clr = grey, greyInk, greyInk
				if k == g.wobbleKey && g.wobble > 0 {
					b.X += math.Sin(float64(g.wobble)) * 6
				}
			case hover(b):
				border = th.AccentColor
			}
		}
		rect(screen, b, fill, border, 2)
		size := "huge"
		if b.W < 64 {
			size = "title"
		}
		g.textMid(screen, l, b, size, clr) // slots are light in every world
	}
}

// drawWholeWords draws the article and word, or the sentence, as a row of
// words. Blanks all have the same width, so they give no clue.
func (g *Game) drawWholeWords(screen *ebiten.Image, th *engine.Theme) {
	const gap, h, blankW = 14.0, 90.0, 140.0
	areaX, areaW, y := 40.0, sw-80, 290.0
	if g.q.Level.HasPicture() {
		areaX, areaW = 400, sw-440
	}
	width := func(s string) float64 {
		if s == "" {
			return blankW
		}
		return g.r.TextWidth(s, "title") + 32
	}
	total := -gap
	for _, s := range g.q.Shown {
		total += width(s) + gap
	}
	x := areaX + (areaW-total)/2
	for i, s := range g.q.Shown {
		b := engine.Button{X: x, Y: y, W: width(s), H: h}
		x += b.W + gap
		if s != "" {
			rect(screen, b, white, th.PrimaryColor, 2)
			g.textMid(screen, s, b, "title", ink)
			continue
		}
		border := th.PrimaryColor
		if g.filled < len(g.blanks) && g.blanks[g.filled] == i {
			border = th.AccentColor
			vector.StrokeLine(screen, float32(b.X+14), float32(b.Y+h-16), float32(b.X+b.W-14), float32(b.Y+h-16), 4, border, true)
		}
		rect(screen, b, color.RGBA{255, 255, 255, 120}, border, 4)
	}
}

func (g *Game) drawKeys(screen *ebiten.Image, th *engine.Theme) {
	for i, k := range g.q.Keys {
		if g.placed(k) {
			continue
		}
		b := g.keyRect(i)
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
	g.r.DrawText(screen, fmt.Sprintf("Αστέρια: %d/%d", stars, len(g.grades)), sw/2, card.Y+200, "large", ink, text.AlignCenter)
	drawTicket(screen, sw/2-150, card.Y+262, 1.1)
	g.r.DrawText(screen, fmt.Sprintf("+%d εισιτήρια   Σύνολο: %d", g.lastTickets, g.save.Tickets), sw/2+15, card.Y+248, "medium", color.RGBA{150, 90, 10, 255}, text.AlignCenter)
	var lines []string
	if len(g.newWagons) > 0 {
		var ws []string
		for _, w := range g.newWagons {
			ws = append(ws, upperStep(w))
		}
		lines = append(lines, "Νέο βαγόνι: "+strings.Join(ws, ", ")+"!")
	}
	if g.reviewOpened {
		lines = append(lines, "Άνοιξε ο σταθμός «Η Γιορτή»!")
	}
	switch {
	case g.justUnlocked:
		lines = append(lines, "Άνοιξε το επόμενο επίπεδο!")
	case stars < LevelPassStars && g.level+1 < glossa.NumLevels && !g.save.levelUnlocked(g.station, g.level+1):
		lines = append(lines, fmt.Sprintf("Μάζεψε %d αστέρια για το επόμενο επίπεδο.", LevelPassStars))
	}
	for k, l := range lines {
		if k > 1 {
			break
		}
		clr, size := green, "medium"
		if strings.HasPrefix(l, "Μάζεψε") {
			clr = soft
		}
		g.r.DrawText(screen, l, sw/2, card.Y+290+float64(k)*36, size, clr, text.AlignCenter)
	}
	replay, levels, next := doneButtons()
	for _, b := range []engine.Button{replay, levels, next} {
		fill, clr := th.PrimaryColor, white
		if b == next && g.level+1 < glossa.NumLevels && !g.save.levelUnlocked(g.station, g.level+1) {
			fill, clr = grey, greyInk
		}
		rect(screen, b, fill, th.PrimaryColor, 0)
		if hover(b) {
			// A light tint. color.RGBA is premultiplied: 255s here would be solid
			// white and hide the label.
			rect(screen, b, color.RGBA{40, 40, 40, 40}, th.AccentColor, 3)
		}
		g.textMid(screen, b.Label, b, "medium", clr)
	}
}

// voiceButton is the speaker on/off toggle for a screen.
func voiceButton(st state) engine.Button {
	switch st {
	case stateStations, stateLevels:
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
