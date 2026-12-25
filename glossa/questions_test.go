package glossa

import (
	"math/rand"
	"slices"
	"strconv"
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
				if lv >= LevelAccent {
					checkLaterLevel(t, g, q)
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

// checkLaterLevel checks one question of the accent, article and sentence levels.
func checkLaterLevel(t *testing.T, g *Generator, q Question) {
	t.Helper()
	if q.Level == LevelFindLetter {
		return // the fallback when nothing can be read yet
	}
	if q.Level.HasPicture() && !Decodable(q.Word.Text, g.Reached) {
		t.Errorf("%q is not decodable yet", q.Word.Text)
	}
	if q.Level == LevelAccent {
		at, err := strconv.Atoi(q.Answer[0])
		if err != nil || q.Shown[at] == q.Full[at] || dropAccent.Replace(q.Full[at]) != q.Shown[at] {
			t.Errorf("accent of %q: answer %v shown %v", q.Word.Text, q.Answer, q.Shown)
		}
		if pos, ok := q.AccentTap(at); !ok || pos != at {
			t.Errorf("%q: tapping the accented vowel must be right", q.Word.Text)
		}
		return
	}
	if !q.Level.HasPicture() && !SentenceDecodable(strings.Join(q.Full, " "), g.Reached) {
		t.Errorf("%q cannot be read yet", q.Full)
	}
	k := 0
	for i, s := range q.Shown {
		if s != "" {
			continue
		}
		if q.Answer[k] != q.Full[i] || !slices.Contains(q.Keys, q.Answer[k]) {
			t.Errorf("%q: blank %d wants %q, keys %q", q.Full, i, q.Answer[k], q.Keys)
		}
		k++
	}
	if k == 0 || k != len(q.Answer) {
		t.Errorf("%q: %d blanks, %d answers", q.Full, k, len(q.Answer))
	}
}

func TestSentenceBank(t *testing.T) {
	for _, s := range Sentences {
		seen, small := map[string]bool{}, false
		ws := strings.Fields(s)
		for _, w := range ws {
			if seen[w] {
				t.Errorf("%q has %q twice: its tiles would be ambiguous", s, w)
			}
			seen[w] = true
			small = small || isSmallWord(w)
		}
		if !small || !strings.HasSuffix(s, ".") || len(ws) > 6 {
			t.Errorf("%q needs one of %v, a full stop and at most 6 words", s, smallWords)
		}
		if !SentenceDecodable(s, len(Steps)-1) {
			t.Errorf("%q uses a letter outside Steps", s)
		}
	}
	n := 0
	for _, s := range Sentences {
		if SentenceDecodable(s, StepIndex("ι")) {
			n++
		}
	}
	if n < QuestionsPerRound {
		t.Errorf("only %d sentences at the end of unit 2", n)
	}
}

func TestAccentTap(t *testing.T) {
	g := &Generator{Rand: rand.New(rand.NewSource(1)), Reached: len(Steps) - 1}
	q := g.wordQuestion(LevelAccent, Word{Text: "λουλούδι"})
	if q.Answer[0] != "5" { // λ ο υ λ ο ύ δ ι
		t.Fatalf("λουλούδι: accent at %v", q.Answer)
	}
	if pos, ok := q.AccentTap(4); !ok || pos != 5 {
		t.Error("tapping the ο of ού means ού")
	}
	if pos, _ := q.AccentTap(1); pos != 2 {
		t.Error("the first ου is a different sound")
	}
	if _, ok := q.AccentTap(0); ok {
		t.Error("a consonant is not an answer")
	}
	if accentAt("φως") != -1 {
		t.Error("φως has no accent")
	}
}

func TestFirstSyllable(t *testing.T) {
	for w, want := range map[string]bool{"καρότο": true, "πόρτα": false, "πιάνο": false, "σπίτι": false, "μπάλα": false, "κουτί": false} {
		if hasOpenFirstSyllable(Word{Text: w}) != want {
			t.Errorf("hasOpenFirstSyllable(%s) != %v", w, want)
		}
	}
}

func TestSigma(t *testing.T) {
	g := &Generator{Rand: rand.New(rand.NewSource(3)), Reached: len(Steps) - 1}
	q := g.wordQuestion(LevelSigma, Word{Text: "σκύλος"})
	if strings.Join(q.Answer, "") != "σς" || q.Shown[0] != "" || q.Shown[5] != "" || q.Shown[1] != "κ" {
		t.Fatalf("σκύλος: answer %q shown %q", q.Answer, q.Shown)
	}
	for _, w := range Words {
		for i, r := range []rune(w.Text) {
			if last := i == len([]rune(w.Text))-1; r == 'ς' && !last || r == 'σ' && last {
				t.Errorf("%q has the wrong sigma", w.Text)
			}
		}
	}
	// Every round needs both, from the first step where words can be read.
	for reached := StepIndex("ι"); reached < len(Steps); reached++ {
		g.Reached = reached
		for i := 0; i < 50; i++ {
			final, inside := 0, 0
			for _, q := range g.Round(LevelSigma) {
				if slices.Contains(q.Answer, "ς") {
					final++
				} else {
					inside++
				}
			}
			if final < 2 || inside < 2 {
				t.Fatalf("step %d: %d words with ς and %d without", reached, final, inside)
			}
		}
	}
}
