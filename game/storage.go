package game

import "school_games/engine"

// MaxTotalStars is the highest possible TotalStars: 5 stars on every level
// (15 lesson levels and 3 reviews, x 5 = 90).
const MaxTotalStars = (int(NumModes) + numReviews) * RoundsPerGame

type SaveData struct {
	TotalStars      int         `json:"total_stars"`     // sum of the best score per level (max MaxTotalStars)
	Diamonds        int         `json:"diamonds"`        // 1 per gold star, always adds up; unlocks the review worlds
	BakeryUnlocked  bool        `json:"bakery_unlocked"` // only read, to move older saves (keepOpenWorlds)
	LevelHighScores map[int]int `json:"level_high_scores"`
	VoiceOff        bool        `json:"voice_off,omitempty"` // Greek narration muted by the player

	// Facts holds per-question results for the parent/teacher view (see stats.go).
	// Older saves have none; the view starts filling in from the next round.
	Facts map[string]FactStat `json:"facts,omitempty"`

	// WorldRules is the version of the world-opening rules; OpenWorlds are
	// worlds that stay open from before the rules changed (see worlds.go).
	WorldRules int      `json:"world_rules,omitempty"`
	OpenWorlds []string `json:"open_worlds,omitempty"`

	// The Christmas round: best stars out of 5, and the texts of the last
	// round, so the next one can use others (xmas.go).
	XmasBest int   `json:"xmas_best,omitempty"`
	XmasSeen []int `json:"xmas_seen,omitempty"`
}

func DefaultSaveData() SaveData {
	return SaveData{
		TotalStars:      0,
		BakeryUnlocked:  false,
		WorldRules:      worldRules,
		LevelHighScores: make(map[int]int),
		Facts:           make(map[string]FactStat),
	}
}

// normalizeSave fills in fields missing from older saves.
func normalizeSave(save SaveData) SaveData {
	if save.LevelHighScores == nil {
		save.LevelHighScores = make(map[int]int)
	}
	if save.Facts == nil {
		save.Facts = make(map[string]FactStat)
	}
	// Saves from before diamonds existed: start from the stars already earned
	if save.Diamonds == 0 && save.TotalStars > 0 {
		save.Diamonds = save.TotalStars
	}
	return keepOpenWorlds(save)
}

// storageKey must not change: it is where every existing save lives
// (localStorage key in the browser, ~/.mikroi_mathimatikoi_save.json natively).
const storageKey = "mikroi_mathimatikoi_save"

func LoadSave() SaveData {
	var save SaveData
	if !engine.LoadJSON(storageKey, &save) {
		return DefaultSaveData()
	}
	return normalizeSave(save)
}

func SaveGame(save SaveData) {
	engine.SaveJSON(storageKey, save)
}
