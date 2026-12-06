package game

import "testing"

func TestResetMathSaveKeepsOnlySettings(t *testing.T) {
	old := DefaultSaveData()
	old.TotalStars, old.Diamonds, old.BakeryUnlocked, old.VoiceOff = 30, 42, true, true
	old.LevelHighScores[3] = 5
	old.Facts["count:4"] = FactStat{}
	s := resetMathSave(old)
	if s.TotalStars != 0 || s.Diamonds != 0 || s.BakeryUnlocked || len(s.LevelHighScores) != 0 || len(s.Facts) != 0 {
		t.Errorf("progress left after reset: %+v", s)
	}
	if !s.VoiceOff {
		t.Error("reset should keep the voice setting")
	}
	if s.LevelHighScores == nil || s.Facts == nil {
		t.Error("reset save needs usable maps")
	}
}
