package game

import (
	"fmt"
	"image/color"
	"math/rand"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"school_games/game/voice"
	"school_games/xmas"
	"school_games/xmasart"
)

// The Christmas round: ten small jobs, each lighting one lamp of the village
// tree. The exercises are the ones of the lessons, with numbers up to 10; the
// texts are voice.XmasTexts. It is open to every child, so exercises not
// passed yet are replaced by counting, pairs and additions.

// xmasButton opens the round from the world screen.
var xmasButton = Button{X: 470, Y: 654, W: 340, H: 54, Label: xmas.Title}

// xmasStartButton starts the round after the story.
var xmasStartButton = Button{X: ScreenWidth/2 - 110, Y: 640, W: 220, H: 60, Label: xmas.Start}

// xmasPlan is the skill of each job. Lesson is the exercise that must have
// been passed; until then Else takes its place.
var xmasPlan = []struct {
	Skill  voice.XmasSkill
	Always bool
	Lesson GameMode
	Else   voice.XmasSkill
}{
	{Skill: voice.XmasCount, Always: true},
	{Skill: voice.XmasWord, Always: true},
	{Skill: voice.XmasPairs, Always: true},
	{Skill: voice.XmasPairs, Always: true},
	{Skill: voice.XmasAdd, Always: true},
	{Skill: voice.XmasNeighbours, Lesson: ModeNeighbours, Else: voice.XmasCount},
	{Skill: voice.XmasCompare, Lesson: ModeSymbols, Else: voice.XmasPairs},
	{Skill: voice.XmasCompare, Lesson: ModeSymbols, Else: voice.XmasAdd},
	{Skill: voice.XmasSub, Lesson: ModeSub, Else: voice.XmasCount},
	{Skill: voice.XmasColumn, Lesson: ModeColumn, Else: voice.XmasAdd},
}

// xmasRound builds a round. No text comes twice in it, and texts of the last
// round (seen, indexes in voice.XmasTexts) come back only if there are no others.
func xmasRound(learned []GameMode, seen []int) (qs []Question, used []int) {
	facts := map[string]bool{}
	for _, job := range xmasPlan {
		skill := job.Skill
		if !job.Always && !slices.Contains(learned, job.Lesson) {
			skill = job.Else
		}
		pick := -1
		for _, i := range rand.Perm(len(voice.XmasTexts)) {
			if voice.XmasTexts[i].Skill != skill || slices.Contains(used, i) {
				continue
			}
			if pick < 0 || slices.Contains(seen, pick) && !slices.Contains(seen, i) {
				pick = i
			}
		}
		used = append(used, pick)
		q := xmasQuestion(&voice.XmasTexts[pick])
		for try := 0; try < 30 && facts[FactKey(q)]; try++ {
			q = xmasQuestion(&voice.XmasTexts[pick])
		}
		facts[FactKey(q)] = true
		qs = append(qs, q)
	}
	rand.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
	return qs, used
}

// xmasQuestion makes one job from its text. All parts are at least 1, and at
// least 2 where the text needs a plural.
func xmasQuestion(t *voice.XmasText) Question {
	q := Question{Xmas: t, DisabledNumbers: map[int]bool{}, ShowItems: true}
	a, b := 0, 0
	switch t.Skill {
	case voice.XmasCount:
		q.Mode = ModeCount
		q.CorrectAnswer = rand.Intn(7) + 4 // 4..10
		q.Items = generateScatteredItems(q.CorrectAnswer, 380, 200, 520, 260)
	case voice.XmasWord:
		q.Mode = ModeNumberWord
		q.ShowItems = false // the pictures are the hint
		q.CorrectAnswer = rand.Intn(10) + 1
		q.Word = numberWords[q.CorrectAnswer]
	case voice.XmasNeighbours:
		q.Mode = ModeNeighbours
		q.PartA = rand.Intn(9) + 1
		q.Answers = []int{q.PartA - 1, q.PartA + 1}
		q.setStep(0)
		return q
	case voice.XmasCompare:
		q.Mode = ModeSymbols
		a, b = rand.Intn(10)+1, rand.Intn(10)+1
		if rand.Intn(4) == 0 {
			b = a
		}
		q.CompareA, q.CompareB = a, b
		q.CorrectAnswer = symbolFor(a, b)
	case voice.XmasPairs:
		b = t.Total
		if b == 0 {
			b = rand.Intn(5) + 5 // 5..9; some texts always share 10
		}
		a = rand.Intn(b-1) + 1
		q.Mode = ModeBondsAll
		if b <= 5 {
			q.Mode = ModeBondsSmall
		}
		q.TargetTotal, q.PartA, q.PartB, q.CorrectAnswer = b, a, b-a, b-a
		q.ItemsA = generateGroupItems(a, 310, 260, 260, 140)
		q.ItemsB = generateGroupItems(b-a, 710, 260, 260, 140)
	case voice.XmasAdd:
		q.Mode = ModePictureStory
		a = rand.Intn(5) + 2
		b = rand.Intn(9-a) + 2
		setAdditionParts(&q, a, b)
	case voice.XmasSub:
		q.Mode = ModeSub
		a = rand.Intn(6) + 5
		b = rand.Intn(a-3) + 2 // 2..a-2
		setSubtraction(&q, a, b)
	case voice.XmasColumn:
		q.Mode = ModeColumn
		a = rand.Intn(8) + 1
		b = rand.Intn(10-a) + 1
		setAdditionParts(&q, a, b)
	}
	q.Prompt, q.SubPrompt = t.Show(a, b, q.Word)
	q.PromptVoice, q.SubVoice = t.Clips(a, b)
	switch t.Skill {
	case voice.XmasCompare:
		q.SubPrompt = fmt.Sprintf("Σύγκρινε το %d και το %d: βάλε <, = ή >!", a, b)
		q.SubVoice = []string{voice.N(a), voice.And, voice.N(b)}
	case voice.XmasColumn:
		q.SubPrompt = fmt.Sprintf("Κάνε την πρόσθεση κάθετα: %d + %d", a, b)
		q.SubVoice = []string{voice.N(a), voice.Plus, voice.N(b)}
	}
	return q
}

// setXmasStep words the current step of a before-and-after job.
func (q *Question) setXmasStep() {
	word, clip := "πριν από", voice.Before
	q.Prompt, _ = q.Xmas.Show(0, 0, "")
	q.PromptVoice = nil
	if q.Step == 0 {
		q.PromptVoice, _ = q.Xmas.Clips(0, 0)
	} else {
		word, clip = "μετά από", voice.After
	}
	q.SubPrompt = fmt.Sprintf("Ποιος αριθμός είναι ακριβώς %s το %d;", word, q.PartA)
	q.PromptVoice = append(q.PromptVoice, clip, voice.N(q.PartA))
	q.SubVoice = nil
}

// setXmasHint replaces the line under the prompt after a wrong answer.
func (q *Question) setXmasHint(val int) {
	no := func(hint, clip string) {
		q.SubPrompt = fmt.Sprintf("Όχι %d! %s", val, hint)
		q.SubVoice = []string{voice.No, voice.N(val), clip}
	}
	switch q.Xmas.Skill {
	case voice.XmasCount:
		no(voice.XmasHintCountText, voice.XmasHintCount)
	case voice.XmasNeighbours:
		no(fmt.Sprintf("%s Ποιος είναι %s το %d;", voice.XmasHintNeighbourText, [2]string{"πριν από", "μετά από"}[q.Step], q.PartA), voice.XmasHintNeighbour)
	case voice.XmasPairs:
		q.SubPrompt = fmt.Sprintf("Σκέψου: πόσα θέλει το %d για να φτάσει το %d;", q.PartA, q.TargetTotal)
		q.SubVoice = []string{voice.HintBond2A, voice.N(q.PartA), voice.HintBond2B, voice.N(q.TargetTotal)}
	case voice.XmasAdd, voice.XmasColumn:
		no(voice.XmasHintAllText, voice.XmasHintAll)
	case voice.XmasSub:
		no(voice.XmasHintLeftText, voice.XmasHintLeft)
	default:
		q.setPracticeHint(val, nil) // symbols and number words
	}
}

// ---------- The round ----------

func (g *Game) isXmas() bool { return g.mode == ModeXmas }

// openXmas shows the story.
func (g *Game) openXmas() {
	g.mode = ModeXmas
	g.theme = &xmasart.Theme
	g.lockHintTimer = 0
	g.state = StateXmasStory
}

func (g *Game) startXmasRound() {
	g.mode = ModeXmas
	g.theme = &xmasart.Theme
	g.review, g.saveData.XmasSeen = xmasRound(g.saveData.learnedLevels(), g.saveData.XmasSeen)
	SaveGame(g.saveData) // a round left halfway counts as seen too
	g.beginRound()
}

// leaveXmas goes back to the worlds.
func (g *Game) leaveXmas() {
	g.mode = ModeCount
	g.unit = UnitNumbers10
	g.theme = Themes[ThemeForest]
	g.review = nil
	g.state = StateThemeSelect
}

// xmasLit is how many lamps are on: one for each finished job.
func (g *Game) xmasLit() int {
	if g.state == StateRoundSuccess {
		return xmas.Jobs
	}
	if g.answered() {
		return g.currentRound + 1
	}
	return g.currentRound
}

func (g *Game) updateXmasDone(mx, my float64, clicked bool) {
	replay, worlds := xmasDoneButtons()
	switch {
	case !clicked:
	case replay.Contains(mx, my):
		g.audio.PlayClick()
		g.startXmasRound()
	case worlds.Contains(mx, my):
		g.audio.PlayClick()
		g.leaveXmas()
	}
}

func xmasDoneButtons() (replay, worlds Button) {
	return Button{X: ScreenWidth/2 - 235, Y: 648, W: 215, H: 56, Label: "Ξανά"},
		Button{X: ScreenWidth/2 + 20, Y: 648, W: 215, H: 56, Label: "Κόσμοι"}
}

// ---------- Drawing ----------

// drawItem draws one thing of the current question.
func (g *Game) drawItem(screen *ebiten.Image, x, y, r float64, order int, badge bool) {
	t := g.question.Xmas
	if t == nil {
		g.renderer.DrawItem(screen, x, y, r, g.theme, order, badge)
		return
	}
	xmasart.Draw(screen, t.Thing, x, y, r)
	if badge && order > 0 {
		bx, by := x+r*0.6, y-r*0.6
		vector.DrawFilledCircle(screen, float32(bx), float32(by), 14, panelWhite, true)
		vector.StrokeCircle(screen, float32(bx), float32(by), 14, 2, g.theme.PrimaryColor, true)
		g.renderer.DrawText(screen, fmt.Sprintf("%d", order), bx, by-9, "small", g.theme.PrimaryColor, text.AlignCenter)
	}
}

// drawXmasPairs shows the part we know, and a panel for the part we look for.
func (g *Game) drawXmasPairs(screen *ebiten.Image) {
	q := g.question
	drawPanel(screen, 290, 232, 300, 190, panelGreen)
	drawPanel(screen, 690, 232, 300, 190, panelGreen)
	for _, it := range q.ItemsA {
		g.drawItem(screen, it.X, it.Y, it.Radius, 0, false)
	}
	if g.answered() {
		for _, it := range q.ItemsB {
			g.drawItem(screen, it.X, it.Y, it.Radius, 0, false)
		}
	} else {
		g.drawCircle(screen, 840, 327, 50, "?", "huge", true)
	}
	if h := q.Xmas.Holder; h != "" {
		xmasart.Draw(screen, h, 340, 474, 36)
		xmasart.Draw(screen, h, 940, 474, 36)
	}
	eq := fmt.Sprintf("%d  +  %s  =  %d", q.PartA, g.resultLabel(), q.TargetTotal)
	g.renderer.DrawText(screen, eq, ScreenWidth/2, 455, "title", g.theme.PrimaryColor, text.AlignCenter)
}

func (g *Game) drawXmasButton(screen *ebiten.Image) {
	b := xmasButton
	mx, my := ebiten.CursorPosition()
	border, thick := xmasart.Theme.PrimaryColor, float32(3)
	if b.Contains(float64(mx), float64(my)) {
		border, thick = xmasart.Theme.AccentColor, 5
	}
	vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), color.RGBA{255, 246, 240, 255}, true)
	vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), thick, border, true)
	xmasart.Draw(screen, "tree", b.X+34, b.Y+b.H/2, 24)
	g.renderer.DrawText(screen, b.Label, b.X+b.W/2+22, b.Y+10, "large", border, text.AlignCenter)
}

func (g *Game) drawXmasStory(screen *ebiten.Image) {
	xmasart.DrawScene(screen, 0)
	drawPanel(screen, 150, 82, 980, 84, g.theme.PrimaryColor)
	g.renderer.DrawText(screen, xmas.StoryTop, ScreenWidth/2, 92, "medium", panelInk, text.AlignCenter)
	g.renderer.DrawText(screen, xmas.StoryBottom, ScreenWidth/2, 126, "medium", panelInk, text.AlignCenter)
	mx, my := ebiten.CursorPosition()
	g.drawNavButton(screen, g.btnTheme, "palette", g.theme.PrimaryColor, g.btnTheme.Contains(float64(mx), float64(my)))
	b := xmasStartButton
	g.drawActionButton(screen, b, "next", g.theme.PrimaryColor, g.theme.PrimaryColor, panelWhite, b.Contains(float64(mx), float64(my)))
}

func (g *Game) drawXmasDone(screen *ebiten.Image) {
	xmasart.DrawScene(screen, xmas.Jobs)
	drawPanel(screen, 240, 20, 800, 128, g.theme.PrimaryColor)
	g.renderer.DrawText(screen, xmas.End, ScreenWidth/2, 28, "title", g.theme.PrimaryColor, text.AlignCenter)
	xmasart.DrawStarBand(screen)
	g.renderer.DrawStarMeter(screen, 438, 110, g.starGrades)
	diamonds := fmt.Sprintf("+%d   Σύνολο: %d", g.lastDiamonds, g.saveData.Diamonds)
	g.renderer.DrawGem(screen, 786, 110, 13)
	g.renderer.DrawText(screen, diamonds, 812, 97, "medium", navyColor, text.AlignStart)
	if g.justUnlocked != nil {
		drawPanel(screen, 340, 596, 600, 42, g.justUnlocked.PrimaryColor)
		g.renderer.DrawText(screen, fmt.Sprintf("Άνοιξε νέος κόσμος: «%s»!", g.justUnlocked.Name), ScreenWidth/2, 604, "medium", g.justUnlocked.PrimaryColor, text.AlignCenter)
	}
	mx, my := ebiten.CursorPosition()
	replay, worlds := xmasDoneButtons()
	g.drawActionButton(screen, replay, "retry", panelWhite, g.theme.PrimaryColor, g.theme.PrimaryColor, replay.Contains(float64(mx), float64(my)))
	g.drawActionButton(screen, worlds, "list", g.theme.PrimaryColor, g.theme.PrimaryColor, panelWhite, worlds.Contains(float64(mx), float64(my)))
}
