package app

import (
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"school_games/engine"
)

// The «Σχετικά» screen is for adults: who made the game, a disclaimer and a
// link to the code. The README has the same text (a test checks it).
var aboutText = []string{
	"«Η Σχολική μου Τσάντα» φτιάχτηκε από τον Γιώργο Φραγκιαδάκη ως προσωπικό, μη εμπορικό έργο.",
	"Δεν είναι επίσημο εκπαιδευτικό υλικό και δεν συνδέεται με το Υπουργείο Παιδείας ή κάποιο σχολείο. Είναι για εξάσκηση και δεν αντικαθιστά τη δουλειά της τάξης.",
	"Μπορεί να υπάρχουν λάθη.",
	"Το παιχνίδι δεν συλλέγει προσωπικά δεδομένα. Η πρόοδος μένει μόνο σε αυτή τη συσκευή.",
}

const (
	aboutX, aboutY, aboutW, aboutH = 190.0, 110.0, 900.0, 570.0
	aboutPad                       = 50.0
	aboutLine, aboutGap            = 32.0, 18.0
)

var (
	aboutButton = engine.Button{X: 24, Y: 668, W: 112, H: 36, Label: "Σχετικά"}
	aboutBack   = engine.Button{X: 25, Y: 24, W: 135, H: 52, Label: "Αρχή"}
	codeLink    = engine.Link{
		URL:    "https://github.com/gfragi/math_game",
		Label:  "Κώδικας στο GitHub",
		Button: engine.Button{X: (float64(engine.ScreenWidth) - 340) / 2, Y: aboutY + aboutH - 90, W: 340, H: 56},
	}
)

// wrap breaks s into lines no wider than maxW.
func wrap(s string, maxW float64, width func(string) float64) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		next := strings.TrimSpace(line + " " + word)
		if line != "" && width(next) > maxW {
			lines = append(lines, line)
			next = word
		}
		line = next
	}
	return append(lines, line)
}

func (a *App) aboutLines() [][]string {
	var out [][]string
	for _, p := range aboutText {
		out = append(out, wrap(p, aboutW-2*aboutPad, func(s string) float64 { return a.r.TextWidth(s, "medium") }))
	}
	return out
}

func (a *App) updateAbout(x, y float64, clicked bool) {
	codeLink.Show()
	if !clicked {
		return
	}
	switch {
	case aboutBack.Contains(x, y):
		a.audio.PlayClick()
		a.about = false
		codeLink.Hide()
	case codeLink.Button.Contains(x, y):
		codeLink.Click()
	}
}

func (a *App) drawAbout(screen *ebiten.Image) {
	screen.Fill(color.RGBA{250, 247, 240, 255})
	navy, ink := color.RGBA{30, 70, 150, 255}, color.RGBA{45, 50, 70, 255}
	white := color.RGBA{255, 255, 255, 255}
	w := float64(engine.ScreenWidth)
	mx, my := ebiten.CursorPosition()

	a.r.DrawText(screen, "Σχετικά", w/2, 40, "title", navy, text.AlignCenter)

	b := aboutBack
	thick := float32(3)
	if b.Contains(float64(mx), float64(my)) {
		thick = 5
	}
	vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), white, true)
	vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), thick, navy, true)
	a.r.DrawHomeIcon(screen, b.X+24, b.Y+b.H/2, 12, navy)
	a.r.DrawText(screen, b.Label, b.X+b.W/2+14, b.Y+13, "medium", navy, text.AlignCenter)

	vector.DrawFilledRect(screen, aboutX, aboutY, aboutW, aboutH, white, true)
	vector.StrokeRect(screen, aboutX, aboutY, aboutW, aboutH, 3, color.RGBA{190, 200, 220, 255}, true)
	y := aboutY + 40
	for _, lines := range a.aboutLines() {
		for _, line := range lines {
			a.r.DrawText(screen, line, aboutX+aboutPad, y, "medium", ink, text.AlignStart)
			y += aboutLine
		}
		y += aboutGap
	}

	b = codeLink.Button
	vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), navy, true)
	a.r.DrawText(screen, codeLink.Label, b.X+b.W/2, b.Y+15, "medium", white, text.AlignCenter)
}

// drawAboutButton is small and grey, away from the subject cards: it is not
// for the child.
func (a *App) drawAboutButton(screen *ebiten.Image) {
	b := aboutButton
	grey := color.RGBA{110, 115, 130, 255}
	vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), 1, color.RGBA{190, 190, 200, 255}, true)
	a.r.DrawText(screen, b.Label, b.X+b.W/2, b.Y+8, "small", grey, text.AlignCenter)
}
