package game

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Per-question statistics for the parent/teacher view.
//
// Every answered question is recorded under a "fact key" that names exactly
// what was asked, so the view can show which number bonds, counts or
// comparisons a child finds hard. Everything stays in SaveData, which is kept
// only on the device (localStorage or a file in the home folder).
//
// Fact keys:
//   count:N        count N objects
//   bond:T:A       "T splits into A and ...?" (answer T-A), levels 2 and 3
//   ten:F          ten-frame with F filled, how many are missing (answer 10-F)
//   cmp:more:A:B   which is bigger, A or B (A < B)
//   cmp:less:A:B   which is smaller, A or B (A < B)
//   add:A:B        A + B (unit 2: addition, stories, mixed)
//   sub:M:S        M - S (unit 2: subtraction, fact families, stories, mixed)
//   sym:A:B        the symbol between A and B; wrong answers are Symbol* codes
//   before:N       the number just before N
//   after:N        the number just after N
//
// The other Unit 3 levels practise known facts, so they add to those: the
// mushroom records bond:T:A, column addition and picture stories add:A:B.

// RecentWindow is how many of the latest answers to a fact decide its colour,
// so a fact the child has since learned stops showing as a problem.
const RecentWindow = 5

// Answer grades, the same as the stars: 2 gold (1st try), 1 silver, 0 later.
const (
	GradeLater  = 0
	GradeSilver = 1
	GradeGold   = 2
)

type FactStat struct {
	Seen         int         `json:"seen"`                    // questions answered
	FirstTry     int         `json:"first_try"`               // answered right at the 1st try
	Wrong        int         `json:"wrong"`                   // wrong taps in total
	WrongAnswers map[int]int `json:"wrong_answers,omitempty"` // wrong number -> times tapped
	Recent       []int       `json:"recent,omitempty"`        // grades of the last RecentWindow answers, oldest first
}

// FactKey names the question so its result can be stored.
func FactKey(q Question) string {
	switch q.Mode {
	case ModeCount:
		return fmt.Sprintf("count:%d", q.CorrectAnswer)
	case ModeBondsSmall, ModeBondsAll, ModeMushroom:
		return fmt.Sprintf("bond:%d:%d", q.TargetTotal, q.PartA)
	case ModeFillTen:
		return fmt.Sprintf("ten:%d", q.PartA)
	case ModeCompare:
		a, b := q.CompareA, q.CompareB
		if a > b {
			a, b = b, a
		}
		dir := "less"
		if q.CompareIsMore {
			dir = "more"
		}
		return fmt.Sprintf("cmp:%s:%d:%d", dir, a, b)
	case ModeNumberWord:
		return fmt.Sprintf("word:%d", q.CorrectAnswer)
	case ModeSymbols:
		return fmt.Sprintf("sym:%d:%d", q.CompareA, q.CompareB)
	case ModeNeighbours:
		if q.Step == 0 {
			return fmt.Sprintf("before:%d", q.PartA)
		}
		return fmt.Sprintf("after:%d", q.PartA)
	case ModeFamilies:
		// "If 4 + 3 = 7, how much is 7 - 3?": TargetTotal is the 7
		return fmt.Sprintf("sub:%d:%d", q.TargetTotal, q.PartB)
	case ModeAdd, ModeSub, ModeStory, ModeMixed, ModeColumn, ModePictureStory:
		switch q.OpSymbol {
		case "+":
			return fmt.Sprintf("add:%d:%d", q.PartA, q.PartB)
		case "-":
			return fmt.Sprintf("sub:%d:%d", q.PartA, q.PartB)
		}
	}
	return ""
}

// RecordWrong notes a wrong tap on the current question.
func (s *SaveData) RecordWrong(q Question, answer int) {
	key := FactKey(q)
	if key == "" {
		return
	}
	if s.Facts == nil {
		s.Facts = make(map[string]FactStat)
	}
	f := s.Facts[key]
	f.Wrong++
	if f.WrongAnswers == nil {
		f.WrongAnswers = make(map[int]int)
	}
	f.WrongAnswers[answer]++
	s.Facts[key] = f
}

// RecordAnswered notes that the question was finally answered right.
func (s *SaveData) RecordAnswered(q Question) {
	key := FactKey(q)
	if key == "" {
		return
	}
	if s.Facts == nil {
		s.Facts = make(map[string]FactStat)
	}
	grade := GradeLater
	switch q.Attempts {
	case 0:
		grade = GradeGold
	case 1:
		grade = GradeSilver
	}
	f := s.Facts[key]
	f.Seen++
	if grade == GradeGold {
		f.FirstTry++
	}
	f.Recent = append(f.Recent, grade)
	if len(f.Recent) > RecentWindow {
		f.Recent = f.Recent[len(f.Recent)-RecentWindow:]
	}
	s.Facts[key] = f
}

// Tally sums a group of facts for one cell of the parent view.
type Tally struct {
	Seen         int
	FirstTry     int
	RecentSeen   int
	RecentGold   int
	WrongAnswers map[int]int
}

func (t *Tally) add(f FactStat) {
	t.Seen += f.Seen
	t.FirstTry += f.FirstTry
	t.RecentSeen += len(f.Recent)
	for _, g := range f.Recent {
		if g == GradeGold {
			t.RecentGold++
		}
	}
	for n, c := range f.WrongAnswers {
		if t.WrongAnswers == nil {
			t.WrongAnswers = make(map[int]int)
		}
		t.WrongAnswers[n] += c
	}
}

// Mastery levels shown as colours in the parent view.
type Mastery int

const (
	MasteryUnseen Mastery = iota
	MasteryStruggling
	MasteryAlmost
	MasterySecure
)

// Thresholds on the share of recent answers right at the 1st try.
// These are a first guess, to be tuned with real play.
const (
	SecureShare = 0.8
	AlmostShare = 0.5
)

func (t Tally) Mastery() Mastery {
	if t.RecentSeen == 0 {
		return MasteryUnseen
	}
	share := float64(t.RecentGold) / float64(t.RecentSeen)
	switch {
	case share >= SecureShare:
		return MasterySecure
	case share >= AlmostShare:
		return MasteryAlmost
	}
	return MasteryStruggling
}

// TopWrongAnswer is the wrong number tapped most often, if any was tapped twice.
func (t Tally) TopWrongAnswer() (int, bool) {
	best, bestCount := 0, 0
	for n, c := range t.WrongAnswers {
		if c > bestCount || (c == bestCount && n < best) {
			best, bestCount = n, c
		}
	}
	return best, bestCount >= 2
}

// BondTally merges both orders of a number bond: "7 = 3 + ?" and "7 = 4 + ?".
// small is the smaller part (0..total/2).
func (s SaveData) BondTally(total, small int) Tally {
	var t Tally
	t.add(s.Facts[fmt.Sprintf("bond:%d:%d", total, small)])
	if big := total - small; big != small {
		t.add(s.Facts[fmt.Sprintf("bond:%d:%d", total, big)])
	}
	return t
}

// TenFrameTally merges the ten-frame questions "3 filled" and "7 filled".
func (s SaveData) TenFrameTally(small int) Tally {
	var t Tally
	if small >= 1 {
		t.add(s.Facts[fmt.Sprintf("ten:%d", small)])
	}
	if big := 10 - small; big != small {
		t.add(s.Facts[fmt.Sprintf("ten:%d", big)])
	}
	return t
}

// AddTally merges a + b and b + a for the addition grid (small <= total/2).
func (s SaveData) AddTally(total, small int) Tally {
	var t Tally
	t.add(s.Facts[fmt.Sprintf("add:%d:%d", small, total-small)])
	if big := total - small; big != small {
		t.add(s.Facts[fmt.Sprintf("add:%d:%d", big, small)])
	}
	return t
}

// SubTally merges m - k and m - (m-k), the two subtractions of one fact family.
func (s SaveData) SubTally(minuend, small int) Tally {
	var t Tally
	t.add(s.Facts[fmt.Sprintf("sub:%d:%d", minuend, small)])
	if big := minuend - small; big != small {
		t.add(s.Facts[fmt.Sprintf("sub:%d:%d", minuend, big)])
	}
	return t
}

func (s SaveData) CountTally(n int) Tally {
	var t Tally
	t.add(s.Facts[fmt.Sprintf("count:%d", n)])
	return t
}

// CompareTally sums comparison questions. dir is "more" or "less"; maxGap>0
// keeps only pairs at most that far apart.
func (s SaveData) CompareTally(dir string, maxGap int) Tally {
	var t Tally
	for key, f := range s.Facts {
		parts := strings.Split(key, ":")
		if len(parts) != 4 || parts[0] != "cmp" {
			continue
		}
		if dir != "" && parts[1] != dir {
			continue
		}
		a, _ := strconv.Atoi(parts[2])
		b, _ := strconv.Atoi(parts[3])
		if maxGap > 0 && b-a > maxGap {
			continue
		}
		t.add(f)
	}
	return t
}

// Fact kinds (key prefixes) shown on each unit's page of the parent view.
var (
	Unit1Kinds = []string{"count", "word", "bond", "ten", "cmp"}
	Unit2Kinds = []string{"add", "sub"}
	Unit3Kinds = []string{"sym", "before", "after"}
)

// SymbolTally sums the comparisons whose right symbol is sym.
func (s SaveData) SymbolTally(sym int) Tally {
	var t Tally
	for key, f := range s.Facts {
		var a, b int
		if n, _ := fmt.Sscanf(key, "sym:%d:%d", &a, &b); n == 2 && symbolFor(a, b) == sym {
			t.add(f)
		}
	}
	return t
}

// NeighbourTally is one neighbour question; dir is "before" or "after".
func (s SaveData) NeighbourTally(dir string, n int) Tally {
	var t Tally
	t.add(s.Facts[fmt.Sprintf("%s:%d", dir, n)])
	return t
}

func keyIsKind(key string, kinds []string) bool {
	if len(kinds) == 0 {
		return true
	}
	kind, _, _ := strings.Cut(key, ":")
	for _, k := range kinds {
		if k == kind {
			return true
		}
	}
	return false
}

// HasFacts reports whether any per-question data of these kinds (all if none
// given) has been recorded yet.
func (s SaveData) HasFacts(kinds ...string) bool {
	for key := range s.Facts {
		if keyIsKind(key, kinds) {
			return true
		}
	}
	return false
}

// Weak is one fact the child should practise.
type Weak struct {
	Key   string
	Label string
	Tally Tally
}

// WeakestFacts returns up to n facts of these kinds (all if none given) that
// were answered at least twice and are not yet secure, worst first.
func (s SaveData) WeakestFacts(n int, kinds ...string) []Weak {
	var out []Weak
	for key, f := range s.Facts {
		if !keyIsKind(key, kinds) {
			continue
		}
		var t Tally
		t.add(f)
		if t.RecentSeen < 2 || t.Mastery() == MasterySecure {
			continue
		}
		out = append(out, Weak{Key: key, Label: FactLabel(key), Tally: t})
	}
	sort.Slice(out, func(i, j int) bool {
		si := float64(out[i].Tally.RecentGold) / float64(out[i].Tally.RecentSeen)
		sj := float64(out[j].Tally.RecentGold) / float64(out[j].Tally.RecentSeen)
		if si != sj {
			return si < sj
		}
		if out[i].Tally.RecentSeen != out[j].Tally.RecentSeen {
			return out[i].Tally.RecentSeen > out[j].Tally.RecentSeen
		}
		return out[i].Key < out[j].Key
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// FactLabel turns a fact key into the question as an adult would write it.
func FactLabel(key string) string {
	p := strings.Split(key, ":")
	num := func(i int) int {
		if i >= len(p) {
			return 0
		}
		v, _ := strconv.Atoi(p[i])
		return v
	}
	switch p[0] {
	case "count":
		return fmt.Sprintf("Μέτρηση %d αντικειμένων", num(1))
	case "word":
		if n := num(1); n >= 0 && n < len(numberWords) {
			return fmt.Sprintf("Η λέξη «%s»: ποιος αριθμός;", numberWords[n])
		}
	case "bond":
		return fmt.Sprintf("%d = %d + ?", num(1), num(2))
	case "ten":
		return fmt.Sprintf("Κουτί του 10: έχει %d, λείπουν ?", num(1))
	case "cmp":
		word := "μικρότερος"
		if len(p) > 1 && p[1] == "more" {
			word = "μεγαλύτερος"
		}
		return fmt.Sprintf("Ποιος είναι %s: %d ή %d;", word, num(2), num(3))
	case "sym":
		return fmt.Sprintf("Σύμβολο: %d ? %d", num(1), num(2))
	case "before":
		return fmt.Sprintf("Ποιος είναι πριν από το %d;", num(1))
	case "after":
		return fmt.Sprintf("Ποιος είναι μετά από το %d;", num(1))
	case "add":
		return fmt.Sprintf("%d + %d = ?", num(1), num(2))
	case "sub":
		return fmt.Sprintf("%d - %d = ?", num(1), num(2))
	}
	return key
}
