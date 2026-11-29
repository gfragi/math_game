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

func TestWorldsUnlockByTotalStars(t *testing.T) {
	g := newTestGame(t, map[int]int{0: 5, 1: 5, 2: 4})
	if g.saveData.TotalStars != 14 {
		t.Fatalf("setup: total = %d", g.saveData.TotalStars)
	}
	if !g.isThemeUnlocked(Themes[ThemeBakery]) || g.isThemeUnlocked(Themes[ThemeDino]) {
		t.Fatal("14 stars: Bakery open, Dino locked")
	}

	finishRound(g, ModeBondsAll, 5) // 15 stars
	if g.justUnlocked != Themes[ThemeDino] {
		t.Fatalf("crossing 15 must announce Dino, got %v", g.justUnlocked)
	}

	finishRound(g, ModeFillTen, 5) // 20 stars
	if g.justUnlocked != Themes[ThemePirate] {
		t.Fatalf("crossing 20 must announce Pirates, got %v", g.justUnlocked)
	}

	finishRound(g, ModeCompare, 4) // 24 stars
	if g.justUnlocked != nil || g.isThemeUnlocked(Themes[ThemeUnicorn]) {
		t.Fatal("24 stars must not open the Unicorn world")
	}

	finishRound(g, ModeCompare, 5) // 25 stars
	if g.justUnlocked != Themes[ThemeUnicorn] {
		t.Fatalf("25 stars must announce the Unicorn world, got %v", g.justUnlocked)
	}
}

func TestOldBakeryFlagStillHonored(t *testing.T) {
	g := newTestGame(t, nil)
	g.saveData.BakeryUnlocked = true
	if !g.isThemeUnlocked(Themes[ThemeBakery]) {
		t.Fatal("saves with bakery_unlocked=true must keep the Bakery open")
	}
}
