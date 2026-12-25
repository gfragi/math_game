package game

import (
	"fmt"
	"math/rand"
	"sort"

	"school_games/game/voice"
)

// Unit 3: practice up to 10. It continues Units 1 and 2 with exercises they
// lack: comparison symbols, neighbours, whole number families, column
// addition and picture problems.

// Symbol answers. The symbol keypad sends these instead of a number.
const (
	SymbolLess = iota
	SymbolEqual
	SymbolGreater
)

var symbolText = [3]string{"<", "=", ">"}

// symbolFor is the symbol that belongs between a and b.
func symbolFor(a, b int) int {
	switch {
	case a < b:
		return SymbolLess
	case a > b:
		return SymbolGreater
	}
	return SymbolEqual
}

// pictureStory is one word problem. Its objects are neuter plurals, and both parts
// are at least 2, so the shared number clips always fit.
type pictureStory struct {
	Object         string // which picture to draw
	Start, More    string // sentences with one number each
	VoiceA, VoiceB string // the words before and after the first number
}

var pictureStories = []pictureStory{
	{"apple", "Το καλάθι έχει %d μήλα.", "Βάζουμε άλλα %d.", voice.StoryAppleA, voice.StoryAppleB},
	{"balloon", "Ο Πάνος κρατά %d μπαλόνια.", "Παίρνει άλλα %d.", voice.StoryBalloonA, voice.StoryBalloonB},
	{"fish", "Η γυάλα έχει %d ψαράκια.", "Έρχονται άλλα %d.", voice.StoryFishA, voice.StoryFishB},
}

// numberWords are the numbers as a first grader reads and writes them.
var numberWords = [...]string{"μηδέν", "ένα", "δύο", "τρία", "τέσσερα", "πέντε", "έξι", "εφτά", "οχτώ", "εννιά", "δέκα"}

const mushroomBlanks = 3 // missing numbers per mushroom

func generatePracticeQuestion(q *Question, roundIndex int, theme *Theme) {
	switch q.Mode {
	case ModeSymbols:
		a, b := rand.Intn(11), rand.Intn(11)
		if rand.Intn(4) == 0 {
			b = a // the = sign has to come up often enough to be practised
		}
		q.CompareA, q.CompareB = a, b
		q.CorrectAnswer = symbolFor(a, b)
		q.ShowItems = roundIndex < 3 // then numbers only, until the child needs help
		q.Prompt = "Ποιο σύμβολο ταιριάζει ανάμεσα στους αριθμούς;"
		q.SubPrompt = fmt.Sprintf("Σύγκρινε το %d και το %d!", a, b)
		q.PromptVoice = []string{voice.SymbolPrompt}
		q.SubVoice = []string{voice.N(a), voice.And, voice.N(b)}

	case ModeNeighbours:
		n := rand.Intn(9) + 1 // 1..9, so both neighbours are on the 0-10 bar
		q.PartA = n
		q.Answers = []int{n - 1, n + 1}
		q.setStep(0)

	case ModeMushroom:
		total := 6 + roundIndex%5 // one mushroom for each of 6..10
		q.TargetTotal = total
		q.BlankRows = rand.Perm(total + 1)[:mushroomBlanks]
		sort.Ints(q.BlankRows)
		for _, part := range q.BlankRows {
			q.Answers = append(q.Answers, total-part)
		}
		q.setStep(0)

	case ModeColumn:
		maxTotal := 10
		if roundIndex < 2 {
			maxTotal = 5
		}
		setAddition(q, rand.Intn(maxTotal-1)+2, true)
		q.Prompt = fmt.Sprintf("Κάνε την πρόσθεση κάθετα: %d + %d", q.PartA, q.PartB)
		q.SubPrompt = "Γράψε το αποτέλεσμα κάτω από τη γραμμή!"
		q.PromptVoice = []string{voice.AddHowMany, voice.N(q.PartA), voice.Plus, voice.N(q.PartB)}
		q.SubVoice = []string{voice.ColumnSub}

	case ModeNumberWord:
		q.CorrectAnswer = rand.Intn(10) + 1
		q.Word = numberWords[q.CorrectAnswer]
		q.Prompt = "Ποιον αριθμό λέει η λέξη;"
		q.SubPrompt = "Διάβασε τη λέξη και πάτησε τον αριθμό!"
		q.PromptVoice = []string{voice.NumberWord}
		q.SubVoice = []string{voice.NumberWordSub}

	case ModePictureStory:
		st := pictureStories[rand.Intn(len(pictureStories))]
		partA := rand.Intn(5) + 2       // 2..6
		partB := rand.Intn(9-partA) + 2 // 2..10-partA
		setAdditionParts(q, partA, partB)
		q.Object = st.Object
		q.Prompt = fmt.Sprintf(st.Start+" "+st.More, partA, partB)
		q.SubPrompt = "Πόσα είναι όλα μαζί;"
		q.PromptVoice = []string{st.VoiceA, voice.N(partA), st.VoiceB, voice.N(partB)}
		q.SubVoice = []string{voice.AllTogether}
	}
}

// setStep asks for blank i of a question with several blanks.
func (q *Question) setStep(i int) {
	q.Step = i
	q.StepAttempts = 0
	q.CorrectAnswer = q.Answers[i]
	q.DisabledNumbers = make(map[int]bool)
	if q.Xmas != nil {
		q.setXmasStep()
		return
	}

	switch q.Mode {
	case ModeNeighbours:
		word, clip := "πριν από", voice.Before
		if i == 1 {
			word, clip = "μετά από", voice.After
		}
		q.Prompt = fmt.Sprintf("Ποιος αριθμός είναι ακριβώς %s το %d;", word, q.PartA)
		q.SubPrompt = "Βρες τους δύο γείτονες του αριθμού!"
		q.PromptVoice = []string{clip, voice.N(q.PartA)}
		q.SubVoice = []string{voice.NeighbourSub}
	case ModeMushroom:
		q.PartA = q.BlankRows[i]
		q.PartB = q.CorrectAnswer
		q.Prompt = fmt.Sprintf("Το %d χωρίζεται σε %d και ...;", q.TargetTotal, q.PartA)
		q.SubPrompt = "Συμπλήρωσε όλους τους αριθμούς που λείπουν!"
		q.PromptVoice = []string{voice.BondThe, voice.N(q.TargetTotal), voice.BondSplit, voice.N(q.PartA), voice.BondAnd}
		q.SubVoice = []string{voice.MushroomSub}
	}
}

// hasMoreSteps reports whether blanks remain after the current one.
func (q *Question) hasMoreSteps() bool { return q.Step+1 < len(q.Answers) }

// stepFact is the question as the parent view should record it: the current
// blank with only the wrong taps made on it.
func (q Question) stepFact() Question {
	if len(q.Answers) > 0 {
		q.Attempts = q.StepAttempts
	}
	return q
}

// setPracticeHint replaces the sub-prompt after a wrong answer.
func (q *Question) setPracticeHint(val int, theme *Theme) {
	switch q.Mode {
	case ModeSymbols:
		q.ShowItems = true
		q.SubPrompt = "Το ανοιχτό στόμα κοιτάζει τα περισσότερα. Αν είναι ίσα, βάζουμε το ίσον!"
		q.SubVoice = []string{voice.HintSymbol}
	case ModeNumberWord:
		q.ShowItems = true
		q.SubPrompt = fmt.Sprintf("Όχι %d! Διάβασε τη λέξη αργά και μέτρησε τις εικόνες!", val)
		q.SubVoice = []string{voice.No, voice.N(val), voice.HintNumberWord}
	case ModeNeighbours:
		q.SubPrompt = fmt.Sprintf("Όχι %d! Μέτρησε με τη σειρά πάνω στην κάμπια!", val)
		q.SubVoice = []string{voice.No, voice.N(val), voice.HintNeighbour}
	case ModeMushroom:
		q.SubPrompt = fmt.Sprintf("Σκέψου: πόσα θέλει το %d για να φτάσει το %d;", q.PartA, q.TargetTotal)
		q.SubVoice = []string{voice.HintBond2A, voice.N(q.PartA), voice.HintBond2B, voice.N(q.TargetTotal)}
	case ModeColumn:
		q.SubPrompt = fmt.Sprintf("Όχι %d! Μέτρησε όλα τα %s και από τις δύο ομάδες!", val, theme.ItemNamePlural)
		q.SubVoice = []string{voice.No, voice.N(val), voice.HintAddA, voice.Item(themeVoiceKey(theme), 2), voice.HintAddB}
	case ModePictureStory:
		q.SubPrompt = fmt.Sprintf("Όχι %d! Μέτρησέ τα όλα μαζί, ένα ένα!", val)
		q.SubVoice = []string{voice.No, voice.N(val), voice.HintAllTogether}
	}
}
