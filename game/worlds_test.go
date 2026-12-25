package game

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"school_games/engine"
)

// loadOldSave writes raw as the save file of an earlier version and starts a
// game from it, exactly as the app does.
func loadOldSave(t *testing.T, raw string) *Game {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(home, "."+storageKey+".json"), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	return &Game{saveData: LoadSave(), theme: Themes[ThemeForest]}
}

func openWorlds(g *Game) []ThemeID {
	var out []ThemeID
	for _, id := range ThemeOrder {
		if g.isThemeUnlocked(Themes[id]) {
			out = append(out, id)
		}
	}
	return out
}

func TestOldSavesKeepTheirWorlds(t *testing.T) {
	const unit1 = `"0":5,"1":4,"2":4,"3":5,"4":4`
	const unit2 = `"5":5,"6":4,"7":4,"8":5,"9":4`
	cases := []struct {
		name, save string
		open       []ThemeID
	}{
		{"one round played", `{"total_stars":3,"diamonds":2,"bakery_unlocked":false,"level_high_scores":{"0":3}}`,
			[]ThemeID{ThemeForest, ThemeSpace}},
		{"ten diamonds, unit 1 unfinished", `{"total_stars":9,"diamonds":12,"bakery_unlocked":true,"level_high_scores":{"0":5,"1":4}}`,
			[]ThemeID{ThemeForest, ThemeSpace, ThemeBakery}},
		{"unit 3 reached with silver stars only", `{"total_stars":45,"diamonds":4,"bakery_unlocked":false,"level_high_scores":{` + unit1 + `,` + unit2 + `}}`,
			[]ThemeID{ThemeForest, ThemeSpace, ThemeBakery}},
		{"50 diamonds", `{"total_stars":45,"diamonds":50,"bakery_unlocked":true,"level_high_scores":{` + unit1 + `,` + unit2 + `}}`,
			[]ThemeID{ThemeForest, ThemeSpace, ThemeBakery, ThemeDino, ThemePirate}},
		{"everything finished", `{"total_stars":70,"diamonds":90,"bakery_unlocked":true,"level_high_scores":{` + unit1 + `,` + unit2 + `,"10":5,"11":5,"12":5,"13":5,"14":4}}`,
			ThemeOrder},
		{"before diamonds existed", `{"total_stars":18,"bakery_unlocked":false,"level_high_scores":{"0":5,"1":5,"2":4,"3":4}}`,
			[]ThemeID{ThemeForest, ThemeSpace, ThemeBakery}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := loadOldSave(t, c.save)
			if got := openWorlds(g); !slices.Equal(got, c.open) {
				t.Fatalf("open worlds %v, want %v", got, c.open)
			}
			for _, id := range c.open { // an open world always has something to play
				if !g.isLevelUnlocked(unitOfWorld(id).Levels[0].Mode) {
					t.Errorf("world %v is open but its first level is locked", id)
				}
			}
			// Saving and loading again changes nothing.
			SaveGame(g.saveData)
			again := &Game{saveData: LoadSave()}
			if got := openWorlds(again); !slices.Equal(got, c.open) {
				t.Fatalf("after saving: open worlds %v, want %v", got, c.open)
			}
		})
	}
}

func TestOldSaveKeepsStarsDiamondsAndStatistics(t *testing.T) {
	raw := `{"total_stars":14,"diamonds":37,"bakery_unlocked":true,"level_high_scores":{"0":5,"5":4,"10":5},"voice_off":true,` +
		`"facts":{"add:3:4":{"seen":6,"first_try":4,"wrong":3,"wrong_answers":{"6":2,"8":1},"recent":[2,2,1,0,2]},"count:7":{"seen":1,"first_try":1,"wrong":0,"recent":[2]}}}`
	g := loadOldSave(t, raw)
	s := g.saveData
	if s.TotalStars != 14 || s.Diamonds != 37 || !s.VoiceOff || s.LevelHighScores[0] != 5 || s.LevelHighScores[5] != 4 || s.LevelHighScores[10] != 5 {
		t.Fatalf("progress changed on load: %+v", s)
	}
	var want struct{ Facts map[string]FactStat }
	if err := json.Unmarshal([]byte(raw), &want); err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(want.Facts)
	b, _ := json.Marshal(s.Facts)
	if string(a) != string(b) {
		t.Fatalf("statistics changed on load:\n%s\n%s", a, b)
	}
	finishRound(g, ModeCount, 2) // a weaker replay keeps the best score
	if g.saveData.TotalStars != 14 || g.saveData.Diamonds != 39 {
		t.Fatalf("after a replay: %d stars, %d diamonds", g.saveData.TotalStars, g.saveData.Diamonds)
	}
}

func TestNewPlayerStartsInTheForest(t *testing.T) {
	g := newTestGame(t, nil)
	if got := openWorlds(g); !slices.Equal(got, []ThemeID{ThemeForest}) {
		t.Fatalf("a new player starts with %v", got)
	}
	SaveGame(g.saveData)
	if got := openWorlds(&Game{saveData: LoadSave()}); !slices.Equal(got, []ThemeID{ThemeForest}) {
		t.Fatalf("a new save must not be taken for an old one: %v", got)
	}
}

// Space and Sweets need 4/5 in every level of the world before, not just the last.
func TestLessonWorldsOpenInOrder(t *testing.T) {
	g := newTestGame(t, nil)
	for i, next := range []ThemeID{ThemeSpace, ThemeBakery} {
		u := Units[i]
		for k, lv := range u.Levels {
			if k != 1 {
				finishRound(g, lv.Mode, 4)
			}
		}
		finishRound(g, u.Levels[1].Mode, 3)
		if g.isThemeUnlocked(Themes[next]) || g.isLevelUnlocked(Units[i+1].Levels[0].Mode) {
			t.Fatalf("%s opened with a level at 3/5", Themes[next].Name)
		}
		g.mode = u.Levels[len(u.Levels)-1].Mode
		if _, a := g.afterRound(); a != nextLocked {
			t.Fatalf("«Επόμενο» must be locked, got %v", a)
		}
		finishRound(g, u.Levels[1].Mode, 4)
		if !g.isThemeUnlocked(Themes[next]) {
			t.Fatalf("%s must open with 4/5 everywhere", Themes[next].Name)
		}
		g.mode = u.Levels[len(u.Levels)-1].Mode
		if m, a := g.afterRound(); a != nextPlay || m != Units[i+1].Levels[0].Mode {
			t.Fatalf("«Επόμενο» leads to level %d (%v)", m, a)
		}
		if g.isLevelUnlocked(Units[i+1].Levels[1].Mode) {
			t.Fatal("inside a world the levels still open one by one")
		}
	}
}

func TestReviewWorldsOpenWithDiamonds(t *testing.T) {
	g := newTestGame(t, nil)
	for _, w := range []struct {
		diamonds int
		world    ThemeID
	}{{25, ThemeDino}, {45, ThemePirate}, {70, ThemeUnicorn}} {
		g.saveData.Diamonds = w.diamonds - 1
		if g.isThemeUnlocked(Themes[w.world]) {
			t.Fatalf("%s opened early", Themes[w.world].Name)
		}
		finishRound(g, ModeCount, 1)
		if g.justUnlocked != Themes[w.world] {
			t.Fatalf("at %d diamonds expected %s", w.diamonds, Themes[w.world].Name)
		}
	}
	if g.isThemeUnlocked(Themes[ThemeSpace]) || g.isThemeUnlocked(Themes[ThemeBakery]) {
		t.Fatal("diamonds must not open the lesson worlds")
	}
}

func TestEveryWorldHasItsOwnUnit(t *testing.T) {
	if len(Units) != len(ThemeOrder) {
		t.Fatalf("%d units for %d worlds", len(Units), len(ThemeOrder))
	}
	for i, id := range ThemeOrder {
		if u := unitOfWorld(id); int(u.ID) != i || u.World != id || len(u.Levels) == 0 {
			t.Errorf("world %d teaches %+v", i, u)
		}
	}
}

func TestReviewAsksOnlyWhatWasLearned(t *testing.T) {
	learned := SaveData{LevelHighScores: map[int]int{0: 5, 1: 4, 2: 3, 4: 4, 5: 4, 6: 5, 10: 2}}.learnedLevels()
	if !slices.Equal(learned, []GameMode{ModeCount, ModeBondsSmall, ModeCompare, ModeAdd, ModeSub}) {
		t.Fatalf("learned %v", learned)
	}
	for i := 0; i < 200; i++ {
		for _, focus := range []UnitID{UnitNumbers10, UnitOperations10, UnitPractice10} {
			plan := reviewPlan(focus, learned)
			if len(plan) != RoundsPerGame {
				t.Fatalf("plan %v", plan)
			}
			n := 0
			for _, m := range plan {
				if !slices.Contains(learned, m) {
					t.Fatalf("level %d was not learned", m)
				}
				if unitOf(m) == focus {
					n++
				}
			}
			if focus != UnitPractice10 && n != reviewFocus {
				t.Fatalf("focus %d: %d of %v", focus, n, plan)
			}
		}
	}
	if got := (SaveData{}).learnedLevels(); !slices.Equal(got, []GameMode{ModeCount}) {
		t.Fatalf("nothing passed: %v", got)
	}
}

// A review round keeps its own stars, and its answers feed the parent page.
func TestReviewRoundScoresAndStatistics(t *testing.T) {
	g := newTestGame(t, map[int]int{int(ModeAdd): 5})
	g.audio, g.voice = testAudio(), engine.NewNarrator(nil, nil)
	g.saveData.Diamonds = 45
	g.StartRound(ModeReviewPirate)
	if g.theme != Themes[ThemePirate] || g.unit != UnitReviewPirate || g.question.Mode != ModeAdd {
		t.Fatalf("theme %v unit %v question mode %v", g.theme.Name, g.unit, g.question.Mode)
	}
	g.handleNumberInput(g.question.CorrectAnswer, 0)
	if !g.saveData.HasFacts(Unit2Kinds...) {
		t.Error("the answer is missing from the parent statistics")
	}
	finishRound(g, ModeReviewPirate, 5)
	if g.saveData.LevelHighScores[int(ModeReviewPirate)] != 5 || g.saveData.LevelHighScores[int(ModeAdd)] != 5 || g.saveData.TotalStars != 10 {
		t.Errorf("scores %v total %d", g.saveData.LevelHighScores, g.saveData.TotalStars)
	}
}
