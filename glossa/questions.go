package glossa

import (
	"math/rand"
	"strconv"
	"strings"
	"unicode"
)

// Level is one Γλώσσα level: letters and words first, then sentences. Level
// numbers are save-file keys, so new levels go at the end.
type Level int

const (
	LevelFindLetter      Level = iota // tap every τ/Τ in a grid
	LevelFirstLetter                  // picture → its first letter
	LevelMissingSyllable              // picture + word with the first or last syllable blank
	LevelMissingLetter                // picture + word with one letter blank
	LevelSpellWord                    // picture + blanks → type the whole word
	LevelAccent                       // picture + word without its accent → tap the vowel
	LevelArticle                      // picture + word → ο, η or το
	LevelSmallWord                    // sentence with έχει, είναι or και missing
	LevelSentence                     // put the words of a sentence in order
	LevelSigma                        // picture + word without its sigmas → σ or ς
	NumLevels
)

// LevelInfo is what the level-select screen shows.
type LevelInfo struct {
	Title, Desc string
}

var Levels = [NumLevels]LevelInfo{
	{"Βρες το γράμμα", "Πάτα όλα τα ίδια γράμματα"},
	{"Πρώτο γράμμα", "Με ποιο γράμμα αρχίζει;"},
	{"Συλλαβούλες", "Συμπλήρωσε τη συλλαβή"},
	{"Λείπει ένα γράμμα", "Βρες το γράμμα που λείπει"},
	{"Γράψε τη λέξη", "Γράψε τη λέξη της εικόνας"},
	{"Βάλε τον τόνο", "Πάτα το γράμμα που θέλει τόνο"},
	{"Ο, η ή το;", "Βάλε το σωστό άρθρο"},
	{"Μικρές λέξεις", "Συμπλήρωσε: έχει, είναι, και"},
	{"Φτιάξε την πρόταση", "Βάλε τις λέξεις στη σειρά"},
	{"σ ή ς;", "Βάλε το σωστό σίγμα"},
}

// QuestionsPerRound matches the math game (RoundsPerGame).
const QuestionsPerRound = 5

// Question is one screen of a round.
//
// Keyboard levels: Shown holds the word's letters as displayed (with
// accents); a blank is "". Answer holds the keys to press for the blanks,
// in order: lowercase, no accent, σ for ς. Keys is the letter bar.
//
// LevelFindLetter: Grid holds the letters shown, IsTarget marks the ones to
// tap, Target is the lowercase letter asked for.
type Question struct {
	Level    Level
	Word     Word
	Target   string
	Grid     []string
	IsTarget []bool
	Shown    []string
	Answer   []string
	Keys     []string

	// Full is what Shown looks like once solved. Nil means the word's letters.
	// LevelArticle and the sentence levels hold whole words in Full, Shown,
	// Answer and Keys. LevelAccent has no Keys: Answer is the position of the
	// accented letter, as a number. LevelSigma keeps σ and ς apart in Answer
	// and Keys.
	Full []string

	Xmas bool // a job of the Christmas round (xmas.go), with its own prompts
}

// Steps lists the letters and sounds the question practises.
func (q Question) Steps() []string {
	if q.Level == LevelSmallWord || q.Level == LevelSentence {
		return sentenceSteps(strings.Join(q.Full, " "))
	}
	return Graphemes(q.Word.Text)
}

// WholeWords reports whether the level's pieces are words, not letters.
func (l Level) WholeWords() bool { return l >= LevelArticle && l <= LevelSentence }

// HasPicture reports whether the level shows a word's picture.
func (l Level) HasPicture() bool {
	return l != LevelFindLetter && l != LevelSmallWord && l != LevelSentence
}

// Prompt is the instruction line for the question.
func (q Question) Prompt() string {
	if q.Xmas {
		return q.xmasPrompt()
	}
	switch q.Level {
	case LevelFindLetter:
		return "Πάτα όλα τα " + strings.ToUpper(q.Target) + " και " + q.Target + "!"
	case LevelFirstLetter:
		return "Με ποιο γράμμα αρχίζει;"
	case LevelMissingSyllable:
		return "Ποια συλλαβή λείπει;"
	case LevelMissingLetter:
		return "Ποιο γράμμα λείπει;"
	case LevelAccent:
		return "Πού μπαίνει ο τόνος;"
	case LevelArticle:
		return "Ταιριάζει ο, η ή το;"
	case LevelSmallWord:
		return "Ποια λέξη λείπει;"
	case LevelSentence:
		return "Βάλε τις λέξεις στη σειρά!"
	case LevelSigma:
		return "Ταιριάζει σ ή ς;"
	default:
		return "Γράψε τη λέξη!"
	}
}

// Hint is shown after the first mistake (the silver-star try).
func (q Question) Hint() string {
	switch q.Level {
	case LevelFindLetter:
		return "Ψάξε και τα κεφαλαία και τα μικρά!"
	case LevelFirstLetter:
		return "Πες τη λέξη αργά: ποιος είναι ο πρώτος ήχος;"
	case LevelMissingSyllable:
		return "Χώρισε τη λέξη σε συλλαβές: " + Syllables(q.Word.Text)
	case LevelAccent:
		return "Φώναξε τη λέξη: ποιο κομμάτι ακούγεται πιο δυνατά;"
	case LevelArticle:
		return "Πες και τα τρία μπροστά από τη λέξη: ποιο ακούγεται σωστό;"
	case LevelSmallWord:
		return "Διάβασε την πρόταση με κάθε λέξη: ποια ταιριάζει;"
	case LevelSentence:
		return "Η πρώτη λέξη έχει κεφαλαίο και η τελευταία έχει τελεία!"
	case LevelSigma:
		return "Το ς μπαίνει μόνο στο τέλος της λέξης!"
	default:
		return "Πες τη λέξη αργά, γράμμα γράμμα."
	}
}

// alphabet is the order of the letter bar.
const alphabet = "αβγδεζηθικλμνξοπρστυφχψω"

const vowels = "αεηιουω"

// Keys returns the letter bar for a class that has reached step reached:
// single letters only, in alphabetical order.
func Keys(reached int) []string {
	known := map[string]bool{}
	for i := 0; i <= reached && i < len(Steps); i++ {
		for _, r := range Steps[i] {
			known[string(r)] = true
		}
	}
	var keys []string
	for _, r := range alphabet {
		if known[string(r)] {
			keys = append(keys, string(r))
		}
	}
	return keys
}

// Key is the letter-bar key for a typed or displayed letter.
func Key(s string) string { return baseLetter(s) }

// baseLetter turns a displayed letter into its key: lowercase, no accent,
// σ for ς.
func baseLetter(s string) string {
	return stripAccent.Replace(strings.ToLower(strings.NewReplacer("ϊ", "ι", "ΐ", "ι", "ϋ", "υ", "ΰ", "υ").Replace(s)))
}

func letters(word string) []string {
	var out []string
	for _, r := range word {
		out = append(out, string(r))
	}
	return out
}

func isVowel(s string) bool { return strings.Contains(vowels, baseLetter(s)) }

// inDigraph reports which letter positions belong to a digraph; those are
// not blanked alone (half of μπ or ου is not a fair question).
func inDigraph(word string) []bool {
	ls := letters(strings.ToLower(word))
	out := make([]bool, len(ls))
	for i := 0; i+1 < len(ls); i++ {
		if digraphs[stripAccent.Replace(ls[i]+ls[i+1])] && ls[i+1] != "ϊ" && ls[i+1] != "ΐ" {
			out[i], out[i+1] = true, true
			i++
		}
	}
	return out
}

// Syllables gives a simple syllable split for hints: a break before each
// consonant that follows a vowel. It is right for the CV words the early
// levels use; it is only a hint, never checked.
func Syllables(word string) string {
	ls := letters(word)
	var b strings.Builder
	for i, l := range ls {
		if i > 0 && i+1 < len(ls) && !isVowel(l) && isVowel(ls[i-1]) {
			b.WriteString("-")
		}
		b.WriteString(l)
	}
	return b.String()
}

// Generator builds rounds without repeating a word inside a round.
//
// Focus picks what a round practises. With FocusNewest (the zero value)
// words with the class's newest sound come first. With FocusRange, a
// station of the train: about FocusShare of the questions use a step from
// FocusFirst..FocusLast, the rest are review. With FocusAll every known
// word is equally likely.
type Generator struct {
	Rand       *rand.Rand
	Reached    int // index into Steps
	Focus      FocusMode
	FocusFirst int
	FocusLast  int
}

// FocusMode: see Generator.
type FocusMode int

const (
	FocusNewest FocusMode = iota
	FocusRange
	FocusAll
)

// FocusShare is how many questions of a round use the station's letters
// when Focus is FocusRange; the rest of the round is review.
const FocusShare = 3

// inFocus reports whether step i is one the round should practise.
func (g *Generator) inFocus(i int) bool {
	return i >= g.FocusFirst && i <= g.FocusLast && i <= g.Reached
}

// focusLetters are the single letters of the focus range the class knows.
func (g *Generator) focusLetters() []string {
	var out []string
	for i := g.FocusFirst; i <= g.FocusLast && i <= g.Reached && i < len(Steps); i++ {
		if len([]rune(Steps[i])) == 1 {
			out = append(out, Steps[i])
		}
	}
	return out
}

// target is the letter a find-letter or missing-letter question leans on.
func (g *Generator) target() string {
	switch g.Focus {
	case FocusRange:
		if ls := g.focusLetters(); len(ls) > 0 {
			return ls[g.Rand.Intn(len(ls))]
		}
	case FocusAll:
		if ks := Keys(g.Reached); len(ks) > 0 {
			return ks[g.Rand.Intn(len(ks))]
		}
	}
	return g.newest()
}

func (g *Generator) newest() string {
	for i := g.Reached; i >= 0; i-- {
		if len([]rune(Steps[i])) == 1 {
			return Steps[i]
		}
	}
	return "α"
}

// practises reports whether text made of these steps fits the round's focus.
func (g *Generator) practises(steps []string) bool {
	for _, st := range steps {
		switch g.Focus {
		case FocusRange:
			if g.inFocus(StepIndex(st)) {
				return true
			}
		case FocusAll:
			return true
		default:
			if st == Steps[g.Reached] {
				return true
			}
		}
	}
	return false
}

// candidates returns decodable words passing ok, newest-sound words first
// in a shuffled order so rounds favour what the class is learning now.
func (g *Generator) candidates(ok func(Word) bool) []Word {
	var fresh, older []Word
	for _, w := range Words {
		if !Decodable(w.Text, g.Reached) || !ok(w) {
			continue
		}
		if g.practises(Graphemes(w.Text)) {
			fresh = append(fresh, w)
		} else {
			older = append(older, w)
		}
	}
	return mixFocus(g, fresh, older)
}

// mixFocus shuffles and joins the two groups, so that the first
// QuestionsPerRound items are the round.
func mixFocus[T any](g *Generator, fresh, older []T) []T {
	g.Rand.Shuffle(len(fresh), func(i, j int) { fresh[i], fresh[j] = fresh[j], fresh[i] })
	g.Rand.Shuffle(len(older), func(i, j int) { older[i], older[j] = older[j], older[i] })
	if g.Focus == FocusRange && len(fresh) > FocusShare && len(older) > 0 {
		// Station items first, then review, then the rest: a round takes
		// the first QuestionsPerRound.
		review := min(QuestionsPerRound-FocusShare, len(older))
		out := append([]T(nil), fresh[:FocusShare]...)
		out = append(out, older[:review]...)
		out = append(out, fresh[FocusShare:]...)
		return append(out, older[review:]...)
	}
	return append(fresh, older...)
}

// Round builds QuestionsPerRound questions for a level. If too few words
// fit, words repeat rather than the round coming up short.
func (g *Generator) Round(level Level) []Question {
	if level == LevelSmallWord || level == LevelSentence {
		if ss := g.sentenceRound(); len(ss) > 0 {
			qs := make([]Question, QuestionsPerRound)
			for i := range qs {
				qs[i] = g.sentenceQuestion(level, ss[i%len(ss)])
			}
			return qs
		}
	}
	var words []Word
	if level != LevelFindLetter && level != LevelSmallWord && level != LevelSentence {
		words = g.wordsFor(level)
	}
	if len(words) == 0 {
		// Very early in the year no word may be decodable yet: practise
		// finding letters instead of crashing on an empty list.
		qs := make([]Question, QuestionsPerRound)
		for i := range qs {
			qs[i] = g.findLetter(i)
		}
		return qs
	}
	qs := make([]Question, QuestionsPerRound)
	for i := range qs {
		qs[i] = g.wordQuestion(level, words[i%len(words)])
	}
	return qs
}

// wordsFor lists the words a level can use at the class's step.
func (g *Generator) wordsFor(level Level) []Word {
	if level == LevelSigma {
		return g.sigmaWords()
	}
	var ok func(Word) bool
	switch level {
	case LevelMissingSyllable:
		ok = func(w Word) bool { return hasOpenLastSyllable(w) || hasOpenFirstSyllable(w) }
	case LevelAccent:
		ok = func(w Word) bool { return accentAt(w.Text) >= 0 }
	case LevelSpellWord:
		ok = func(w Word) bool { return len(letters(w.Text)) <= 6 }
	default:
		ok = func(Word) bool { return true }
	}
	words := g.candidates(ok)
	if len(words) == 0 && level != LevelAccent {
		words = g.candidates(func(Word) bool { return true })
	}
	return words
}

// sigmaWords mixes words that end in ς with words that have only σ, so a
// round needs both answers. It is empty until the class has reached σ.
func (g *Generator) sigmaWords() []Word {
	final := g.candidates(func(w Word) bool { return strings.HasSuffix(w.Text, "ς") })
	inside := g.candidates(func(w Word) bool {
		return strings.Contains(w.Text, "σ") && !strings.HasSuffix(w.Text, "ς")
	})
	var out []Word
	for i := 0; i < max(len(final), len(inside)); i++ {
		if i < len(final) {
			out = append(out, final[i])
		}
		if i < len(inside) {
			out = append(out, inside[i])
		}
	}
	n := min(QuestionsPerRound, len(out)) // the round itself, in no pattern
	g.Rand.Shuffle(n, func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// hasOpenLastSyllable: the word ends vowel + consonant + vowel, so the last
// syllable is a clear consonant-vowel pair (σπί-τι, κό-τα).
func hasOpenLastSyllable(w Word) bool {
	ls := letters(w.Text)
	n := len(ls)
	if n < 3 || !isVowel(ls[n-1]) || isVowel(ls[n-2]) || !isVowel(ls[n-3]) {
		return false
	}
	d := inDigraph(w.Text)
	return !d[n-1] && !d[n-2] && !d[n-3]
}

// hasOpenFirstSyllable: the word starts consonant + vowel + consonant +
// vowel, so the first syllable is a clear pair too (κα-ρό-το, but not πόρ-τα).
func hasOpenFirstSyllable(w Word) bool {
	ls := letters(w.Text)
	if len(ls) < 4 || isVowel(ls[0]) || !isVowel(ls[1]) || isVowel(ls[2]) || !isVowel(ls[3]) {
		return false
	}
	d := inDigraph(w.Text)
	return !d[0] && !d[1] && !d[2]
}

func (g *Generator) wordQuestion(level Level, w Word) Question {
	q := Question{Level: level, Word: w, Keys: Keys(g.Reached)}
	ls := letters(w.Text)
	q.Shown = append([]string(nil), ls...)
	blank := func(i int) {
		q.Answer = append(q.Answer, baseLetter(ls[i]))
		q.Shown[i] = ""
	}
	switch level {
	case LevelFirstLetter:
		blank(0)
	case LevelMissingSyllable:
		first, last := hasOpenFirstSyllable(w), hasOpenLastSyllable(w)
		if first && (!last || g.Rand.Intn(2) == 0) {
			blank(0)
			blank(1)
		} else {
			blank(len(ls) - 2)
			blank(len(ls) - 1)
		}
	case LevelAccent:
		q.Keys = nil
		q.Full = ls
		if at := accentAt(w.Text); at >= 0 {
			q.Shown[at] = dropAccent.Replace(ls[at])
			q.Answer = []string{strconv.Itoa(at)}
		}
	case LevelArticle:
		q.Full = []string{w.Article, w.Text}
		q.Shown = []string{"", w.Text}
		q.Answer = []string{w.Article}
		q.Keys = []string{"ο", "η", "το"}
	case LevelSigma:
		q.Full = ls
		q.Keys = []string{"σ", "ς"}
		for i, l := range ls {
			if l == "σ" || l == "ς" {
				q.Shown[i] = ""
				q.Answer = append(q.Answer, l)
			}
		}
	case LevelMissingLetter:
		d := inDigraph(w.Text)
		lean := g.target()
		var pick, preferred []int
		for i, l := range ls {
			if d[i] || !unicode.IsLetter([]rune(l)[0]) {
				continue
			}
			pick = append(pick, i)
			if baseLetter(l) == lean {
				preferred = append(preferred, i)
			}
		}
		if len(preferred) > 0 && g.Rand.Intn(3) > 0 {
			pick = preferred
		}
		if len(pick) == 0 {
			pick = []int{0}
		}
		blank(pick[g.Rand.Intn(len(pick))])
	default: // LevelSpellWord
		for i := range ls {
			blank(i)
		}
	}
	return q
}

func (g *Generator) findLetter(i int) Question {
	keys := Keys(g.Reached)
	target := g.target()
	if i%2 == 1 && len(keys) > 1 { // mix in older letters as review
		target = keys[g.Rand.Intn(len(keys))]
	}
	var others []string
	for _, k := range keys {
		if k != target {
			others = append(others, k)
		}
	}
	if len(others) == 0 {
		others = []string{"α", "ο", "ε"}
	}
	q := Question{Level: LevelFindLetter, Target: target}
	const cells, targets = 12, 4
	for c := 0; c < cells; c++ {
		letter, isT := others[g.Rand.Intn(len(others))], false
		if c < targets {
			letter, isT = target, true
			if target == "σ" && c == targets-1 {
				letter = "ς" // final sigma counts as σ, as on her Σ, σ, ς sheet
			}
		}
		if letter != "ς" && g.Rand.Intn(2) == 0 {
			letter = strings.ToUpper(letter)
		}
		q.Grid = append(q.Grid, letter)
		q.IsTarget = append(q.IsTarget, isT)
	}
	g.Rand.Shuffle(cells, func(a, b int) {
		q.Grid[a], q.Grid[b] = q.Grid[b], q.Grid[a]
		q.IsTarget[a], q.IsTarget[b] = q.IsTarget[b], q.IsTarget[a]
	})
	return q
}
