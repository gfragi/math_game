package game

import "testing"

func newTestGame(t *testing.T, scores map[int]int) *Game {
	t.Helper()
	t.Setenv("HOME", t.TempDir()) // keep the native save file out of the real home folder
	save := DefaultSaveData()
	for m, s := range scores {
		save.LevelHighScores[m] = s
		save.TotalStars += s
	}
	return &Game{saveData: save, theme: Themes[ThemeForest]}
}

// finishRound simulates completing a level with the given number of stars.
func finishRound(g *Game, mode GameMode, stars int) {
	g.mode = mode
	g.totalGoldStars = stars
	g.totalSilverStars = 0
	g.justUnlocked = nil
	g.justUnlockedLevel = false
	g.onRoundComplete()
}

func TestLevelsUnlockInOrder(t *testing.T) {
	g := newTestGame(t, nil)
	if !g.isLevelUnlocked(ModeCount) {
		t.Fatal("level 1 must always be open")
	}
	for m := ModeBondsSmall; m < NumModes; m++ {
		if g.isLevelUnlocked(m) {
			t.Fatalf("level %d should be locked on a fresh save", m+1)
		}
	}

	finishRound(g, ModeCount, 3)
	if g.isLevelUnlocked(ModeBondsSmall) || g.justUnlockedLevel {
		t.Fatal("3/5 must not open level 2")
	}

	finishRound(g, ModeCount, 4)
	if !g.isLevelUnlocked(ModeBondsSmall) || !g.justUnlockedLevel {
		t.Fatal("4/5 must open level 2 and trigger the celebration")
	}
	if g.isLevelUnlocked(ModeBondsAll) {
		t.Fatal("level 3 must stay locked")
	}

	finishRound(g, ModeCount, 5)
	if g.justUnlockedLevel {
		t.Fatal("replaying an already-passed level must not celebrate again")
	}

	finishRound(g, NumModes-2, 5)
	finishRound(g, NumModes-1, 5) // the very last level has no next level
	if g.justUnlockedLevel {
		t.Fatal("finishing the last level has nothing to unlock")
	}
}

func TestUnit2OpensAfterUnit1(t *testing.T) {
	g := newTestGame(t, map[int]int{0: 5, 1: 5, 2: 5, 3: 5})
	unit2 := Units[UnitOperations10]
	if g.isUnitUnlocked(unit2) {
		t.Fatal("unit 2 must be locked until unit 1 is finished")
	}
	finishRound(g, ModeCompare, 3)
	if g.isUnitUnlocked(unit2) {
		t.Fatal("3/5 on the last level of unit 1 must not open unit 2")
	}
	finishRound(g, ModeCompare, 4)
	if !g.isUnitUnlocked(unit2) || !g.justUnlockedLevel {
		t.Fatal("4/5 on the last level of unit 1 must open unit 2")
	}
	if unitOf(ModeCompare+1) != UnitOperations10 {
		t.Fatal("the level after unit 1 must be the first level of unit 2")
	}
	if g.isLevelUnlocked(ModeSub) {
		t.Fatal("inside unit 2 the levels still open one by one")
	}
}

func TestUnitsCoverEveryLevelOnce(t *testing.T) {
	seen := map[GameMode]bool{}
	for _, u := range Units {
		for _, lv := range u.Levels {
			if seen[lv.Mode] {
				t.Fatalf("level %d listed twice", lv.Mode)
			}
			seen[lv.Mode] = true
		}
	}
	for m := GameMode(0); m < NumModes; m++ {
		if !seen[m] {
			t.Fatalf("level %d is not in any unit", m)
		}
	}
}

// Every level must produce a sensible question in every world.
func TestQuestionsInEveryWorld(t *testing.T) {
	for _, id := range ThemeOrder {
		th := Themes[id]
		for m := GameMode(0); m < NumModes; m++ {
			for i := 0; i < 200; i++ {
				q := GenerateQuestion(m, i%RoundsPerGame, th)
				if q.Prompt == "" {
					t.Fatalf("%s level %d: empty prompt", th.Name, m)
				}
				if q.CorrectAnswer < 0 || q.CorrectAnswer > 10 {
					t.Fatalf("%s level %d: answer %d not on the 0-10 bar (%q)", th.Name, m, q.CorrectAnswer, q.Prompt)
				}
				switch q.OpSymbol {
				case "+":
					if q.PartA+q.PartB != q.CorrectAnswer && m != ModeFamilies {
						t.Fatalf("%q: %d + %d != %d", q.Prompt, q.PartA, q.PartB, q.CorrectAnswer)
					}
					if len(q.ItemsA) != q.PartA || len(q.ItemsB) != q.PartB {
						t.Fatalf("%q: groups show %d and %d items", q.Prompt, len(q.ItemsA), len(q.ItemsB))
					}
				case "-":
					if m == ModeFamilies {
						break
					}
					if q.PartA-q.PartB != q.CorrectAnswer {
						t.Fatalf("%q: %d - %d != %d", q.Prompt, q.PartA, q.PartB, q.CorrectAnswer)
					}
					left := 0
					for _, it := range q.Items {
						if !it.Removed {
							left++
						}
					}
					if len(q.Items) != q.PartA || left != q.CorrectAnswer {
						t.Fatalf("%q: shows %d items with %d left", q.Prompt, len(q.Items), left)
					}
				}
			}
		}
	}
}

func TestPlayedLevelsStayOpenForOldSaves(t *testing.T) {
	// An older save where level 3 was played but level 2 scored only 2/5
	g := newTestGame(t, map[int]int{0: 5, 1: 2, 2: 3})
	if !g.isLevelUnlocked(ModeBondsAll) {
		t.Fatal("a level that was already played must stay open")
	}
	if g.isLevelUnlocked(ModeFillTen) {
		t.Fatal("level 4 needs 4/5 in level 3")
	}
}

func TestDiamondsAddUpOnReplays(t *testing.T) {
	g := newTestGame(t, nil)
	finishRound(g, ModeCount, 5)
	finishRound(g, ModeCount, 5) // same level again: best score unchanged...
	if g.saveData.TotalStars != 5 {
		t.Fatalf("best-score total should stay 5, got %d", g.saveData.TotalStars)
	}
	if g.saveData.Diamonds != 10 || g.lastDiamonds != 5 {
		t.Fatalf("...but diamonds must keep adding up: got %d (last %d)", g.saveData.Diamonds, g.lastDiamonds)
	}

	// Silver stars count for levels but give no diamonds
	g.mode = ModeCount
	g.totalGoldStars, g.totalSilverStars = 1, 3
	g.onRoundComplete()
	if g.saveData.Diamonds != 11 {
		t.Fatalf("only gold stars give diamonds, got %d", g.saveData.Diamonds)
	}
}

func TestWorldsUnlockByDiamonds(t *testing.T) {
	g := newTestGame(t, nil)
	want := []struct {
		diamonds int
		world    ThemeID
	}{{10, ThemeBakery}, {25, ThemeDino}, {45, ThemePirate}, {70, ThemeUnicorn}}

	for _, w := range want {
		for g.saveData.Diamonds+5 < w.diamonds {
			finishRound(g, ModeCount, 5)
			if g.justUnlocked != nil && g.justUnlocked.RequiredDiamonds >= w.diamonds {
				t.Fatalf("%v unlocked early at %d diamonds", g.justUnlocked.Name, g.saveData.Diamonds)
			}
		}
		// Land exactly on the threshold
		finishRound(g, ModeCount, w.diamonds-g.saveData.Diamonds)
		if g.justUnlocked != Themes[w.world] {
			t.Fatalf("at %d diamonds expected %s, got %v", g.saveData.Diamonds, Themes[w.world].Name, g.justUnlocked)
		}
	}
}

func TestOldSaveGetsDiamondsFromStars(t *testing.T) {
	old := normalizeSave(SaveData{TotalStars: 18})
	if old.Diamonds != 18 || old.LevelHighScores == nil {
		t.Fatalf("old save not migrated: %+v", old)
	}
}

func TestOldBakeryFlagStillHonored(t *testing.T) {
	g := newTestGame(t, nil)
	g.saveData.BakeryUnlocked = true
	if !g.isThemeUnlocked(Themes[ThemeBakery]) {
		t.Fatal("saves with bakery_unlocked=true must keep the Bakery open")
	}
}

func TestTotalStarsMaxCoversAllUnits(t *testing.T) {
	if MaxTotalStars != 50 {
		t.Fatalf("2 units x 5 levels x 5 stars = 50, got MaxTotalStars=%d", MaxTotalStars)
	}
	g := newTestGame(t, map[int]int{})
	for m := GameMode(0); m < NumModes; m++ {
		finishRound(g, m, RoundsPerGame)
	}
	if g.saveData.TotalStars != MaxTotalStars {
		t.Fatalf("full marks everywhere should give %d stars, got %d", MaxTotalStars, g.saveData.TotalStars)
	}
}

// Items in an operation group must not overlap, so a child can count them.
func TestGroupItemsDoNotOverlap(t *testing.T) {
	for n := 1; n <= 10; n++ {
		for _, items := range [][]CountItem{
			generateGroupItems(n, 310, 260, 260, 140), // addition group
			generateGroupItems(n, 430, 260, 420, 150), // subtraction row
		} {
			for i := range items {
				for j := i + 1; j < len(items); j++ {
					dx, dy := items[i].X-items[j].X, items[i].Y-items[j].Y
					minGap := items[i].Radius + items[j].Radius
					if dx*dx+dy*dy < minGap*minGap {
						t.Fatalf("%d items: items %d and %d overlap", n, i, j)
					}
				}
			}
		}
	}
}

// The selected unit tab's label must be readable on every world's colour (WCAG AA 4.5:1).
func TestSelectedTabTextContrast(t *testing.T) {
	for _, id := range ThemeOrder {
		bg := Themes[id].PrimaryColor
		if r := contrastRatio(readableOn(bg), bg); r < 4.5 {
			t.Fatalf("%s: tab text contrast %.2f:1 is below 4.5:1", Themes[id].Name, r)
		}
	}
}
