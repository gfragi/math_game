package game

import (
	"math/rand"
	"slices"

	"school_games/engine"
	"school_games/xmas"
)

// A review round mixes ReviewQuestions questions over the skills of a first
// grade term review: small sums, picture problems up to 9, everything else
// up to 10, and no subtraction. All questions are generated here; none are
// taken from a worksheet.

const ReviewQuestions = 10

// roundLength is how many questions a round of level m has.
func roundLength(m GameMode) int {
	if m == ModeXmas {
		return xmas.Jobs
	}
	if Units[unitOf(m)].Review {
		return ReviewQuestions
	}
	return RoundsPerGame
}

// savedStars scales a round's stars to the 0-5 that saves hold for every
// level, so 8 of 10 in a review counts as LevelPassStars.
func savedStars(stars, questions int) int { return stars * RoundsPerGame / questions }

// learnedLevels are the lesson levels the child has passed. A review never
// asks for an exercise the child has not learned yet.
func (s SaveData) learnedLevels() []GameMode {
	var out []GameMode
	for m := GameMode(0); m < NumModes; m++ {
		if engine.TestMode || s.LevelHighScores[int(m)] >= LevelPassStars {
			out = append(out, m)
		}
	}
	return out
}

// reviewSkill is one line of the review: the first learned of its exercises
// is asked. Round is the round index to generate for (it sets the
// difficulty); anyRound picks one at random.
type reviewSkill struct {
	Modes []GameMode
	Round int
	OK    func(Question) bool
}

const anyRound = -1

func problemUpTo9(q Question) bool {
	return q.OpSymbol == "+" && q.CorrectAnswer >= 5 && q.CorrectAnswer <= 9
}

func sumUpTo5(q Question) bool { return q.OpSymbol == "+" && q.CorrectAnswer <= 5 }

var (
	countSkill      = reviewSkill{Modes: []GameMode{ModeCount}, Round: 4} // 6 to 10
	numberWordSkill = reviewSkill{Modes: []GameMode{ModeNumberWord}, Round: anyRound}
	addSkill        = reviewSkill{Modes: []GameMode{ModeAdd}, Round: 0, OK: sumUpTo5}
)

// reviewSkills is the mix. The last line leans towards the world's own unit.
func reviewSkills(focus UnitID, learned []GameMode) []reviewSkill {
	skills := []reviewSkill{
		countSkill,
		numberWordSkill,
		{Modes: []GameMode{ModeNeighbours}, Round: anyRound},
		{Modes: []GameMode{ModeSymbols, ModeCompare}, Round: 0}, // with pictures
		{Modes: []GameMode{ModeBondsSmall}, Round: 4},
		{Modes: []GameMode{ModeMushroom, ModeBondsAll}, Round: anyRound},
		addSkill,
		{Modes: []GameMode{ModeColumn, ModeAdd}, Round: 0, OK: sumUpTo5},
		{Modes: []GameMode{ModePictureStory, ModeStory}, Round: anyRound, OK: problemUpTo9},
	}
	lean := reviewSkill{Modes: []GameMode{ModeSymbols, ModeCompare}, Round: 4} // numbers only
	switch {
	case focus == UnitNumbers10 && slices.Contains(learned, ModeBondsAll):
		lean = reviewSkill{Modes: []GameMode{ModeBondsAll}, Round: anyRound}
	case focus == UnitOperations10 && slices.Contains(learned, ModeAdd):
		lean = addSkill
	}
	return append(skills, lean)
}

// mode is the exercise the skill uses for this child, if any was learned.
// Number words have no lesson of their own: they come with counting.
func (r reviewSkill) mode(learned []GameMode) (GameMode, bool) {
	for _, m := range r.Modes {
		if slices.Contains(learned, m) || m == ModeNumberWord && slices.Contains(learned, ModeCount) {
			return m, true
		}
	}
	return 0, false
}

func (r reviewSkill) question(m GameMode, theme *Theme) Question {
	for {
		round := r.Round
		if round == anyRound {
			round = rand.Intn(RoundsPerGame)
		}
		if q := GenerateQuestion(m, round, theme); r.OK == nil || r.OK(q) {
			return q
		}
	}
}

// reviewRound builds a review round. Skills not learned yet are replaced by
// more questions on the learned ones.
func reviewRound(focus UnitID, learned []GameMode, theme *Theme) []Question {
	var usable []reviewSkill
	for _, sk := range reviewSkills(focus, learned) {
		if _, ok := sk.mode(learned); ok {
			usable = append(usable, sk)
		}
	}
	if len(usable) == 0 { // diamonds from replays, but nothing of this passed yet
		learned = []GameMode{ModeCount}
		usable = []reviewSkill{countSkill, numberWordSkill}
	}
	rand.Shuffle(len(usable), func(i, j int) { usable[i], usable[j] = usable[j], usable[i] })

	var qs []Question
	asked := map[string]bool{}
	for i := 0; i < ReviewQuestions; i++ {
		sk := usable[i%len(usable)]
		m, _ := sk.mode(learned)
		q := sk.question(m, theme)
		for try := 0; try < 30 && asked[FactKey(q)]; try++ {
			q = sk.question(m, theme)
		}
		asked[FactKey(q)] = true
		qs = append(qs, q)
	}
	rand.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
	return qs
}
