package game

import (
	"encoding/json"
	"image/color"
	"math"
	"sync"
	"testing"
)

// testAudio shares one audio manager: Ebitengine allows only one audio context.
var testAudio = sync.OnceValue(NewAudioManager)

func bondQ(total, given int) Question {
	return Question{Mode: ModeBondsAll, TargetTotal: total, PartA: given, PartB: total - given, CorrectAnswer: total - given}
}

// answer simulates the child tapping the wrong numbers, then the right one.
func answer(s *SaveData, q Question, wrong ...int) {
	for _, w := range wrong {
		s.RecordWrong(q, w)
		q.Attempts++
	}
	s.RecordAnswered(q)
}

func TestFactKeys(t *testing.T) {
	cases := map[string]Question{
		"count:7":      {Mode: ModeCount, CorrectAnswer: 7},
		"bond:7:3":     bondQ(7, 3),
		"ten:4":        {Mode: ModeFillTen, PartA: 4, PartB: 6},
		"cmp:more:3:8": {Mode: ModeCompare, CompareA: 8, CompareB: 3, CompareIsMore: true},
		"cmp:less:3:8": {Mode: ModeCompare, CompareA: 3, CompareB: 8},
	}
	for want, q := range cases {
		if got := FactKey(q); got != want {
			t.Errorf("FactKey = %q, want %q", got, want)
		}
	}
}

func TestBondTallyMergesBothOrdersAndColours(t *testing.T) {
	s := DefaultSaveData()
	answer(&s, bondQ(7, 3), 3)    // silver, tapped 3
	answer(&s, bondQ(7, 4))       // gold
	answer(&s, bondQ(7, 3), 3, 5) // later, tapped 3 again

	tl := s.BondTally(7, 3)
	if tl.RecentSeen != 3 || tl.RecentGold != 1 {
		t.Fatalf("got %d/%d, want 1/3", tl.RecentGold, tl.RecentSeen)
	}
	if tl.Mastery() != MasteryStruggling {
		t.Fatalf("1 of 3 should be struggling, got %v", tl.Mastery())
	}
	if n, ok := tl.TopWrongAnswer(); !ok || n != 3 {
		t.Fatalf("top wrong answer = %d,%v, want 3", n, ok)
	}
	if s.BondTally(7, 2).Mastery() != MasteryUnseen {
		t.Fatal("7 = 2 + 5 was never asked")
	}
}

func TestRecentWindowForgetsOldMistakes(t *testing.T) {
	s := DefaultSaveData()
	for i := 0; i < 4; i++ {
		answer(&s, bondQ(9, 4), 1)
	}
	for i := 0; i < RecentWindow; i++ {
		answer(&s, bondQ(9, 4))
	}
	tl := s.BondTally(9, 4)
	if tl.Mastery() != MasterySecure {
		t.Fatalf("5 recent golds should be secure, got %v", tl.Mastery())
	}
	if tl.Seen != 9 || tl.FirstTry != 5 {
		t.Fatalf("lifetime totals lost: %d seen, %d first try", tl.Seen, tl.FirstTry)
	}
}

func TestTenFrameAndCompareTallies(t *testing.T) {
	s := DefaultSaveData()
	answer(&s, Question{Mode: ModeFillTen, PartA: 5, PartB: 5})
	answer(&s, Question{Mode: ModeFillTen, PartA: 10, PartB: 0}, 1)
	if got := s.TenFrameTally(5).RecentSeen; got != 1 {
		t.Fatalf("5+5 counted %d times, want 1", got)
	}
	if got := s.TenFrameTally(0).RecentSeen; got != 1 {
		t.Fatalf("10+0 counted %d times, want 1", got)
	}

	answer(&s, Question{Mode: ModeCompare, CompareA: 6, CompareB: 7, CompareIsMore: false}, 7)
	answer(&s, Question{Mode: ModeCompare, CompareA: 1, CompareB: 9, CompareIsMore: true})
	if tl := s.CompareTally("less", 0); tl.RecentSeen != 1 || tl.RecentGold != 0 {
		t.Fatalf("less: %d/%d", tl.RecentGold, tl.RecentSeen)
	}
	if tl := s.CompareTally("", 2); tl.RecentSeen != 1 {
		t.Fatalf("close pairs: %d, want 1", tl.RecentSeen)
	}
}

func TestWeakestFactsOrderAndMinimum(t *testing.T) {
	s := DefaultSaveData()
	answer(&s, bondQ(8, 2), 5) // only once: too little to list
	answer(&s, bondQ(6, 1), 4)
	answer(&s, bondQ(6, 1), 4)
	answer(&s, bondQ(10, 3), 6)
	answer(&s, bondQ(10, 3))
	answer(&s, bondQ(5, 5))
	answer(&s, bondQ(5, 5))

	weak := s.WeakestFacts(5)
	if len(weak) != 2 || weak[0].Key != "bond:6:1" || weak[1].Key != "bond:10:3" {
		t.Fatalf("got %+v", weak)
	}
	if weak[0].Label != "6 = 1 + ?" {
		t.Fatalf("label %q", weak[0].Label)
	}
}

func TestOldSavesLoadWithoutFacts(t *testing.T) {
	var s SaveData
	if err := json.Unmarshal([]byte(`{"total_stars":12,"diamonds":9,"level_high_scores":{"0":5}}`), &s); err != nil {
		t.Fatal(err)
	}
	s = normalizeSave(s)
	if s.HasFacts() {
		t.Fatal("old save should have no facts")
	}
	answer(&s, bondQ(4, 1)) // must not panic on a nil map
	if !s.HasFacts() {
		t.Fatal("fact not recorded")
	}
}

func TestGameRecordsAnswers(t *testing.T) {
	g := newTestGame(t, nil)
	g.audio = testAudio()
	g.question = bondQ(7, 3)
	g.question.DisabledNumbers = map[int]bool{}
	g.handleNumberInput(3, 3)
	g.handleNumberInput(4, 4)
	f := g.saveData.Facts["bond:7:3"]
	if f.Seen != 1 || f.Wrong != 1 || f.WrongAnswers[3] != 1 || f.Recent[0] != GradeSilver {
		t.Fatalf("got %+v", f)
	}
}

func TestUnit2FactKeysAndTallies(t *testing.T) {
	cases := map[string]Question{
		"add:3:4": {Mode: ModeAdd, OpSymbol: "+", PartA: 3, PartB: 4, TargetTotal: 7, CorrectAnswer: 7},
		"sub:7:3": {Mode: ModeMixed, OpSymbol: "-", PartA: 7, PartB: 3, TargetTotal: 4, CorrectAnswer: 4},
		"sub:9:5": {Mode: ModeFamilies, OpSymbol: "-", PartA: 4, PartB: 5, TargetTotal: 9, CorrectAnswer: 4},
		"add:6:2": {Mode: ModeStory, OpSymbol: "+", PartA: 6, PartB: 2, TargetTotal: 8, CorrectAnswer: 8},
	}
	s := DefaultSaveData()
	for want, q := range cases {
		if got := FactKey(q); got != want {
			t.Errorf("FactKey = %q, want %q", got, want)
		}
		answer(&s, q, 1)
	}
	answer(&s, Question{Mode: ModeAdd, OpSymbol: "+", PartA: 4, PartB: 3, TargetTotal: 7, CorrectAnswer: 7})
	if tl := s.AddTally(7, 3); tl.RecentSeen != 2 || tl.RecentGold != 1 {
		t.Fatalf("3+4 and 4+3: %d/%d, want 1/2", tl.RecentGold, tl.RecentSeen)
	}
	if tl := s.SubTally(9, 4); tl.RecentSeen != 1 {
		t.Fatalf("9-5 should count in the 9-4/9-5 cell, got %d", tl.RecentSeen)
	}
	if !s.HasFacts(Unit2Kinds...) || s.HasFacts(Unit1Kinds...) {
		t.Fatal("unit filters wrong")
	}
	answer(&s, cases["sub:7:3"], 2)
	weak := s.WeakestFacts(3, Unit2Kinds...)
	if len(weak) != 1 || weak[0].Label != "7 - 3 = ?" {
		t.Fatalf("got %+v", weak)
	}
}

// The fraction in each parent-view cell must be readable on its background (WCAG AA).
func TestMasteryTextContrast(t *testing.T) {
	for m := MasteryUnseen; m <= MasterySecure; m++ {
		bg, _, ink := masteryPalette(m)
		if r := contrastRatio(ink, bg); r < 4.5 {
			t.Errorf("mastery %d: contrast %.2f:1 is below 4.5:1", m, r)
		}
		if r := contrastRatio(inkColor, bg); r < 4.5 {
			t.Errorf("mastery %d: label contrast %.2f:1 is below 4.5:1", m, r)
		}
	}
}

func TestAnswersAreSavedBeforeTheRoundEnds(t *testing.T) {
	g := newTestGame(t, nil)
	g.audio = testAudio()
	g.question = bondQ(8, 3)
	g.question.DisabledNumbers = map[int]bool{}
	g.handleNumberInput(5, 5)
	if got := LoadSave().Facts["bond:8:3"].Seen; got != 1 {
		t.Fatalf("saved seen = %d, want 1", got)
	}
}

// relLuminance is the WCAG 2 relative luminance of c.
func relLuminance(c color.RGBA) float64 {
	ch := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
}

// contrastRatio is the WCAG 2 contrast ratio between two colours (1 to 21).
func contrastRatio(a, b color.RGBA) float64 {
	la, lb := relLuminance(a), relLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}
