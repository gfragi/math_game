package game

type SaveData struct {
	TotalStars      int         `json:"total_stars"`
	BakeryUnlocked  bool        `json:"bakery_unlocked"`
	LevelHighScores map[int]int `json:"level_high_scores"`
}

func DefaultSaveData() SaveData {
	return SaveData{
		TotalStars:      0,
		BakeryUnlocked:  false,
		LevelHighScores: make(map[int]int),
	}
}
