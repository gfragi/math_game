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

	finishRound(g, ModeCompare-1, 5) // last level has no next level
	finishRound(g, ModeCompare, 5)
	if g.justUnlockedLevel {
		t.Fatal("finishing the last level has nothing to unlock")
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
