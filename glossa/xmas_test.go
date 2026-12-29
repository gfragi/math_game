package glossa

import (
	"math/rand"
	"slices"
	"strings"
	"testing"

	"school_games/xmas"
)

// unitSteps is the last step of unit u (0 = book unit 2).
func unitSteps(u int) int {
	_, last := UnitRange(u)
	return last
}

func TestXmasSentencesAreReadableAtTheirUnit(t *testing.T) {
	last := []int{6, 10, 14, 18, 20} // sentences up to units 2..6
	unit := 0
	for i, s := range XmasSentences {
		if i >= last[unit] {
			unit++
		}
		if at := unitSteps(unit); !SentenceDecodable(s, at) {
			t.Errorf("%q cannot be read at the end of unit %d", s, unit+2)
		}
		seen := map[string]bool{}
		for _, w := range strings.Fields(s) {
			if seen[w] {
				t.Errorf("%q has %q twice", s, w)
			}
			seen[w] = true
		}
	}
}

func TestXmasRound(t *testing.T) {
	for reached := 0; reached <= unitSteps(4); reached++ {
		g := Generator{Rand: rand.New(rand.NewSource(int64(reached))), Reached: reached}
		var seen []string
		for n := 0; n < 40; n++ {
			qs, used := g.XmasRound(seen)
			if len(qs) != xmas.Jobs {
				t.Fatalf("%d jobs", len(qs))
			}
			for _, q := range qs {
				if !q.Xmas || q.Prompt() == "" || q.Hint() == "" || len(q.PromptVoice()) == 0 {
					t.Fatalf("reached %d: incomplete job %+v", reached, q)
				}
				if (q.Level == LevelSpellWord || q.Level == LevelAccent) && !Decodable(q.Word.Text, reached) {
					t.Fatalf("reached %d: %q is not readable yet", reached, q.Word.Text)
				}
				if q.Level == LevelArticle && !slices.Contains([]string{"ο", "η", "το"}, q.Word.Article) {
					t.Fatalf("article job with %q", q.Word.Article)
				}
			}
			if reached >= unitSteps(1) {
				for _, k := range used {
					if slices.Contains(seen, k) {
						t.Fatalf("reached %d: job %q in two rounds in a row", reached, k)
					}
				}
			}
			seen = used
		}
	}
}

func TestXmasWordsMatchTheWordBank(t *testing.T) {
	for _, w := range XmasWords {
		for _, o := range Words {
			if o.Text == w.Text && (o.Article != w.Article || o.Picture != w.Picture) {
				t.Errorf("%q differs from the word bank", w.Text)
			}
		}
	}
}
