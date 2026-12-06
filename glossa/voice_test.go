package glossa

import "testing"

// Two different words must never share a clip file name.
func TestWordVoiceKeysUnique(t *testing.T) {
	byKey := map[string]string{}
	for _, w := range Words {
		k := WordVoice(w)
		if prev, ok := byKey[k]; ok && prev != w.Text {
			t.Fatalf("%q and %q both map to clip %s", prev, w.Text, k)
		}
		byKey[k] = w.Text
	}
}

func TestEverySingleLetterHasAName(t *testing.T) {
	for _, r := range alphabet {
		if _, ok := letterNames[string(r)]; !ok {
			t.Errorf("no spoken name for %c", r)
		}
	}
}

func TestVoiceKeysUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, l := range VoiceLines() {
		if seen[l.Key] {
			t.Fatalf("duplicate clip key %s", l.Key)
		}
		seen[l.Key] = true
	}
}
