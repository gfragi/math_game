package game

import (
	"testing"

	"school_games/game/voice"
)

func TestUnit3OpensAfterUnit2(t *testing.T) {
	g := newTestGame(t, map[int]int{int(ModeStory): 5})
	unit3 := Units[UnitPractice10]
	finishRound(g, ModeMixed, 3)
	if g.isUnitUnlocked(unit3) {
		t.Fatal("3/5 on the last level of unit 2 must not open unit 3")
	}
	finishRound(g, ModeMixed, 4)
	if !g.isUnitUnlocked(unit3) || !g.justUnlockedLevel || unitOf(ModeMixed+1) != UnitPractice10 {
		t.Fatal("4/5 on the last level of unit 2 must open unit 3")
	}
	if g.isLevelUnlocked(ModeNeighbours) {
		t.Fatal("inside unit 3 the levels still open one by one")
	}
}

// Level numbers are save-file keys, so the older levels must keep theirs.
func TestOldLevelNumbersUnchanged(t *testing.T) {
	if ModeCount != 0 || ModeCompare != 4 || ModeAdd != 5 || ModeMixed != 9 || ModeSymbols != 10 {
		t.Fatal("a level number changed: existing progress would move to another level")
	}
}

func TestSymbolAnswers(t *testing.T) {
	seen := map[int]bool{}
	for i := 0; i < 500; i++ {
		q := GenerateQuestion(ModeSymbols, i%RoundsPerGame, Themes[ThemeForest])
		want := SymbolEqual
		if q.CompareA < q.CompareB {
			want = SymbolLess
		} else if q.CompareA > q.CompareB {
			want = SymbolGreater
		}
		if q.CorrectAnswer != want {
			t.Fatalf("%d ? %d: got %q", q.CompareA, q.CompareB, symbolText[q.CorrectAnswer])
		}
		seen[want] = true
	}
	if len(seen) != 3 {
		t.Fatal("all three symbols must come up")
	}
}

func TestStoryAndBlankAnswers(t *testing.T) {
	for i := 0; i < 500; i++ {
		s := GenerateQuestion(ModePictureStory, i%RoundsPerGame, Themes[ThemeForest])
		if s.PartA < 2 || s.PartB < 2 || s.PartA+s.PartB > 10 {
			t.Fatalf("story parts out of range: %q", s.Prompt)
		}
		q := GenerateQuestion(ModeMushroom, i%RoundsPerGame, Themes[ThemeForest])
		if len(q.Answers) != mushroomBlanks {
			t.Fatalf("mushroom has %d blanks", len(q.Answers))
		}
		for k := range q.Answers {
			q.setStep(k)
			if q.PartA+q.CorrectAnswer != q.TargetTotal {
				t.Fatalf("%q: answer %d", q.Prompt, q.CorrectAnswer)
			}
		}
		n := GenerateQuestion(ModeNeighbours, i%RoundsPerGame, Themes[ThemeForest])
		if n.Answers[0] != n.PartA-1 || n.Answers[1] != n.PartA+1 || n.Answers[0] < 0 || n.Answers[1] > voice.MaxNumber {
			t.Fatalf("neighbours of %d: %v", n.PartA, n.Answers)
		}
	}
}

// A question with two blanks gives one star, and each blank its own statistics.
func TestTwoBlanksGiveOneStar(t *testing.T) {
	g := newTestGame(t, nil)
	g.audio = testAudio()
	g.mode = ModeNeighbours
	q := Question{Mode: ModeNeighbours, PartA: 5, Answers: []int{4, 6}}
	q.setStep(0)
	g.question = q

	g.handleNumberInput(6, 6) // wrong for "before 5"
	g.handleNumberInput(4, 4)
	if g.successTimer != 0 || g.question.Step != 1 {
		t.Fatal("the first blank must lead to the second, not finish the question")
	}
	if g.question.DisabledNumbers[6] {
		t.Fatal("a number greyed out on one blank must be available on the next")
	}
	g.handleNumberInput(6, 6)
	if g.successTimer == 0 || g.totalSilverStars != 1 || g.totalGoldStars != 0 {
		t.Fatalf("one wrong tap in the question means one silver star, got %d gold %d silver", g.totalGoldStars, g.totalSilverStars)
	}
	if b, a := g.saveData.Facts["before:5"], g.saveData.Facts["after:5"]; b.FirstTry != 0 || b.Wrong != 1 || a.FirstTry != 1 {
		t.Fatalf("each blank keeps its own result: before %+v after %+v", b, a)
	}
}
