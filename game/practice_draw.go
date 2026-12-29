package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"school_games/engine"
	"school_games/xmasart"
)

// The Unit 3 levels draw on white panels with fixed colours, so they look
// the same and stay readable in every world, including dark Space.
var (
	panelInk    = color.RGBA{40, 45, 70, 255}
	panelGreen  = color.RGBA{30, 120, 70, 255}
	panelRed    = color.RGBA{190, 40, 50, 255}
	panelBrown  = color.RGBA{125, 80, 45, 255}
	panelWhite  = color.RGBA{255, 255, 255, 255}
	panelActive = color.RGBA{255, 240, 180, 255}
)

// symbolButtonRect is key i (<, =, >) of the symbol keypad.
func symbolButtonRect(i int) Button {
	w, gap := 150.0, 40.0
	x := (float64(ScreenWidth)-(3*w+2*gap))/2 + float64(i)*(w+gap)
	return Button{X: x, Y: 572, W: w, H: 86, Label: symbolText[i], Tag: i}
}

func answerButtons(mode GameMode, numbers []Button) []Button {
	if mode != ModeSymbols {
		return numbers
	}
	return []Button{symbolButtonRect(0), symbolButtonRect(1), symbolButtonRect(2)}
}

func drawPanel(screen *ebiten.Image, x, y, w, h float64, border color.RGBA) {
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), panelWhite, true)
	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 3, border, true)
}

// drawCircle is a white circle with a label. The active one waits for an answer.
func (g *Game) drawCircle(screen *ebiten.Image, cx, cy, r float64, label, size string, active bool) {
	bg, border, thick := panelWhite, panelGreen, float32(3)
	if active {
		bg, border, thick = panelActive, panelRed, 5
	}
	vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(r), bg, true)
	vector.StrokeCircle(screen, float32(cx), float32(cy), float32(r), thick, border, true)
	if label != "" {
		op := &text.DrawOptions{}
		op.GeoM.Translate(cx, cy)
		op.ColorScale.ScaleWithColor(panelInk)
		op.PrimaryAlign, op.SecondaryAlign = text.AlignCenter, text.AlignCenter
		g.renderer.DrawTextWith(screen, label, size, op)
	}
}

// drawStoryObject draws one thing from a picture story.
func drawStoryObject(screen *ebiten.Image, kind string, cx, cy, r float64) {
	x, y, s := float32(cx), float32(cy), float32(r)
	switch kind {
	case "balloon":
		vector.StrokeLine(screen, x, y+s*0.6, x+s*0.15, y+s*1.15, 2, panelInk, true)
		vector.DrawFilledCircle(screen, x, y-s*0.15, s*0.8, color.RGBA{60, 130, 210, 255}, true)
		vector.DrawFilledCircle(screen, x-s*0.28, y-s*0.4, s*0.16, color.RGBA{190, 220, 250, 255}, true)
	case "fish":
		orange := color.RGBA{240, 130, 30, 255}
		engine.FillPoly(screen, orange, cx+r*0.35, cy, cx+r, cy-r*0.55, cx+r, cy+r*0.55)
		vector.DrawFilledCircle(screen, x-s*0.1, y, s*0.65, orange, true)
		vector.DrawFilledCircle(screen, x-s*0.4, y-s*0.15, s*0.15, panelWhite, true)
		vector.DrawFilledCircle(screen, x-s*0.43, y-s*0.15, s*0.08, panelInk, true)
	default: // apple
		vector.StrokeLine(screen, x, y-s*0.5, x+s*0.12, y-s, 3, panelBrown, true)
		vector.DrawFilledCircle(screen, x-s*0.25, y+s*0.1, s*0.6, panelRed, true)
		vector.DrawFilledCircle(screen, x+s*0.25, y+s*0.1, s*0.6, panelRed, true)
		vector.DrawFilledCircle(screen, x+s*0.4, y-s*0.75, s*0.2, panelGreen, true)
	}
}

func (g *Game) drawPracticeQuestion(screen *ebiten.Image) {
	switch g.question.Mode {
	case ModeSymbols:
		g.drawSymbolQuestion(screen)
	case ModeNeighbours:
		g.drawNeighbours(screen)
	case ModeMushroom:
		g.drawMushroom(screen)
	case ModeColumn:
		g.drawColumnAddition(screen)
	case ModePictureStory:
		g.drawPictureStory(screen)
	}
}

// answered reports whether the whole question is done and is being celebrated.
func (g *Game) answered() bool { return g.successTimer > 0 }

// blankLabel is what blank i shows: the answer once found, "?" while it is asked.
func (g *Game) blankLabel(i int) (label string, active bool) {
	q := g.question
	switch {
	case i < q.Step || g.answered():
		return fmt.Sprintf("%d", q.Answers[i]), false
	case i == q.Step:
		return "?", true
	}
	return "", false
}

func (g *Game) resultLabel() string {
	if g.answered() {
		return fmt.Sprintf("%d", g.question.CorrectAnswer)
	}
	return "?"
}

func (g *Game) drawSymbolQuestion(screen *ebiten.Image) {
	q := g.question
	side := func(x float64, n int) {
		drawPanel(screen, x, 240, 300, 250, panelGreen)
		if !q.ShowItems {
			g.renderer.DrawText(screen, fmt.Sprintf("%d", n), x+150, 320, "huge", panelInk, text.AlignCenter)
			return
		}
		g.renderer.DrawText(screen, fmt.Sprintf("%d", n), x+150, 248, "huge", panelInk, text.AlignCenter)
		for k := 0; k < n; k++ {
			g.drawItem(screen, x+46+float64(k%5)*52, 375+float64(k/5)*62, 21, 0, false)
		}
	}
	side(250, q.CompareA)
	side(730, q.CompareB)
	if q.Xmas != nil {
		xmasart.Draw(screen, q.Xmas.Holder, 300, 292, 34)
		xmasart.Draw(screen, q.Xmas.Holder, 780, 292, 34)
	}
	label := "?"
	if g.answered() {
		label = symbolText[q.CorrectAnswer]
	}
	g.drawCircle(screen, ScreenWidth/2, 365, 54, label, "huge", !g.answered())
}

func (g *Game) drawNeighbours(screen *ebiten.Image) {
	q := g.question
	drawPanel(screen, 250, 232, 780, 270, panelGreen)
	for i, x := range []float64{440, 640, 840} {
		label, active := fmt.Sprintf("%d", q.PartA), false
		if i != 1 {
			label, active = g.blankLabel(i / 2)
		}
		g.drawCircle(screen, x, 340, 58, label, "huge", active)
	}
	if q.Xmas != nil {
		xmasart.Draw(screen, q.Xmas.Thing, 310, 300, 44)
		xmasart.Draw(screen, q.Xmas.Thing, 970, 300, 44)
	}
	if q.StepAttempts == 0 {
		return
	}
	// Help: a caterpillar with the whole row 0..10; numbers still to be found are left empty
	if q.Xmas != nil {
		vector.StrokeLine(screen, 262, 455, 1018, 455, 4, panelGreen, true) // the string of lamps
	} else {
		vector.StrokeLine(screen, 258+16, 432, 258+8, 416, 3, panelGreen, true)
		vector.StrokeLine(screen, 258+32, 430, 258+38, 414, 3, panelGreen, true)
		vector.DrawFilledCircle(screen, 283, 455, 27, panelGreen, true)
		vector.DrawFilledCircle(screen, 275, 449, 4, panelWhite, true)
		vector.DrawFilledCircle(screen, 291, 449, 4, panelWhite, true)
		vector.StrokeLine(screen, 275, 465, 291, 465, 3, panelWhite, true)
	}
	for n := 0; n <= 10; n++ {
		label, active := fmt.Sprintf("%d", n), false
		for i, a := range q.Answers {
			if a == n {
				label, active = g.blankLabel(i)
			}
		}
		g.drawCircle(screen, 337+float64(n)*64, 455, 27, label, "medium", active)
	}
}

// drawMushroom shows every way to split the number, a few of them with a
// blank. The cap has as many dots as the number.
func (g *Game) drawMushroom(screen *ebiten.Image) {
	q := g.question
	const cx, capBase, capR = 345.0, 385.0, 135.0
	vector.DrawFilledRect(screen, cx-42, capBase-4, 84, 130, color.RGBA{245, 228, 200, 255}, true)
	vector.StrokeRect(screen, cx-42, capBase-4, 84, 130, 3, panelBrown, true)
	pts := []float64{}
	for i := 0; i <= 32; i++ {
		a := math.Pi + math.Pi*float64(i)/32
		pts = append(pts, cx+capR*math.Cos(a), capBase+capR*math.Sin(a))
	}
	engine.FillPoly(screen, panelRed, pts...)
	for i := 0; i < q.TargetTotal; i++ {
		a := math.Pi + math.Pi*(float64(i)+0.5)/float64(q.TargetTotal)
		vector.DrawFilledCircle(screen, float32(cx+108*math.Cos(a)), float32(capBase+108*math.Sin(a)), 11, panelWhite, true)
	}
	g.drawCircle(screen, cx, capBase-42, 38, fmt.Sprintf("%d", q.TargetTotal), "title", false)

	drawPanel(screen, 500, 222, 620, 304, panelGreen)
	const perCol = 6
	for part := 0; part <= q.TargetTotal; part++ {
		x := 545 + float64(part/perCol)*305
		y := 250 + float64(part%perCol)*49.5
		label, active := fmt.Sprintf("%d", q.TargetTotal-part), false
		for i, p := range q.BlankRows {
			if p == part {
				label, active = g.blankLabel(i)
			}
		}
		g.drawCircle(screen, x+20, y, 19, fmt.Sprintf("%d", part), "medium", false)
		g.renderer.DrawText(screen, "και", x+92, y-15, "medium", panelInk, text.AlignCenter)
		g.drawCircle(screen, x+165, y, 19, label, "medium", active)
	}
}

func (g *Game) drawColumnAddition(screen *ebiten.Image) {
	q := g.question
	drawPanel(screen, 300, 226, 680, 300, panelGreen)
	for row, n := range []int{q.PartA, q.PartB} {
		for k := 0; k < n; k++ {
			x, y := 340+float64(k%5)*56, 262+float64(row)*100+float64(k/5)*48
			if t := q.Xmas; row == 1 && t != nil && t.Thing2 != "" {
				xmasart.Draw(screen, t.Thing2, x, y, 19)
				continue
			}
			g.drawItem(screen, x, y, 19, 0, false)
		}
	}
	const right = 850.0
	digit := func(s string, y float64) {
		g.renderer.DrawText(screen, s, right, y, "huge", panelInk, text.AlignEnd)
	}
	digit(fmt.Sprintf("%d", q.PartA), 222)
	digit(fmt.Sprintf("%d", q.PartB), 304)
	g.renderer.DrawText(screen, "+", 720, 304, "huge", panelRed, text.AlignCenter)
	vector.StrokeLine(screen, 690, 398, 880, 398, 5, panelInk, true)

	border, bg := panelRed, panelActive
	if g.answered() {
		border, bg = panelGreen, panelWhite
	}
	vector.DrawFilledRect(screen, 772, 412, 104, 98, bg, true)
	vector.StrokeRect(screen, 772, 412, 104, 98, 4, border, true)
	op := &text.DrawOptions{}
	op.GeoM.Translate(824, 461)
	op.ColorScale.ScaleWithColor(panelInk)
	op.PrimaryAlign, op.SecondaryAlign = text.AlignCenter, text.AlignCenter
	g.renderer.DrawTextWith(screen, g.resultLabel(), "huge", op)
}

func (g *Game) drawPictureStory(screen *ebiten.Image) {
	q := g.question
	group := func(x float64, items []CountItem) {
		drawPanel(screen, x, 232, 300, 190, panelGreen)
		for _, it := range items {
			if q.Xmas != nil {
				g.drawItem(screen, it.X, it.Y, it.Radius, 0, false)
				continue
			}
			drawStoryObject(screen, q.Object, it.X, it.Y, it.Radius)
		}
	}
	group(290, q.ItemsA)
	group(690, q.ItemsB)
	g.renderer.DrawText(screen, "+", ScreenWidth/2, 300, "title", g.theme.PrimaryColor, text.AlignCenter)
	eq := fmt.Sprintf("%d  +  %d  =  %s", q.PartA, q.PartB, g.resultLabel())
	g.renderer.DrawText(screen, eq, ScreenWidth/2, 455, "title", g.theme.PrimaryColor, text.AlignCenter)
}

// drawNumberWord shows the word to read. After a mistake it also shows that
// many things to count.
func (g *Game) drawNumberWord(screen *ebiten.Image) {
	q := g.question
	const x, y, w, h = 400.0, 235.0, 480.0, 260.0
	drawPanel(screen, x, y, w, h, panelGreen)
	wordY := y + 95
	if q.ShowItems {
		wordY = y + 25
		for k := 0; k < q.CorrectAnswer; k++ {
			g.drawItem(screen, x+w/2+float64(k%5-2)*62, y+140+float64(k/5)*66, 22, 0, false)
		}
	}
	label := q.Word
	if g.answered() {
		label = fmt.Sprintf("%s = %d", q.Word, q.CorrectAnswer)
	}
	g.renderer.DrawText(screen, label, x+w/2, wordY, "huge", panelInk, text.AlignCenter)
}
