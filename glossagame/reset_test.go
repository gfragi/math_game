package glossagame

import (
	"testing"

	"school_games/glossa"
)

func TestResetSaveKeepsReachedAndVoice(t *testing.T) {
	old := defaultSave()
	old.Reached, old.VoiceOff = glossa.StepIndex("ι")+3, true
	old.Best[2] = 5
	old.Letters["α"] = [2]int{4, 1}
	s := resetSave(old)
	if len(s.Best) != 0 || len(s.Letters) != 0 {
		t.Errorf("progress left after reset: %+v", s)
	}
	if s.Reached != old.Reached || !s.VoiceOff {
		t.Errorf("reset should keep «Φτάσαμε στο» and the voice setting: %+v", s)
	}
}
