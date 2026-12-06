package glossa

import (
	"math/rand"
	"strings"
	"testing"
)

func TestKeysGrowWithTheClass(t *testing.T) {
	got := strings.Join(Keys(StepIndex("ι")), "")
	if got != "αεικνοπρστ" {
		t.Errorf("unit 2 keys = %q", got)
	}
	// Reaching μπ adds no new key: μ and π are already there.
	if len(Keys(StepIndex("μπ"))) != len(Keys(StepIndex("ψ"))) {
		t.Error("digraph steps should not add keys")
	}
}

func TestRoundsAreAnswerable(t *testing.T) {
	for _, step := range []string{"κ", "ι", "υ", "ψ", "ντ", "αυ"} {
		g := &Generator{Rand: rand.New(rand.NewSource(1)), Reached: StepIndex(step)}
		keys := map[string]bool{}
		for _, k := range Keys(g.Reached) {
			keys[k] = true
		}
		for lv := Level(0); lv < NumLevels; lv++ {
			qs := g.Round(lv)
			if len(qs) != QuestionsPerRound {
				t.Fatalf("%s level %d: %d questions", step, lv, len(qs))
			}
			for _, q := range qs {
				if lv == LevelFindLetter {
					n := 0
					for _, isT := range q.IsTarget {
						if isT {
							n++
						}
					}
					if n == 0 || !keys[q.Target] {
						t.Errorf("%s: bad find-letter question %+v", step, q)
					}
					continue
				}
				if !Decodable(q.Word.Text, g.Reached) {
					t.Errorf("%s: %q is not decodable yet", step, q.Word.Text)
				}
				blanks := 0
				for _, s := range q.Shown {
					if s == "" {
						blanks++
					}
				}
				if blanks == 0 || blanks != len(q.Answer) {
					t.Errorf("%s level %d %q: %d blanks, %d answers", step, lv, q.Word.Text, blanks, len(q.Answer))
				}
				for _, a := range q.Answer {
					if !keys[a] {
						t.Errorf("%s level %d %q: answer %q not on the letter bar", step, lv, q.Word.Text, a)
					}
				}
			}
		}
	}
}

func TestMissingSyllable(t *testing.T) {
	g := &Generator{Rand: rand.New(rand.NewSource(2)), Reached: StepIndex("ι")}
	q := g.wordQuestion(LevelMissingSyllable, Word{Text: "σπίτι"})
	if strings.Join(q.Answer, "") != "τι" || q.Shown[2] != "ί" {
		t.Errorf("σπίτι: answer %q shown %q", q.Answer, q.Shown)
	}
	if Syllables("πατάτα") != "πα-τά-τα" {
		t.Errorf("Syllables(πατάτα) = %q", Syllables("πατάτα"))
	}
}

// A class set to the very first letter has no decodable words yet; every
// level must still give a full round instead of crashing.
func TestRoundAtEveryStep(t *testing.T) {
	for reached := range Steps {
		g := Generator{Rand: rand.New(rand.NewSource(1)), Reached: reached}
		for lv := Level(0); lv < NumLevels; lv++ {
			if n := len(g.Round(lv)); n != QuestionsPerRound {
				t.Fatalf("step %d level %d: %d questions", reached, lv, n)
			}
		}
	}
}
