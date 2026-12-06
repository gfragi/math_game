package glossagame

import (
	"testing"

	"school_games/glossa"
)

func TestResetSaveKeepsReachedAndVoice(t *testing.T) {
	old := defaultSave()
	old.Reached, old.VoiceOff = glossa.StepIndex("ι")+3, true
	old.setBest(0, 2, 5)
	old.Tickets, old.Station = 30, 1
	old.record("α", true)
	s := resetSave(old)
	if len(s.StationBest) != 0 || len(s.Letters) != 0 || len(s.Recent) != 0 || s.Tickets != 0 || s.Station != 0 {
		t.Errorf("progress left after reset: %+v", s)
	}
	if s.Reached != old.Reached || !s.VoiceOff {
		t.Errorf("reset should keep «Φτάσαμε στο» and the voice setting: %+v", s)
	}
}
