//go:build !js || !wasm

package game

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func getSaveFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".mikroi_mathimatikoi_save.json"
	}
	return filepath.Join(home, ".mikroi_mathimatikoi_save.json")
}

func LoadSave() SaveData {
	path := getSaveFilePath()
	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultSaveData()
	}
	var save SaveData
	if err := json.Unmarshal(data, &save); err != nil {
		return DefaultSaveData()
	}
	if save.LevelHighScores == nil {
		save.LevelHighScores = make(map[int]int)
	}
	return save
}

func SaveGame(save SaveData) {
	path := getSaveFilePath()
	b, err := json.Marshal(save)
	if err != nil {
		return
	}
	_ = os.WriteFile(path, b, 0644)
}
