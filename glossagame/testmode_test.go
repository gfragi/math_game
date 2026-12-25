package glossagame

import (
	"testing"

	"school_games/engine"
	"school_games/glossa"
)

func TestTestModeOpensEverything(t *testing.T) {
	engine.TestMode = true
	defer func() { engine.TestMode = false }()
	s := testModeSave(defaultSave())
	for i := range Stations {
		if !s.stationOpen(i) {
			t.Errorf("station %d is closed in test mode", i)
		}
		for l := glossa.Level(0); l < glossa.NumLevels; l++ {
			if !s.levelUnlocked(i, l) {
				t.Errorf("station %d level %d is locked in test mode", i, l)
			}
		}
	}
	if s.levelUnlocked(0, glossa.NumLevels) {
		t.Error("there is no level after the last one")
	}
}
