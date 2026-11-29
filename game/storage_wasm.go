//go:build js && wasm

package game

import (
	"encoding/json"
	"syscall/js"
)

const storageKey = "mikroi_mathimatikoi_save"

func LoadSave() SaveData {
	storage := js.Global().Get("localStorage")
	if storage.IsUndefined() || storage.IsNull() {
		return DefaultSaveData()
	}

	item := storage.Call("getItem", storageKey)
	if item.IsNull() || item.IsUndefined() {
		return DefaultSaveData()
	}

	str := item.String()
	if str == "" {
		return DefaultSaveData()
	}

	var save SaveData
	if err := json.Unmarshal([]byte(str), &save); err != nil {
		return DefaultSaveData()
	}
	if save.LevelHighScores == nil {
		save.LevelHighScores = make(map[int]int)
	}
	return save
}

func SaveGame(save SaveData) {
	storage := js.Global().Get("localStorage")
	if storage.IsUndefined() || storage.IsNull() {
		return
	}

	b, err := json.Marshal(save)
	if err != nil {
		return
	}

	storage.Call("setItem", storageKey, string(b))
}
