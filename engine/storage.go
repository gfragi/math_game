package engine

import "encoding/json"

// LoadJSON reads the save stored under key into v. It reports false when
// there is no save or it cannot be read, leaving v untouched.
func LoadJSON(key string, v any) bool {
	data, ok := readSave(key)
	if !ok || len(data) == 0 {
		return false
	}
	return json.Unmarshal(data, v) == nil
}

// SaveJSON stores v under key. Saves stay on the device: localStorage in
// the browser, a dot-file in the home folder natively. TestMode saves nothing.
func SaveJSON(key string, v any) {
	if TestMode {
		return
	}
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	writeSave(key, b)
}
