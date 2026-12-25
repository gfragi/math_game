package game

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"school_games/game/voice"
	"school_games/xmas"
	"school_games/xmasart"
)

var allXmasLessons = []GameMode{ModeNeighbours, ModeSymbols, ModeSub, ModeColumn}

func TestXmasTexts(t *testing.T) {
	count := map[voice.XmasSkill]int{}
	for i, x := range voice.XmasTexts {
		count[x.Skill]++
		for _, kind := range []string{x.Thing, x.Thing2, x.Holder} {
			if kind != "" && !xmasart.Has(kind) {
				t.Errorf("text %d: no drawing %q", i, kind)
			}
		}
		prompt, sub := x.Clips(3, 4)
		for _, k := range append(prompt, sub...) {
			if !voice.Has(k) {
				t.Errorf("text %d: no line for clip %q", i, k)
			}
		}
		if p, s := x.Show(3, 4, "τρία"); strings.ContainsAny(p+s, "{}|") {
			t.Errorf("text %d: unfilled slot in %q %q", i, p, s)
		}
	}
	for s := voice.XmasCount; s <= voice.XmasColumn; s++ {
		if count[s] < 3 {
			t.Errorf("skill %d has only %d texts", s, count[s])
		}
	}
}

func TestXmasRound(t *testing.T) {
	for _, learned := range [][]GameMode{nil, allXmasLessons} {
		var seen []int
		for n := 0; n < 300; n++ {
			qs, used := xmasRound(learned, seen)
			if len(qs) != xmas.Jobs || len(used) != xmas.Jobs {
				t.Fatalf("%d questions, %d texts", len(qs), len(used))
			}
			for i, u := range used {
				if u < 0 || slices.Contains(used[:i], u) {
					t.Fatalf("bad or repeated text %d in %v", u, used)
				}
			}
			for _, q := range qs {
				if q.Xmas == nil {
					t.Fatal("a question is not about Christmas")
				}
				nums := append([]int{q.PartA, q.PartB, q.TargetTotal, q.CompareA, q.CompareB, len(q.Items)}, q.Answers...)
				if q.Mode != ModeSymbols {
					nums = append(nums, q.CorrectAnswer)
				}
				for _, v := range nums {
					if v < 0 || v > 10 {
						t.Fatalf("number %d out of range in %q", v, q.Prompt)
					}
				}
				if learned == nil && (q.Mode == ModeSymbols || q.Mode == ModeSub || q.Mode == ModeColumn || q.Mode == ModeNeighbours) {
					t.Fatalf("mode %d before it was learned", q.Mode)
				}
			}
			if learned != nil && n > 0 {
				for _, u := range used {
					// Skills with two jobs and five texts can always avoid the last round.
					if slices.Contains(seen, u) {
						t.Fatalf("text %d in two rounds in a row", u)
					}
				}
			}
			seen = used
		}
	}
}

func TestXmasMasculineNumbers(t *testing.T) {
	for _, x := range voice.XmasTexts {
		p, _ := x.Clips(3, 4)
		if got := slices.Contains(p, voice.XmasThree); got != x.Masc {
			t.Errorf("%q: masculine clips %v, want %v", x.Text, got, x.Masc)
		}
	}
}

func TestOldSaveHasNoXmas(t *testing.T) {
	var s SaveData
	old := `{"level_high_scores":{"0":5,"1":4},"diamonds":12}`
	if err := json.Unmarshal([]byte(old), &s); err != nil {
		t.Fatal(err)
	}
	if s.XmasBest != 0 || s.XmasSeen != nil {
		t.Error("an old save should start without Christmas progress")
	}
	if s.LevelHighScores[0] != 5 || s.Diamonds != 12 {
		t.Error("an old save lost progress")
	}
}
