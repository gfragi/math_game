package game

import (
	"slices"
	"testing"

	"school_games/engine"
	"school_games/game/voice"
)

func allLessons() []GameMode {
	var out []GameMode
	for m := GameMode(0); m < NumModes; m++ {
		out = append(out, m)
	}
	return out
}

func countModes(qs []Question) map[GameMode]int {
	n := map[GameMode]int{}
	for _, q := range qs {
		n[q.Mode]++
	}
	return n
}

func TestReviewMix(t *testing.T) {
	base := map[GameMode]int{ModeCount: 1, ModeNumberWord: 1, ModeNeighbours: 1, ModeSymbols: 1,
		ModeBondsSmall: 1, ModeMushroom: 1, ModeAdd: 1, ModeColumn: 1, ModePictureStory: 1}
	lean := map[UnitID]GameMode{UnitNumbers10: ModeBondsAll, UnitOperations10: ModeAdd, UnitPractice10: ModeSymbols}
	for focus, extra := range lean {
		for i := 0; i < 100; i++ {
			got := countModes(reviewRound(focus, allLessons(), Themes[ThemeDino]))
			for m := GameMode(0); m <= ModeNumberWord; m++ {
				want := base[m]
				if m == extra {
					want++
				}
				if got[m] != want {
					t.Fatalf("focus %d: exercise %d comes up %d times, want %d", focus, m, got[m], want)
				}
			}
		}
	}
}

// Sums up to 5, problems up to 9, everything else up to 10, no subtraction.
func TestReviewDifficulty(t *testing.T) {
	for _, learned := range [][]GameMode{allLessons(), {ModeCount, ModeAdd, ModeSub, ModeStory, ModeMixed}} {
		for i := 0; i < 500; i++ {
			for _, q := range reviewRound(UnitID(i%3), learned, Themes[ThemePirate]) {
				if q.OpSymbol == "-" {
					t.Fatalf("subtraction in a review: %q", q.Prompt)
				}
				limit := 10
				switch q.Mode {
				case ModeAdd, ModeColumn:
					limit = 5
				case ModePictureStory, ModeStory:
					limit = 9
				case ModeCount:
					if q.CorrectAnswer < 6 {
						t.Fatalf("counting only %d", q.CorrectAnswer)
					}
				}
				if q.CorrectAnswer > limit {
					t.Fatalf("%q: answer %d is over %d", q.Prompt, q.CorrectAnswer, limit)
				}
			}
		}
	}
}

func TestReviewAsksOnlyWhatWasLearned(t *testing.T) {
	learned := SaveData{LevelHighScores: map[int]int{0: 5, 1: 4, 2: 3, 4: 4, 5: 4, 6: 5, 10: 2}}.learnedLevels()
	if !slices.Equal(learned, []GameMode{ModeCount, ModeBondsSmall, ModeCompare, ModeAdd, ModeSub}) {
		t.Fatalf("learned %v", learned)
	}
	for _, c := range [][]GameMode{learned, nil, {ModeSub}, {ModeFillTen}, {ModeNeighbours}} {
		for i := 0; i < 100; i++ {
			qs := reviewRound(UnitID(i%3), c, Themes[ThemeUnicorn])
			if len(qs) != ReviewQuestions {
				t.Fatalf("learned %v: %d questions", c, len(qs))
			}
			for _, q := range qs {
				starter := q.Mode == ModeCount || q.Mode == ModeNumberWord
				if !slices.Contains(c, q.Mode) && !starter {
					t.Fatalf("learned %v but asks exercise %d", c, q.Mode)
				}
			}
		}
	}
}

func TestReviewDoesNotRepeatAQuestion(t *testing.T) {
	for i := 0; i < 200; i++ {
		seen := map[string]bool{}
		for _, q := range reviewRound(UnitOperations10, allLessons(), Themes[ThemePirate]) {
			k := FactKey(q)
			if k == "" || seen[k] {
				t.Fatalf("%q comes twice or has no statistics", k)
			}
			seen[k] = true
		}
	}
}

func TestReviewStars(t *testing.T) {
	for stars, want := range map[int]int{0: 0, 5: 2, 7: 3, 8: 4, 9: 4, 10: 5} {
		if got := savedStars(stars, ReviewQuestions); got != want {
			t.Errorf("%d of 10 saves %d stars, want %d", stars, got, want)
		}
	}
	if savedStars(4, RoundsPerGame) != 4 {
		t.Error("lesson rounds must save their stars unchanged")
	}
	// A review played before rounds had 10 questions keeps its best score.
	g := newTestGame(t, map[int]int{int(ModeReviewDino): 5})
	finishRound(g, ModeReviewDino, 8)
	if g.saveData.LevelHighScores[int(ModeReviewDino)] != 5 || g.saveData.Diamonds != 8 {
		t.Errorf("best %d, diamonds %d", g.saveData.LevelHighScores[int(ModeReviewDino)], g.saveData.Diamonds)
	}
}

// A whole review round, answered right, through the real answer handling.
func TestReviewRoundScoresAndStatistics(t *testing.T) {
	g := newTestGame(t, map[int]int{int(ModeCount): 5, int(ModeAdd): 5})
	g.audio, g.voice = testAudio(), engine.NewNarrator(nil, nil)
	g.saveData.Diamonds = 45
	g.StartRound(ModeReviewPirate)
	if g.theme != Themes[ThemePirate] || g.unit != UnitReviewPirate || len(g.starGrades) != ReviewQuestions {
		t.Fatalf("theme %v unit %v, %d stars", g.theme.Name, g.unit, len(g.starGrades))
	}
	for g.currentRound = 0; g.currentRound < ReviewQuestions; g.currentRound++ {
		g.loadQuestion()
		for g.successTimer = 0; g.successTimer == 0; {
			g.handleNumberInput(g.question.CorrectAnswer, 0)
		}
	}
	g.onRoundComplete()
	if !g.saveData.HasFacts(Unit1Kinds...) || !g.saveData.HasFacts(Unit2Kinds...) {
		t.Error("the answers are missing from the parent statistics")
	}
	if g.saveData.LevelHighScores[int(ModeReviewPirate)] != 5 || g.saveData.TotalStars != 15 || g.saveData.Diamonds != 55 {
		t.Errorf("scores %v total %d diamonds %d", g.saveData.LevelHighScores, g.saveData.TotalStars, g.saveData.Diamonds)
	}
}

func TestNumberWords(t *testing.T) {
	for i := 0; i < 300; i++ {
		q := GenerateQuestion(ModeNumberWord, 0, Themes[ThemeForest])
		if q.CorrectAnswer < 1 || q.CorrectAnswer > 10 || q.Word != numberWords[q.CorrectAnswer] {
			t.Fatalf("%q means %d", q.Word, q.CorrectAnswer)
		}
		for _, k := range append(q.PromptVoice, q.SubVoice...) {
			if k == voice.N(q.CorrectAnswer) || q.ShowItems {
				t.Fatal("the question gives its answer away")
			}
		}
	}
}
