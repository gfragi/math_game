// Package app is the thin layer that puts the subject games in one app:
// a picker screen, then the chosen game. Each game also runs on its own
// (game.NewGame, glossagame.New), so splitting the apps later only needs
// a cmd/ entry point per game.
package app

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"school_games/engine"
	"school_games/game"
	"school_games/glossagame"
)

// Name is the app's display name: window title and picker heading.
// Change it here (and in web/index.html, play_web.sh, README.md) to rename
// the app. Saves do not depend on it: save keys stay
// mikroi_mathimatikoi_save and glossa_save so progress survives a rename.
const Name = "Η Σχολική μου Τσάντα"

type subject struct {
	title, sample string
	theme         engine.ThemeID
	game          ebiten.Game
	show          func()
}

// App shows the subject picker until a subject is chosen.
type App struct {
	r        *engine.Renderer
	audio    *engine.AudioManager
	subjects []subject
	current  ebiten.Game // nil = picker
	about    bool        // the «Σχετικά» screen, over the picker
}

func New() (*App, error) {
	r, err := engine.NewRenderer()
	if err != nil {
		return nil, err
	}
	a := &App{r: r, audio: engine.NewAudioManager()}
	m, err := game.NewGame()
	if err != nil {
		return nil, err
	}
	gl, err := glossagame.New()
	if err != nil {
		return nil, err
	}
	back := func() { a.current = nil }
	m.OnExit, gl.OnExit = back, back
	m.OtherResets = []game.ProgressReset{
		{Subject: "Γλώσσα", Wipes: glossagame.ResetWipes, Keeps: glossagame.ResetKeeps, Reset: gl.ResetProgress},
	}
	a.subjects = []subject{
		{"Μαθηματικά", "1 2 3", engine.ThemeForest, m, m.Show},
		{"Γλώσσα", "α β γ", engine.ThemeUnicorn, gl, gl.Show},
	}
	return a, nil
}

func card(i int) engine.Button {
	const w, h, gap = 440.0, 330.0, 60.0
	x0 := (float64(engine.ScreenWidth) - (2*w + gap)) / 2
	return engine.Button{X: x0 + float64(i)*(w+gap), Y: 200, W: w, H: h}
}

func (a *App) Update() error {
	if a.current != nil {
		return a.current.Update()
	}
	mx, my := ebiten.CursorPosition()
	x, y := float64(mx), float64(my)
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
		tx, ty := ebiten.TouchPosition(ids[0])
		x, y, clicked = float64(tx), float64(ty), true
	}
	if a.about {
		a.updateAbout(x, y, clicked)
		return nil
	}
	if !clicked {
		return nil
	}
	if aboutButton.Contains(x, y) {
		a.audio.PlayClick()
		a.about = true
		return nil
	}
	for i, s := range a.subjects {
		if card(i).Contains(x, y) {
			a.audio.PlayClick()
			s.show()
			a.current = s.game
		}
	}
	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	a.drawScreen(screen)
	if engine.TestMode {
		a.drawTestBadge(screen)
	}
}

// drawTestBadge marks engine.TestMode on every screen, so nobody mistakes it
// for normal play: nothing earned here is kept.
func (a *App) drawTestBadge(screen *ebiten.Image) {
	const w, h = 250.0, 22.0
	x := (float64(engine.ScreenWidth) - w) / 2
	red := color.RGBA{190, 40, 50, 255}
	vector.StrokeRect(screen, 2, 2, float32(engine.ScreenWidth)-4, float32(engine.ScreenHeight)-4, 4, red, true)
	vector.DrawFilledRect(screen, float32(x), 0, float32(w), float32(h), red, true)
	a.r.DrawText(screen, "ΔΟΚΙΜΗ: δεν αποθηκεύεται", x+w/2, 0, "small", color.RGBA{255, 255, 255, 255}, text.AlignCenter)
}

func (a *App) drawScreen(screen *ebiten.Image) {
	if a.current != nil {
		a.current.Draw(screen)
		return
	}
	if a.about {
		a.drawAbout(screen)
		return
	}
	screen.Fill(color.RGBA{250, 247, 240, 255})
	navy := color.RGBA{30, 70, 150, 255}
	w := float64(engine.ScreenWidth)
	a.r.DrawText(screen, Name, w/2, 50, "title", navy, text.AlignCenter)
	a.r.DrawText(screen, "Τι θα παίξουμε σήμερα;", w/2, 115, "large", color.RGBA{90, 90, 110, 255}, text.AlignCenter)
	mx, my := ebiten.CursorPosition()
	for i, s := range a.subjects {
		th := engine.Themes[s.theme]
		b := card(i)
		border := th.PrimaryColor
		if b.Contains(float64(mx), float64(my)) {
			border = th.AccentColor
		}
		vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), th.CardBg, true)
		vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), 5, border, true)
		a.r.DrawMascot(screen, s.theme, b.X+b.W/2, b.Y+120)
		a.r.DrawText(screen, s.title, b.X+b.W/2, b.Y+205, "title", th.PrimaryColor, text.AlignCenter)
		a.r.DrawText(screen, s.sample, b.X+b.W/2, b.Y+262, "large", th.AccentColor, text.AlignCenter)
	}
	a.drawAboutButton(screen)
}

func (a *App) Layout(int, int) (int, int) { return engine.ScreenWidth, engine.ScreenHeight }
