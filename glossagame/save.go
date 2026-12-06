package glossagame

import (
	"school_games/engine"
	"school_games/glossa"
)

// storageKey is separate from the math game's save, so each subject keeps
// its own progress and either can ship alone later.
const storageKey = "glossa_save"

// LevelPassStars matches the math game: 4 of 5 stars open the next level.
const LevelPassStars = 4

// SaveData is the Γλώσσα progress kept on the device.
type SaveData struct {
	// Reached is the index in glossa.Steps of the last letter or sound the
	// class has reached, set by a grown-up.
	Reached int `json:"reached"`
	// Best is the best stars per level.
	Best map[int]int `json:"best"`
	// Letters counts right and wrong answers per letter key, for a later
	// parent view: [0] right, [1] wrong.
	Letters map[string][2]int `json:"letters,omitempty"`
	// VoiceOff: the child or a grown-up muted the narration.
	VoiceOff bool `json:"voice_off,omitempty"`
}

func defaultSave() SaveData {
	return SaveData{
		Reached: glossa.StepIndex("ι"), // end of unit 2 «Η παρέα»; a grown-up moves it
		Best:    map[int]int{},
		Letters: map[string][2]int{},
	}
}

func normalize(s SaveData) SaveData {
	if s.Best == nil {
		s.Best = map[int]int{}
	}
	if s.Letters == nil {
		s.Letters = map[string][2]int{}
	}
	if s.Reached < 0 || s.Reached >= len(glossa.Steps) {
		s.Reached = defaultSave().Reached
	}
	return s
}

func loadSave() SaveData {
	s := defaultSave()
	if !engine.LoadJSON(storageKey, &s) {
		return defaultSave()
	}
	return normalize(s)
}

func (s SaveData) store() { engine.SaveJSON(storageKey, s) }

func (s *SaveData) record(key string, right bool) {
	c := s.Letters[key]
	if right {
		c[0]++
	} else {
		c[1]++
	}
	s.Letters[key] = c
}

// levelUnlocked: level 1 is always open; a later level opens once the one
// before scored LevelPassStars. Levels already played stay open.
func (s SaveData) levelUnlocked(l glossa.Level) bool {
	if l <= 0 {
		return true
	}
	if l >= glossa.NumLevels {
		return false
	}
	return s.Best[int(l-1)] >= LevelPassStars || s.Best[int(l)] > 0
}

// Texts for the reset dialog in the parent view.
const (
	ResetWipes = "Αστέρια, ανοιχτά επίπεδα και στατιστικά γραμμάτων."
	ResetKeeps = "Το «Φτάσαμε στο…» (πρόοδος της τάξης) και η φωνή."
)

// resetSave returns a fresh save that keeps only the grown-up settings:
// where the class has reached, and the voice switch. Anything else the child
// earned goes, including fields added later.
func resetSave(old SaveData) SaveData {
	s := defaultSave()
	s.Reached, s.VoiceOff = old.Reached, old.VoiceOff
	return s
}
