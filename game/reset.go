package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Progress reset, from the parent/teacher view. It takes two steps (pick the
// subject, then hold a button for 2 seconds) so a child tapping around
// cannot wipe it by accident.

// ProgressReset is one subject whose progress the parent view can wipe.
type ProgressReset struct {
	Subject string // shown on the button, e.g. «Γλώσσα»
	Wipes   string // what is lost, shown before confirming
	Keeps   string // what stays, shown before confirming
	Reset   func()
}

// Math reset texts.
const (
	mathResetWipes = "Αστέρια, διαμάντια, κόσμοι, επίπεδα και στατιστικά."
	mathResetKeeps = "Η ρύθμιση της φωνής."
)

// resetMathSave returns a fresh save that keeps only the settings.
func resetMathSave(old SaveData) SaveData {
	s := DefaultSaveData()
	s.VoiceOff = old.VoiceOff
	return s
}

// ResetProgress wipes the math progress on this device (see resetMathSave).
func (g *Game) ResetProgress() {
	g.saveData = resetMathSave(g.saveData)
	g.unit = UnitNumbers10
	g.mode = ModeCount
	g.theme = Themes[ThemeForest]
	g.justUnlocked, g.justUnlockedLevel = nil, false
	SaveGame(g.saveData)
}

// resets is what the parent view can reset: maths, then any subject the
// app added (OtherResets), so the math package never touches their saves.
func (g *Game) resets() []ProgressReset {
	own := ProgressReset{Subject: "Μαθηματικά", Wipes: mathResetWipes, Keeps: mathResetKeeps, Reset: g.ResetProgress}
	return append([]ProgressReset{own}, g.OtherResets...)
}

const (
	resetClosed = iota
	resetPick
	resetConfirm
)

var (
	parentResetBtn = Button{X: 1056, Y: 682, W: 200, H: 32, Label: "Μηδενισμός προόδου"}
	resetPanel     = Button{X: 240, Y: 150, W: 800, H: 420}
	resetCancelBtn = Button{X: 540, Y: 500, W: 200, H: 48, Label: "Άκυρο"}
	resetHoldBtn   = Button{X: 390, Y: 410, W: 500, H: 60, Label: "Κρατήστε πατημένο για μηδενισμό"}
	dangerColor    = color.RGBA{185, 40, 30, 255}
)

func resetSubjectBtn(i, n int) Button {
	w, gap := 300.0, 30.0
	x0 := resetPanel.X + (resetPanel.W-(float64(n)*w+float64(n-1)*gap))/2
	return Button{X: x0 + float64(i)*(w+gap), Y: 320, W: w, H: 90}
}

// updateReset runs while the parent view is open. It returns true when it
// used the input (the reset dialog is open or was just opened).
func (g *Game) updateReset(mx, my float64, clicked bool) bool {
	if g.resetMsgTimer > 0 {
		g.resetMsgTimer--
	}
	if g.resetStep == resetClosed {
		if clicked && parentResetBtn.Contains(mx, my) {
			g.audio.PlayClick()
			g.resetStep = resetPick
			return true
		}
		return false
	}
	if (clicked && (resetCancelBtn.Contains(mx, my) || !resetPanel.Contains(mx, my))) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.audio.PlayClick()
		g.resetStep, g.resetHold = resetClosed, 0
		return true
	}
	rs := g.resets()
	switch g.resetStep {
	case resetPick:
		if clicked {
			for i := range rs {
				if resetSubjectBtn(i, len(rs)).Contains(mx, my) {
					g.audio.PlayClick()
					g.resetIdx, g.resetStep = i, resetConfirm
				}
			}
		}
	case resetConfirm:
		if !pointerHeldIn(resetHoldBtn) {
			g.resetHold = 0
			return true
		}
		g.resetHold++
		if g.resetHold >= ParentHoldFrames {
			r := rs[g.resetIdx]
			r.Reset()
			g.audio.PlayClick()
			g.resetStep, g.resetHold = resetClosed, 0
			g.resetMsg = "Η πρόοδος στο μάθημα «" + r.Subject + "» μηδενίστηκε."
			g.resetMsgTimer = 300
		}
	}
	return true
}

func (g *Game) drawResetButton(screen *ebiten.Image) {
	b := parentResetBtn
	vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), color.RGBA{255, 255, 255, 255}, true)
	vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), 2, dangerColor, true)
	g.renderer.DrawText(screen, b.Label, b.X+b.W/2, b.Y+6, "small", dangerColor, text.AlignCenter)
}

func (g *Game) drawResetDialog(screen *ebiten.Image) {
	if g.resetMsgTimer > 0 && g.resetStep == resetClosed {
		w := g.renderer.TextWidth(g.resetMsg, "medium") + 40
		x := (ScreenWidth - w) / 2
		vector.DrawFilledRect(screen, float32(x), 600, float32(w), 44, color.RGBA{214, 240, 228, 255}, true)
		vector.StrokeRect(screen, float32(x), 600, float32(w), 44, 2, color.RGBA{40, 150, 100, 255}, true)
		g.renderer.DrawText(screen, g.resetMsg, ScreenWidth/2, 608, "medium", color.RGBA{20, 100, 60, 255}, text.AlignCenter)
	}
	if g.resetStep == resetClosed {
		return
	}
	vector.DrawFilledRect(screen, 0, 0, ScreenWidth, ScreenHeight, color.RGBA{0, 0, 0, 120}, true)
	p := resetPanel
	vector.DrawFilledRect(screen, float32(p.X), float32(p.Y), float32(p.W), float32(p.H), color.RGBA{255, 255, 255, 255}, true)
	vector.StrokeRect(screen, float32(p.X), float32(p.Y), float32(p.W), float32(p.H), 3, dangerColor, true)
	cx := p.X + p.W/2
	rs := g.resets()

	switch g.resetStep {
	case resetPick:
		g.renderer.DrawText(screen, "Μηδενισμός προόδου", cx, p.Y+28, "large", dangerColor, text.AlignCenter)
		g.renderer.DrawText(screen, "Ποιο μάθημα να ξεκινήσει από την αρχή;", cx, p.Y+90, "medium", inkColor, text.AlignCenter)
		mx, my := ebiten.CursorPosition()
		for i, r := range rs {
			b := resetSubjectBtn(i, len(rs))
			thick := float32(3)
			if b.Contains(float64(mx), float64(my)) {
				thick = 5
			}
			vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), color.RGBA{255, 255, 255, 255}, true)
			vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), thick, navyColor, true)
			g.renderer.DrawText(screen, r.Subject, b.X+b.W/2, b.Y+b.H/2-18, "large", navyColor, text.AlignCenter)
		}
	case resetConfirm:
		r := rs[g.resetIdx]
		g.renderer.DrawText(screen, "Μηδενισμός: "+r.Subject, cx, p.Y+28, "large", dangerColor, text.AlignCenter)
		g.renderer.DrawText(screen, "Σβήνονται: "+r.Wipes, cx, p.Y+100, "medium", inkColor, text.AlignCenter)
		g.renderer.DrawText(screen, "Μένουν: "+r.Keeps, cx, p.Y+142, "medium", inkColor, text.AlignCenter)
		g.renderer.DrawText(screen, "Δεν μπορεί να αναιρεθεί.", cx, p.Y+184, "medium", dangerColor, text.AlignCenter)
		b := resetHoldBtn
		vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), color.RGBA{255, 235, 232, 255}, true)
		if g.resetHold > 0 {
			fill := float32(b.W) * float32(g.resetHold) / ParentHoldFrames
			vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), fill, float32(b.H), color.RGBA{240, 160, 150, 255}, true)
		}
		vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), 3, dangerColor, true)
		g.renderer.DrawText(screen, b.Label+" (2 δευτ.)", b.X+b.W/2, b.Y+b.H/2-14, "medium", dangerColor, text.AlignCenter)
	}

	b := resetCancelBtn
	vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), color.RGBA{255, 255, 255, 255}, true)
	vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), 3, navyColor, true)
	g.renderer.DrawText(screen, b.Label, b.X+b.W/2, b.Y+12, "medium", navyColor, text.AlignCenter)
}
