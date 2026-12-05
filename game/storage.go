package game

// MaxTotalStars is the highest possible TotalStars: 5 stars on every level
// of every unit (10 levels x 5 = 50 with Units 1 and 2).
const MaxTotalStars = int(NumModes) * RoundsPerGame

type SaveData struct {
	TotalStars      int         `json:"total_stars"` // sum of the best score per level (max MaxTotalStars)
	Diamonds        int         `json:"diamonds"`    // 1 per gold star, always adds up; unlocks worlds
	BakeryUnlocked  bool        `json:"bakery_unlocked"`
	LevelHighScores map[int]int `json:"level_high_scores"`
	VoiceOff        bool        `json:"voice_off,omitempty"` // Greek narration muted by the player
}

func DefaultSaveData() SaveData {
	return SaveData{
		TotalStars:      0,
		BakeryUnlocked:  false,
		LevelHighScores: make(map[int]int),
	}
}

// normalizeSave fills in fields missing from older saves.
func normalizeSave(save SaveData) SaveData {
	if save.LevelHighScores == nil {
		save.LevelHighScores = make(map[int]int)
	}
	// Saves from before diamonds existed: start from the stars already earned
	if save.Diamonds == 0 && save.TotalStars > 0 {
		save.Diamonds = save.TotalStars
	}
	return save
}
