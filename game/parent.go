package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The parent/teacher view shows which facts a child gets wrong, from data
// kept only on this device. It sits behind a press-and-hold button so a
// child does not open it by accident.

// ParentHoldFrames is how long the grown-ups button must be held (60 per second).
const ParentHoldFrames = 120

var (
	parentGateBtn = Button{X: 24, Y: 668, W: 150, H: 40, Label: "Για γονείς"}
	parentBackBtn = Button{X: 24, Y: 18, W: 130, H: 48, Label: "Πίσω"}
	parentTabBtns = []Button{
		{X: 890, Y: 18, W: 118, H: 44, Label: "Ενότητα 1", Tag: int(UnitNumbers10)},
		{X: 1014, Y: 18, W: 118, H: 44, Label: "Ενότητα 2", Tag: int(UnitOperations10)},
		{X: 1138, Y: 18, W: 118, H: 44, Label: "Ενότητα 3", Tag: int(UnitPractice10)},
	}

	inkColor   = color.RGBA{40, 45, 70, 255}
	mutedColor = color.RGBA{120, 125, 140, 255}
	navyColor  = color.RGBA{30, 70, 150, 255}
)

// Cell colours by mastery: background, border, and a darker text colour that
// stays readable on the background (WCAG AA 4.5:1, checked in stats_test.go).
// The fraction printed in every cell carries the same information, so the view
// does not depend on telling colours apart.
func masteryColors(m Mastery) (bg, border color.RGBA) {
	bg, border, _ = masteryPalette(m)
	return bg, border
}

func masteryPalette(m Mastery) (bg, border, ink color.RGBA) {
	switch m {
	case MasterySecure:
		return color.RGBA{214, 240, 228, 255}, color.RGBA{40, 150, 100, 255}, color.RGBA{20, 100, 60, 255}
	case MasteryAlmost:
		return color.RGBA{255, 240, 200, 255}, color.RGBA{215, 150, 20, 255}, color.RGBA{125, 75, 0, 255}
	case MasteryStruggling:
		return color.RGBA{255, 222, 215, 255}, color.RGBA{205, 70, 50, 255}, color.RGBA{160, 35, 20, 255}
	}
	return color.RGBA{244, 244, 247, 255}, color.RGBA{215, 215, 222, 255}, color.RGBA{95, 100, 115, 255}
}

// pointerHeldIn reports whether a mouse button or a finger is held down inside b.
func pointerHeldIn(b Button) bool {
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

// updateParentGate runs on the world screen. It returns true when it opened the view.
func (g *Game) updateParentGate(mx, my float64, clicked bool) bool {
	if pointerHeldIn(parentGateBtn) {
		g.parentHold++
		if g.parentHold >= ParentHoldFrames {
			g.parentHold = 0
			g.lockHintTimer = 0
			g.audio.PlayClick()
			g.parentUnit = g.unit
			if u := Units[g.unit]; u.Review {
				g.parentUnit = u.Focus // review answers count in the lesson units
			}
			g.resetStep, g.resetMsgTimer = resetClosed, 0
			g.state = StateParent
			return true
		}
		return false
	}
	if g.parentHold > 0 && g.parentHold < ParentHoldFrames {
		g.lockHintTimer = 180
		g.lockHintMsg = "Για γονείς και δασκάλους: κρατήστε το κουμπί πατημένο 2 δευτερόλεπτα."
	}
	g.parentHold = 0
	return false
}

func (g *Game) updateParent(mx, my float64, clicked bool) {
	if g.updateReset(mx, my, clicked) {
		return
	}
	if (clicked && parentBackBtn.Contains(mx, my)) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.audio.PlayClick()
		g.state = StateThemeSelect
		return
	}
	if clicked {
		for _, b := range parentTabBtns {
			if b.Contains(mx, my) {
				g.audio.PlayClick()
				g.parentUnit = UnitID(b.Tag)
				return
			}
		}
	}
}

// parentKinds is the fact kinds shown on the open unit's page.
func (g *Game) parentKinds() []string {
	switch g.parentUnit {
	case UnitOperations10:
		return Unit2Kinds
	case UnitPractice10:
		return Unit3Kinds
	}
	return Unit1Kinds
}

func (g *Game) drawParentGate(screen *ebiten.Image) {
	b := parentGateBtn
	vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), color.RGBA{255, 255, 255, 255}, true)
	if g.parentHold > 0 {
		fill := float32(b.W) * float32(g.parentHold) / ParentHoldFrames
		vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), fill, float32(b.H), color.RGBA{200, 220, 245, 255}, true)
	}
	vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), 2, color.RGBA{150, 160, 185, 255}, true)
	g.renderer.DrawText(screen, b.Label, b.X+b.W/2, b.Y+10, "small", mutedColor, text.AlignCenter)
}

func (g *Game) drawParent(screen *ebiten.Image) {
	screen.Fill(color.RGBA{250, 250, 252, 255})

	// Back button
	mx, my := ebiten.CursorPosition()
	border := navyColor
	thick := float32(3)
	if parentBackBtn.Contains(float64(mx), float64(my)) {
		thick = 5
	}
	b := parentBackBtn
	vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), color.RGBA{255, 255, 255, 255}, true)
	vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), thick, border, true)
	g.renderer.DrawText(screen, b.Label, b.X+b.W/2, b.Y+12, "medium", border, text.AlignCenter)

	g.renderer.DrawText(screen, "Για γονείς & δασκάλους", ScreenWidth/2, 22, "title", navyColor, text.AlignCenter)
	g.renderer.DrawText(screen, "Πόσο συχνά απαντά σωστά με την 1η προσπάθεια (τελευταίες 5 φορές ανά ερώτηση)", ScreenWidth/2, 74, "small", mutedColor, text.AlignCenter)

	for _, tb := range parentTabBtns {
		bg, fg := color.RGBA{255, 255, 255, 255}, navyColor
		if UnitID(tb.Tag) == g.parentUnit {
			bg, fg = navyColor, color.RGBA{255, 255, 255, 255}
		}
		vector.DrawFilledRect(screen, float32(tb.X), float32(tb.Y), float32(tb.W), float32(tb.H), bg, true)
		vector.StrokeRect(screen, float32(tb.X), float32(tb.Y), float32(tb.W), float32(tb.H), 2, navyColor, true)
		g.renderer.DrawText(screen, tb.Label, tb.X+tb.W/2, tb.Y+12, "small", fg, text.AlignCenter)
	}

	switch {
	case !g.saveData.HasFacts(g.parentKinds()...):
		g.drawParentEmpty(screen)
	case g.parentUnit == UnitOperations10:
		g.drawOperationsPage(screen)
	case g.parentUnit == UnitPractice10:
		g.drawPracticePage(screen)
	default:
		g.drawBondGrid(screen, 40, 112)
		g.drawRightColumn(screen, 800, 112)
	}

	g.drawLegend(screen, 40, 650)
	g.renderer.DrawText(screen, "Τα στοιχεία μένουν μόνο σε αυτή τη συσκευή. Δεν στέλνονται πουθενά.", ScreenWidth/2, 690, "small", mutedColor, text.AlignCenter)
	g.drawResetButton(screen)
	g.drawResetDialog(screen)
}

func (g *Game) drawParentEmpty(screen *ebiten.Image) {
	u := Units[g.parentUnit]
	g.renderer.DrawText(screen, fmt.Sprintf("Ενότητα %d: %s", int(u.ID)+1, u.Title), ScreenWidth/2, 170, "large", navyColor, text.AlignCenter)
	g.renderer.DrawText(screen, "Δεν υπάρχουν ακόμη στοιχεία ανά ερώτηση.", ScreenWidth/2, 230, "large", inkColor, text.AlignCenter)
	g.renderer.DrawText(screen, "Ο πίνακας γεμίζει μόλις το παιδί παίξει έναν γύρο σε ένα επίπεδο αυτής της ενότητας.", ScreenWidth/2, 275, "medium", mutedColor, text.AlignCenter)

	// What older saves do have: the best stars per level
	y := 350.0
	g.renderer.DrawText(screen, "Καλύτερα αστέρια ανά επίπεδο:", ScreenWidth/2, y, "medium", inkColor, text.AlignCenter)
	for i, lv := range u.Levels {
		row := y + 44 + float64(i)*36
		g.renderer.DrawText(screen, lv.Title, 400, row, "small", inkColor, text.AlignStart)
		best := g.saveData.LevelHighScores[int(lv.Mode)]
		g.renderer.DrawText(screen, fmt.Sprintf("%d/5", best), 880, row, "small", inkColor, text.AlignEnd)
	}
}

// drawCell draws one fact box: a label and "right first time / answered".
// When both do not fit on one line, the fraction goes under the label.
func (g *Game) drawCell(screen *ebiten.Image, x, y, w, h float64, label string, t Tally) {
	bg, border, ink := masteryPalette(t.Mastery())
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), bg, true)
	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 2, border, true)
	if t.RecentSeen == 0 {
		g.renderer.DrawText(screen, label, x+w/2, y+h/2-10, "small", ink, text.AlignCenter)
		return
	}
	frac := fmt.Sprintf("%d/%d", t.RecentGold, t.RecentSeen)
	if g.renderer.TextWidth(label, "small")+g.renderer.TextWidth(frac, "small")+16 <= w {
		g.renderer.DrawText(screen, label, x+6, y+h/2-10, "small", inkColor, text.AlignStart)
		g.renderer.DrawText(screen, frac, x+w-5, y+h/2-10, "small", ink, text.AlignEnd)
		return
	}
	g.renderer.DrawText(screen, label, x+5, y, "small", inkColor, text.AlignStart)
	g.renderer.DrawText(screen, frac, x+w-5, y+h-20, "small", ink, text.AlignEnd)
}

// drawBondGrid: one row per whole (2..10), one cell per split, both orders merged.
func (g *Game) drawBondGrid(screen *ebiten.Image, x, y float64) {
	g.renderer.DrawText(screen, "Ζευγαράκια (ανάλυση αριθμών)", x, y, "medium", navyColor, text.AlignStart)
	g.renderer.DrawText(screen, "Επίπεδα 2, 3 και 4", x+330, y+4, "small", mutedColor, text.AlignStart)

	cellW, cellH, gap, labelW := 96.0, 38.0, 6.0, 92.0
	top := y + 40
	row := func(i int) float64 { return top + float64(i)*(cellH+6) }

	for total := 2; total <= 10; total++ {
		ry := row(total - 2)
		g.renderer.DrawText(screen, fmt.Sprintf("Το %d", total), x, ry+cellH/2-10, "small", inkColor, text.AlignStart)
		for small := 0; small <= total/2; small++ {
			cx := x + labelW + float64(small)*(cellW+gap)
			g.drawCell(screen, cx, ry, cellW, cellH, fmt.Sprintf("%d+%d", small, total-small), g.saveData.BondTally(total, small))
		}
	}

	ry := row(9) + 6
	g.renderer.DrawText(screen, "Κουτί 10", x, ry+cellH/2-10, "small", inkColor, text.AlignStart)
	for small := 0; small <= 5; small++ {
		cx := x + labelW + float64(small)*(cellW+gap)
		g.drawCell(screen, cx, ry, cellW, cellH, fmt.Sprintf("%d+%d", small, 10-small), g.saveData.TenFrameTally(small))
	}
}

func (g *Game) drawRightColumn(screen *ebiten.Image, x, y float64) {
	s := g.saveData

	// Counting 1..10
	g.renderer.DrawText(screen, "Μέτρηση", x, y, "medium", navyColor, text.AlignStart)
	g.renderer.DrawText(screen, "Επίπεδο 1", x+110, y+4, "small", mutedColor, text.AlignStart)
	cellW, cellH, gap := 80.0, 38.0, 8.0
	for n := 1; n <= 10; n++ {
		col, r := (n-1)%5, (n-1)/5
		g.drawCell(screen, x+float64(col)*(cellW+gap), y+40+float64(r)*(cellH+6), cellW, cellH, fmt.Sprintf("%d", n), s.CountTally(n))
	}

	// Comparison
	cy := y + 140
	g.renderer.DrawText(screen, "Σύγκριση", x, cy, "medium", navyColor, text.AlignStart)
	g.renderer.DrawText(screen, "Επίπεδο 5", x+115, cy+4, "small", mutedColor, text.AlignStart)
	w := 2*cellW + gap
	g.drawCell(screen, x, cy+40, 2*w+gap, cellH, "«Ποιος είναι μεγαλύτερος;»", s.CompareTally("more", 0))
	g.drawCell(screen, x, cy+84, 2*w+gap, cellH, "«Ποιος είναι μικρότερος;»", s.CompareTally("less", 0))
	g.drawCell(screen, x, cy+128, 2*w+gap, cellH, "Κοντινοί αριθμοί (διαφορά 1-2)", s.CompareTally("", 2))

	// What to practise
	py := cy + 196
	g.renderer.DrawText(screen, "Να εξασκηθεί σε:", x, py, "medium", navyColor, text.AlignStart)
	weak := s.WeakestFacts(3, Unit1Kinds...)
	if len(weak) == 0 {
		g.drawNoWeakFacts(screen, x, py+38)
		return
	}
	for i, wk := range weak {
		g.drawWeakFact(screen, x, py+36+float64(i)*46, wk)
	}
}

func (g *Game) drawNoWeakFacts(screen *ebiten.Image, x, y float64) {
	g.renderer.DrawText(screen, "Τίποτα ακόμη: χρειάζονται τουλάχιστον", x, y, "small", mutedColor, text.AlignStart)
	g.renderer.DrawText(screen, "2 απαντήσεις στην ίδια ερώτηση.", x, y+22, "small", mutedColor, text.AlignStart)
}

// drawWeakFact draws one "practise this" line: the question, then how it went.
func (g *Game) drawWeakFact(screen *ebiten.Image, x, y float64, wk Weak) {
	_, border := masteryColors(wk.Tally.Mastery())
	vector.DrawFilledCircle(screen, float32(x+7), float32(y+10), 6, border, true)
	g.renderer.DrawText(screen, wk.Label, x+22, y, "small", inkColor, text.AlignStart)
	detail := fmt.Sprintf("σωστό με την 1η: %d από %d", wk.Tally.RecentGold, wk.Tally.RecentSeen)
	if n, ok := wk.Tally.TopWrongAnswer(); ok {
		wrong := fmt.Sprintf("%d", n)
		if keyIsKind(wk.Key, []string{"sym"}) {
			wrong = symbolText[n]
		}
		detail += " · συχνά απαντά " + wrong
	}
	g.renderer.DrawText(screen, detail, x+22, y+20, "small", mutedColor, text.AlignStart)
}

// drawOperationsPage is unit 2: an addition grid and a subtraction grid with
// the same shape (one row per whole, one cell per split), then what to practise.
func (g *Game) drawOperationsPage(screen *ebiten.Image) {
	s := g.saveData
	cellW, cellH, gap, labelW := 88.0, 34.0, 4.0, 70.0
	grid := func(x float64, title, sub, rowLabel string, cell func(total, small int) (string, Tally)) {
		g.renderer.DrawText(screen, title, x, 112, "medium", navyColor, text.AlignStart)
		g.renderer.DrawText(screen, sub, x, 140, "small", mutedColor, text.AlignStart)
		for total := 2; total <= 10; total++ {
			ry := 172 + float64(total-2)*(cellH+5)
			g.renderer.DrawText(screen, fmt.Sprintf(rowLabel, total), x, ry+cellH/2-10, "small", inkColor, text.AlignStart)
			for small := 0; small <= total/2; small++ {
				label, t := cell(total, small)
				g.drawCell(screen, x+labelW+float64(small)*(cellW+gap), ry, cellW, cellH, label, t)
			}
		}
	}
	grid(24, "Πρόσθεση", "3+4 μετράει μαζί με το 4+3", "= %d", func(total, small int) (string, Tally) {
		return fmt.Sprintf("%d+%d", small, total-small), s.AddTally(total, small)
	})
	grid(650, "Αφαίρεση", "-3/-4 στη σειρά του 7: το 7-3 μαζί με το 7-4", "Από %d", func(total, small int) (string, Tally) {
		return fmt.Sprintf("-%d/-%d", small, total-small), s.SubTally(total, small)
	})

	py := 532.0
	g.renderer.DrawText(screen, "Να εξασκηθεί σε:", 40, py, "medium", navyColor, text.AlignStart)
	weak := s.WeakestFacts(3, Unit2Kinds...)
	if len(weak) == 0 {
		g.drawNoWeakFacts(screen, 40, py+38)
		return
	}
	for i, wk := range weak {
		g.drawWeakFact(screen, 40+float64(i)*400, py+40, wk)
	}
}

// drawPracticePage is unit 3: symbols and neighbours. Its other levels repeat
// number bonds and additions, so they show on the pages of units 1 and 2.
func (g *Game) drawPracticePage(screen *ebiten.Image) {
	s := g.saveData
	const x, cellW, cellH, gap = 40.0, 100.0, 40.0, 8.0

	g.renderer.DrawText(screen, "Σύμβολα <, =, >", x, 120, "medium", navyColor, text.AlignStart)
	g.renderer.DrawText(screen, "Επίπεδο 1", x+190, 124, "small", mutedColor, text.AlignStart)
	for i, label := range []string{"Μικρότερο <", "Ίσο =", "Μεγαλύτερο >"} {
		g.drawCell(screen, x+float64(i)*(200+gap), 160, 200, cellH, label, s.SymbolTally(i))
	}

	g.renderer.DrawText(screen, "Γείτονες", x, 240, "medium", navyColor, text.AlignStart)
	g.renderer.DrawText(screen, "Επίπεδο 2", x+110, 244, "small", mutedColor, text.AlignStart)
	for row, dir := range []string{"before", "after"} {
		y := 280 + float64(row)*(cellH+gap)
		g.renderer.DrawText(screen, []string{"Πριν από το", "Μετά από το"}[row], x, y+cellH/2-10, "small", inkColor, text.AlignStart)
		for n := 1; n <= 9; n++ {
			g.drawCell(screen, x+115+float64(n-1)*(cellW+gap), y, cellW, cellH, fmt.Sprintf("%d", n), s.NeighbourTally(dir, n))
		}
	}

	g.renderer.DrawText(screen, "Το μανιτάρι (επίπεδο 3) μετράει στα ζευγαράκια της Ενότητας 1. Η κάθετη πρόσθεση και τα", x, 400, "small", mutedColor, text.AlignStart)
	g.renderer.DrawText(screen, "προβλήματα (επίπεδα 4 και 5) μετράνε στην πρόσθεση της Ενότητας 2.", x, 422, "small", mutedColor, text.AlignStart)

	g.renderer.DrawText(screen, "Να εξασκηθεί σε:", x, 480, "medium", navyColor, text.AlignStart)
	weak := s.WeakestFacts(3, Unit3Kinds...)
	if len(weak) == 0 {
		g.drawNoWeakFacts(screen, x, 518)
		return
	}
	for i, wk := range weak {
		g.drawWeakFact(screen, x+float64(i)*400, 520, wk)
	}
}

func (g *Game) drawLegend(screen *ebiten.Image, x, y float64) {
	items := []struct {
		m     Mastery
		label string
		w     float64
	}{
		{MasterySecure, "Σίγουρο (80% και πάνω)", 290},
		{MasteryAlmost, "Σχεδόν (50-79%)", 220},
		{MasteryStruggling, "Δυσκολεύεται (κάτω από 50%)", 340},
		{MasteryUnseen, "Δεν έχει παιχτεί ακόμη", 0},
	}
	cx := x
	for _, it := range items {
		bg, border := masteryColors(it.m)
		vector.DrawFilledRect(screen, float32(cx), float32(y), 22, 22, bg, true)
		vector.StrokeRect(screen, float32(cx), float32(y), 22, 22, 2, border, true)
		g.renderer.DrawText(screen, it.label, cx+30, y+1, "small", inkColor, text.AlignStart)
		cx += it.w
	}
}
