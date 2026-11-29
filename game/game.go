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
)

const (
	ScreenWidth   = 1280
	ScreenHeight  = 720
	RoundsPerGame = 5
)

type Button struct {
	X, Y, W, H float64
	Label      string
	Tag        int
}

func (b *Button) Contains(px, py float64) bool {
	return px >= b.X && px <= b.X+b.W && py >= b.Y && py <= b.Y+b.H
}

type Game struct {
	state            GameState
	theme            *Theme
	mode             GameMode
	currentRound     int
	starGrades       [RoundsPerGame]int
	totalGoldStars   int
	totalSilverStars int
	question         Question
	nextCountOrder   int

	renderer *Renderer
	audio    *AudioManager

	// Persistence / Save data
	saveData           SaveData
	justUnlockedBakery bool
	lockHintTimer      int
	lockHintMsg        string

	// Timers
	wobbleTimer  int
	wobbleBtnIdx int
	successTimer int

	// Particles
	particles []Particle

	// Navigation buttons
	btnHome    Button
	btnTheme   Button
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

	g := &Game{
		state:        StateThemeSelect,
		theme:        Themes[ThemeForest],
		mode:         ModeCount,
		renderer:     rnd,
		audio:        snd,
		saveData:     save,
		wobbleBtnIdx: -1,
		btnHome:      Button{X: 25, Y: 18, W: 135, H: 48, Label: "Επίπεδα"},
		btnTheme:     Button{X: 175, Y: 18, W: 130, H: 48, Label: "Κόσμοι"},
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

func (g *Game) isThemeUnlocked(th *Theme) bool {
	if th.RequiredStars == 0 {
		return true
	}
	return g.saveData.BakeryUnlocked || g.saveData.TotalStars >= th.RequiredStars
}

func (g *Game) StartRound(mode GameMode) {
	g.mode = mode
	g.currentRound = 0
	g.starGrades = [RoundsPerGame]int{}
	g.totalGoldStars = 0
	g.totalSilverStars = 0
	g.justUnlockedBakery = false
	g.loadQuestion()
	g.state = StatePlaying
}

func (g *Game) loadQuestion() {
	g.question = GenerateQuestion(g.mode, g.currentRound, g.theme)
	g.nextCountOrder = 1
	g.wobbleTimer = 0
	g.wobbleBtnIdx = -1
}

func (g *Game) onRoundComplete() {
	roundStars := g.totalGoldStars + g.totalSilverStars
	if roundStars > g.saveData.LevelHighScores[int(g.mode)] {
		g.saveData.LevelHighScores[int(g.mode)] = roundStars
	}

	total := 0
	for _, s := range g.saveData.LevelHighScores {
		total += s
	}
	g.saveData.TotalStars = total

	if g.saveData.TotalStars >= 10 && !g.saveData.BakeryUnlocked {
		g.saveData.BakeryUnlocked = true
		g.justUnlockedBakery = true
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
			if g.currentRound >= RoundsPerGame {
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

	if clicked && g.state != StateThemeSelect {
		if g.btnHome.Contains(fmx, fmy) {
			g.audio.PlayClick()
			g.state = StateLevelSelect
			return nil
		}
		if g.btnTheme.Contains(fmx, fmy) {
			g.audio.PlayClick()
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
	case StateRoundSuccess:
		g.updateRoundSuccess(fmx, fmy, clicked)
	}

	return nil
}

func (g *Game) updateThemeSelect(mx, my float64, clicked bool) {
	themeIDs := []ThemeID{ThemeForest, ThemeSpace, ThemeBakery}
	cardW := 340.0
	cardH := 370.0
	gap := 36.0
	startX := (float64(ScreenWidth) - (3*cardW + 2*gap)) / 2.0
	startY := 205.0

	for i, id := range themeIDs {
		th := Themes[id]
		bx := startX + float64(i)*(cardW+gap)
		by := startY
		btn := Button{X: bx, Y: by, W: cardW, H: cardH}

		if btn.Contains(mx, my) && clicked {
			if !g.isThemeUnlocked(th) {
				g.audio.PlayWrong()
				needed := th.RequiredStars - g.saveData.TotalStars
				g.lockHintTimer = 180
				g.lockHintMsg = fmt.Sprintf("Χρειάζεσαι ακόμα %d αστέρια για να ξεκλειδώσεις το Ζαχαροπλαστείο!", needed)
				return
			}

			g.audio.PlayClick()
			g.theme = th
			g.state = StateLevelSelect
			return
		}
	}
}

func (g *Game) updateLevelSelect(mx, my float64, clicked bool) {
	modes := []struct {
		mode  GameMode
		title string
		desc  string
	}{
		{ModeCount, "1. Μέτρησε ως το 10!", "Μαθαίνουμε να μετράμε αντικείμενα (1 ως 10)"},
		{ModeBondsSmall, "2. Ζευγαράκια ως το 5", "Ανάλυση των μικρών αριθμών (2, 3, 4, 5 & το 0)"},
		{ModeBondsAll, "3. Ζευγαράκια 6 ως 10", "Ανάλυση όλων των αριθμών (6, 7, 8, 9, 10 & το 0)"},
		{ModeFillTen, "4. Συμπλήρωσε το 10", "Πόσα λείπουν για να γεμίσει το κουτί των 10;"},
		{ModeCompare, "5. Περισσότερα ή Λιγότερα;", "Συγκρίνουμε ποσότητες & αριθμούς (0 ως 10)"},
	}

	cardW := 620.0
	cardH := 78.0
	gap := 14.0
	startX := (float64(ScreenWidth) - cardW) / 2.0
	startY := 155.0

	for i, m := range modes {
		by := startY + float64(i)*(cardH+gap)
		btn := Button{X: startX, Y: by, W: cardW, H: cardH}
		if btn.Contains(mx, my) && clicked {
			g.audio.PlayClick()
			g.StartRound(m.mode)
			return
		}
	}
}

func (g *Game) updatePlaying(mx, my float64, clicked bool) {
	if g.successTimer > 0 {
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
				g.nextCountOrder++
				g.spawnItemSparkles(it.X, it.Y, g.theme.ItemColor)
				return
			}
		}
	}

	for k := 0; k <= 9; k++ {
		key := ebiten.Key(int(ebiten.Key0) + k)
		if inpututil.IsKeyJustPressed(key) {
			g.handleNumberInput(k, k)
			return
		}
	}

	for i, btn := range g.numberButtons {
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
		g.spawnCelebrationConfetti()
	} else {
		g.audio.PlayWrong()
		g.question.Attempts++
		g.question.DisabledNumbers[val] = true
		g.wobbleBtnIdx = btnIdx
		g.wobbleTimer = 25

		switch g.question.Mode {
		case ModeBondsSmall, ModeBondsAll:
			if g.question.Attempts == 1 {
				g.question.SubPrompt = fmt.Sprintf("Όχι %d! Κοίταξε τις κενές θέσεις στον πίνακα!", val)
			} else {
				g.question.SubPrompt = fmt.Sprintf("Σκέψου: πόσα θέλει το %d για να φτάσει το %d;", g.question.PartA, g.question.TargetTotal)
			}
		case ModeFillTen:
			g.question.SubPrompt = fmt.Sprintf("Όχι %d! Μέτρησε πόσες κενές θέσεις έχει το κουτί των 10!", val)
		case ModeCount:
			g.question.SubPrompt = fmt.Sprintf("Όχι %d! Πάτησε πάνω σε κάθε αντικείμενο για να τα μετρήσεις ένα-ένα!", val)
		case ModeCompare:
			g.question.SubPrompt = fmt.Sprintf("Όχι %d! Σύγκρινε προσεκτικά ποια ομάδα έχει τα περισσότερα!", val)
		}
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
			g.audio.PlayClick()
			nextMode := (g.mode + 1) % 5
			g.StartRound(nextMode)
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
	case StateRoundSuccess:
		g.drawRoundSuccess(screen)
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

	g.drawNavButton(screen, g.btnHome, "list", g.theme.PrimaryColor, hHome)
	g.drawNavButton(screen, g.btnTheme, "palette", g.theme.PrimaryColor, hTheme)

	g.renderer.DrawText(screen, g.theme.Name, ScreenWidth/2, 25, "large", g.theme.PrimaryColor, text.AlignCenter)

	g.renderer.DrawStarMeter(screen, ScreenWidth-285, 42, g.starGrades)
	g.renderer.DrawText(screen, fmt.Sprintf("%d/%d", g.currentRound+1, RoundsPerGame), ScreenWidth-45, 31, "small", g.theme.TextColor, text.AlignStart)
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
	if iconType == "list" {
		g.renderer.DrawListIcon(screen, iconX, iconY, 10, border)
	} else if iconType == "palette" {
		g.renderer.DrawPaletteIcon(screen, iconX, iconY, 11, border)
	}

	g.renderer.DrawText(screen, btn.Label, btn.X+74, btn.Y+12, "medium", border, text.AlignCenter)
}

func (g *Game) drawThemeSelect(screen *ebiten.Image) {
	g.renderer.DrawText(screen, "Μικροί Μαθηματικοί", ScreenWidth/2, 45, "title", color.RGBA{30, 70, 150, 255}, text.AlignCenter)
	g.renderer.DrawText(screen, "Διάλεξε τον κόσμο που θέλεις να παίξεις:", ScreenWidth/2, 100, "large", color.RGBA{70, 70, 90, 255}, text.AlignCenter)

	// Total Stars Badge / Piggy-bank in center
	starPillW := 260.0
	starPillH := 38.0
	starPillX := (float64(ScreenWidth) - starPillW) / 2.0
	starPillY := 142.0
	vector.DrawFilledRect(screen, float32(starPillX), float32(starPillY), float32(starPillW), float32(starPillH), color.RGBA{255, 250, 230, 255}, true)
	vector.StrokeRect(screen, float32(starPillX), float32(starPillY), float32(starPillW), float32(starPillH), 2, color.RGBA{240, 180, 20, 255}, true)
	g.renderer.DrawStar(screen, starPillX+26, starPillY+19, 11, color.RGBA{255, 200, 0, 255})
	g.renderer.DrawText(screen, fmt.Sprintf("Σύνολο: %d Αστέρια", g.saveData.TotalStars), starPillX+starPillW/2+10, starPillY+8, "medium", color.RGBA{140, 100, 10, 255}, text.AlignCenter)

	themeIDs := []ThemeID{ThemeForest, ThemeSpace, ThemeBakery}
	cardW := 340.0
	cardH := 370.0
	gap := 36.0
	startX := (float64(ScreenWidth) - (3*cardW + 2*gap)) / 2.0
	startY := 195.0

	mx, my := ebiten.CursorPosition()

	for i, id := range themeIDs {
		th := Themes[id]
		bx := startX + float64(i)*(cardW+gap)
		by := startY
		btn := Button{X: bx, Y: by, W: cardW, H: cardH}
		hover := btn.Contains(float64(mx), float64(my))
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

		// Mascot
		g.renderer.DrawMascot(screen, th.ID, bx+cardW/2, by+90)

		// Titles
		titleClr := th.PrimaryColor
		if !unlocked {
			titleClr = color.RGBA{150, 130, 140, 255}
		}
		g.renderer.DrawText(screen, th.TitleLine1, bx+cardW/2, by+175, "large", titleClr, text.AlignCenter)
		g.renderer.DrawText(screen, th.TitleLine2, bx+cardW/2, by+208, "large", titleClr, text.AlignCenter)

		// Subtitle
		subClr := th.AccentColor
		if !unlocked {
			subClr = color.RGBA{170, 150, 160, 255}
		}
		g.renderer.DrawText(screen, th.MascotName, bx+cardW/2, by+246, "medium", subClr, text.AlignCenter)

		// Action Pill or Lock Pill
		pillW := 220.0
		pillH := 46.0
		px := bx + (cardW-pillW)/2
		py := by + 295

		if unlocked {
			vector.DrawFilledRect(screen, float32(px), float32(py), float32(pillW), float32(pillH), th.PrimaryColor, true)
			g.renderer.DrawText(screen, "Έναρξη", px+pillW/2-14, py+10, "medium", color.RGBA{255, 255, 255, 255}, text.AlignCenter)
			g.renderer.DrawPlayTriangle(screen, px+pillW/2+44, py+pillH/2, 8, color.RGBA{255, 255, 255, 255})
		} else {
			// Lock Pill
			vector.DrawFilledRect(screen, float32(px), float32(py), float32(pillW), float32(pillH), color.RGBA{235, 228, 232, 255}, true)
			vector.StrokeRect(screen, float32(px), float32(py), float32(pillW), float32(pillH), 3, color.RGBA{180, 150, 165, 255}, true)
			g.renderer.DrawLockIcon(screen, px+26, py+pillH/2, 10, color.RGBA{150, 110, 130, 255})
			lockText := fmt.Sprintf("Θέλει 10 Αστέρια (%d/10)", g.saveData.TotalStars)
			g.renderer.DrawText(screen, lockText, px+pillW/2+12, py+12, "small", color.RGBA{130, 90, 110, 255}, text.AlignCenter)
		}
	}

	// Lock hint banner if clicked
	if g.lockHintTimer > 0 {
		bannerW := 740.0
		bannerH := 48.0
		bannerX := (float64(ScreenWidth) - bannerW) / 2.0
		bannerY := 595.0
		vector.DrawFilledRect(screen, float32(bannerX), float32(bannerY), float32(bannerW), float32(bannerH), color.RGBA{255, 245, 225, 255}, true)
		vector.StrokeRect(screen, float32(bannerX), float32(bannerY), float32(bannerW), float32(bannerH), 3, color.RGBA{230, 130, 40, 255}, true)
		g.renderer.DrawText(screen, g.lockHintMsg, ScreenWidth/2, bannerY+11, "medium", color.RGBA{150, 70, 20, 255}, text.AlignCenter)
	}
}

func (g *Game) drawLevelSelect(screen *ebiten.Image) {
	g.drawTopBar(screen)

	g.renderer.DrawText(screen, "Διάλεξε Επίπεδο Μαθηματικών:", ScreenWidth/2, 108, "large", g.theme.TextColor, text.AlignCenter)

	modes := []struct {
		mode  GameMode
		title string
		desc  string
	}{
		{ModeCount, "1. Μέτρησε ως το 10!", "Μαθαίνουμε να μετράμε αντικείμενα (1 ως 10)"},
		{ModeBondsSmall, "2. Ζευγαράκια ως το 5", "Ανάλυση των μικρών αριθμών (2, 3, 4, 5 & το 0)"},
		{ModeBondsAll, "3. Ζευγαράκια 6 ως 10", "Ανάλυση όλων των αριθμών (6, 7, 8, 9, 10 & το 0)"},
		{ModeFillTen, "4. Συμπλήρωσε το 10", "Πόσα λείπουν για να γεμίσει το κουτί των 10;"},
		{ModeCompare, "5. Περισσότερα ή Λιγότερα;", "Συγκρίνουμε ποσότητες & αριθμούς (0 ως 10)"},
	}

	cardW := 620.0
	cardH := 78.0
	gap := 14.0
	startX := (float64(ScreenWidth) - cardW) / 2.0
	startY := 155.0

	mx, my := ebiten.CursorPosition()

	for i, m := range modes {
		by := startY + float64(i)*(cardH+gap)
		btn := Button{X: startX, Y: by, W: cardW, H: cardH}
		hover := btn.Contains(float64(mx), float64(my))

		bgClr := g.theme.CardBg
		borderClr := g.theme.PrimaryColor
		if hover {
			borderClr = g.theme.AccentColor
		}

		vector.DrawFilledRect(screen, float32(startX), float32(by), float32(cardW), float32(cardH), bgClr, true)
		vector.StrokeRect(screen, float32(startX), float32(by), float32(cardW), float32(cardH), 3, borderClr, true)

		g.renderer.DrawText(screen, m.title, startX+24, by+12, "large", g.theme.PrimaryColor, text.AlignStart)
		g.renderer.DrawText(screen, m.desc, startX+26, by+44, "small", color.RGBA{110, 110, 130, 255}, text.AlignStart)

		// Show best stars for this level if played
		best := g.saveData.LevelHighScores[int(m.mode)]
		if best > 0 {
			starX := startX + cardW - 130
			for s := 0; s < best; s++ {
				g.renderer.DrawStar(screen, starX+float64(s)*18, by+cardH/2, 7, color.RGBA{255, 205, 0, 255})
			}
		}

		g.renderer.DrawPlayTriangle(screen, startX+cardW-36, by+cardH/2, 10, g.theme.AccentColor)
	}
}

func (g *Game) drawPlaying(screen *ebiten.Image) {
	g.drawTopBar(screen)

	g.renderer.DrawMascot(screen, g.theme.ID, 120, 240)

	bubbleX := 220.0
	bubbleY := 115.0
	bubbleW := 880.0
	bubbleH := 90.0
	vector.DrawFilledRect(screen, float32(bubbleX), float32(bubbleY), float32(bubbleW), float32(bubbleH), color.RGBA{255, 255, 255, 255}, true)
	vector.StrokeRect(screen, float32(bubbleX), float32(bubbleY), float32(bubbleW), float32(bubbleH), 3, g.theme.PrimaryColor, true)

	g.renderer.DrawText(screen, g.question.Prompt, bubbleX+bubbleW/2, bubbleY+14, "large", g.theme.PrimaryColor, text.AlignCenter)
	g.renderer.DrawText(screen, g.question.SubPrompt, bubbleX+bubbleW/2, bubbleY+52, "medium", color.RGBA{100, 110, 120, 255}, text.AlignCenter)

	switch g.question.Mode {
	case ModeCount:
		for _, it := range g.question.Items {
			g.renderer.DrawItem(screen, it.X, it.Y, it.Radius, g.theme, it.TapOrder, it.Tapped)
		}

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
		g.renderer.DrawText(screen, fmt.Sprintf("%d %s", g.question.CompareA, g.theme.ItemNamePlural), leftX-30, stageY-60, "medium", g.theme.PrimaryColor, text.AlignCenter)
		for k := 0; k < g.question.CompareA; k++ {
			ix := leftX - 110 + float64(k%5)*40
			iy := stageY - 15 + float64(k/5)*45
			g.renderer.DrawItem(screen, ix, iy, 18, g.theme, 0, false)
		}

		vector.DrawFilledRect(screen, float32(rightX-80), float32(stageY-80), 220, 160, color.RGBA{255, 255, 255, 230}, true)
		vector.StrokeRect(screen, float32(rightX-80), float32(stageY-80), 220, 160, 3, g.theme.PrimaryColor, true)
		g.renderer.DrawText(screen, fmt.Sprintf("%d %s", g.question.CompareB, g.theme.ItemNamePlural), rightX+30, stageY-60, "medium", g.theme.PrimaryColor, text.AlignCenter)
		for k := 0; k < g.question.CompareB; k++ {
			ix := rightX - 50 + float64(k%5)*40
			iy := stageY - 15 + float64(k/5)*45
			g.renderer.DrawItem(screen, ix, iy, 18, g.theme, 0, false)
		}
	}

	g.renderer.DrawText(screen, "Διάλεξε τον σωστό αριθμό:", ScreenWidth/2, 538, "medium", g.theme.TextColor, text.AlignCenter)

	mx, my := ebiten.CursorPosition()
	for i, btn := range g.numberButtons {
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

	g.renderer.DrawMascot(screen, g.theme.ID, px+popupW/2, py+70)

	// Clean celebration title without overlapping stars
	if g.justUnlockedBakery {
		g.renderer.DrawText(screen, "ΞΕΚΛΕΙΔΩΣΕΣ ΤΟ ΖΑΧΑΡΟΠΛΑΣΤΕΙΟ!", px+popupW/2, py+138, "title", g.theme.AccentColor, text.AlignCenter)
		g.renderer.DrawText(screen, "Μάζεψες 10 Αστέρια! Ο Σεφ σε περιμένει!", px+popupW/2, py+192, "large", g.theme.PrimaryColor, text.AlignCenter)
	} else if g.totalGoldStars == RoundsPerGame {
		g.renderer.DrawText(screen, "ΑΡΙΣΤΑ! 5/5 ΧΡΥΣΑ ΑΣΤΕΡΙΑ!", px+popupW/2, py+138, "title", g.theme.PrimaryColor, text.AlignCenter)
		g.renderer.DrawText(screen, "Σκέφτηκες εξαιρετικά με την 1η προσπάθεια σε όλα!", px+popupW/2, py+192, "large", g.theme.AccentColor, text.AlignCenter)
	} else if g.totalGoldStars >= 3 {
		g.renderer.DrawText(screen, "ΜΠΡΑΒΟ! ΠΟΛΥ ΚΑΛΗ ΣΚΕΨΗ!", px+popupW/2, py+138, "title", g.theme.PrimaryColor, text.AlignCenter)
		msg := fmt.Sprintf("Κέρδισες %d Χρυσά και %d Ασημένια Αστέρια!", g.totalGoldStars, g.totalSilverStars)
		g.renderer.DrawText(screen, msg, px+popupW/2, py+192, "large", g.theme.AccentColor, text.AlignCenter)
	} else {
		g.renderer.DrawText(screen, "ΚΑΛΗ ΠΡΟΣΠΑΘΕΙΑ!", px+popupW/2, py+138, "title", g.theme.PrimaryColor, text.AlignCenter)
		msg := fmt.Sprintf("Κέρδισες %d Χρυσά και %d Ασημένια Αστέρια!", g.totalGoldStars, g.totalSilverStars)
		g.renderer.DrawText(screen, msg, px+popupW/2, py+192, "large", g.theme.AccentColor, text.AlignCenter)
	}

	starStartX := px + (popupW-5*56)/2 + 28
	for s := 0; s < RoundsPerGame; s++ {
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
	g.renderer.DrawText(screen, fmt.Sprintf("Σύνολο Αστεριών στον Κουμπαρά: %d", g.saveData.TotalStars), px+popupW/2, py+342, "medium", color.RGBA{60, 60, 80, 255}, text.AlignCenter)

	mx, my := ebiten.CursorPosition()
	hReplay := g.btnReplay.Contains(float64(mx), float64(my))
	hLevels := g.btnLevels.Contains(float64(mx), float64(my))
	hNext := g.btnNextLvl.Contains(float64(mx), float64(my))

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
