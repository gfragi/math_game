package game

import (
	"testing"

	"school_games/engine"
)

func TestTestModeOpensEverything(t *testing.T) {
	g := &Game{saveData: DefaultSaveData()}
	if g.isLevelUnlocked(NumModes-1) || g.isThemeUnlocked(Themes[ThemeUnicorn]) {
		t.Fatal("must be locked in normal play")
	}
	engine.TestMode = true
	defer func() { engine.TestMode = false }()
	for m := GameMode(0); m < NumModes; m++ {
		if !g.isLevelUnlocked(m) {
			t.Errorf("level %d is locked in test mode", m)
		}
	}
	for _, u := range Units {
		if !g.isLevelUnlocked(u.Levels[0].Mode) {
			t.Errorf("unit %q is locked in test mode", u.Title)
		}
	}
	for _, id := range ThemeOrder {
		if !g.isThemeUnlocked(Themes[id]) {
			t.Errorf("world %s is locked in test mode", Themes[id].Name)
		}
	}
	if g.isLevelUnlocked(NumModes) {
		t.Error("there is no level after the last one")
	}
}
