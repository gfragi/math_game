package glossa

import "strings"

// Sentences is our own list of short sentences, not taken from the textbook
// or any worksheet. Each has at least one of smallWords (the blank in
// LevelSmallWord) and no word twice (LevelSentence puts them in order; the
// capital and the full stop fix the first and last word).
var Sentences = []string{
	// Unit 2 letters
	"Ο Πάνος έχει ένα τρένο.",
	"Το κερί είναι στο πιάνο.",
	"Το παπί είναι στο νερό.",
	"Η Άννα έχει κότα και παπί.",
	"Ο Νάσος έχει πίτα και πατάτα.",
	"Η κότα είναι στο κάστρο.",
	"Η Κατερίνα έχει ένα πιάνο.",
	"Το σπίτι έχει πόρτα.",
	// Unit 3
	"Η γάτα είναι στο χαλί.",
	"Το λεμόνι είναι κίτρινο.",
	"Η Μαρία έχει μήλο και γάλα.",
	"Ο Μιχάλης έχει μία χελώνα.",
	"Το γάλα είναι ζεστό.",
	"Η καμήλα έχει νερό.",
	"Ο λύκος είναι στη σπηλιά.",
	// Unit 4
	"Ο σκύλος έχει ένα ξύλο.",
	"Το ψάρι είναι στη βάρκα.",
	"Ο Φώτης έχει ψωμί και τυρί.",
	"Η Δάφνη έχει ένα κουτί.",
	"Το δώρο είναι στο κουτί.",
	// Unit 5
	"Το παιδί έχει μία μπάλα.",
	"Ο πειρατής έχει ένα κλειδί.",
	"Η μπανάνα είναι κίτρινη.",
	"Η ντομάτα είναι κόκκινη.",
	// Unit 6
	"Η τσάντα είναι κόκκινη.",
	"Το αυτοκίνητο είναι μπλε.",
	"Το αυγό είναι στη φωλιά.",
}

// smallWords are the choices of LevelSmallWord.
var smallWords = []string{"έχει", "είναι", "και"}

// sightWords are read as whole words long before their letters and sounds
// are taught, so they never make a sentence too hard.
var sightWords = map[string]bool{
	"έχει": true, "είναι": true, "και": true, "ο": true, "η": true, "το": true, "στη": true,
}

// sentenceSteps lists the steps a sentence needs, sight words left out.
func sentenceSteps(s string) []string {
	var out []string
	for _, w := range strings.Fields(strings.TrimSuffix(s, ".")) {
		if !sightWords[strings.ToLower(w)] {
			out = append(out, Graphemes(w)...)
		}
	}
	return out
}

// SentenceDecodable reports whether a class at step reached can read s.
func SentenceDecodable(s string, reached int) bool {
	for _, st := range sentenceSteps(s) {
		if i := StepIndex(st); i < 0 || i > reached {
			return false
		}
	}
	return true
}

func isSmallWord(w string) bool {
	for _, s := range smallWords {
		if w == s {
			return true
		}
	}
	return false
}

// sentenceRound returns the sentences the class can read, those with the
// round's focus first.
func (g *Generator) sentenceRound() []string {
	var fresh, older []string
	for _, s := range Sentences {
		if !SentenceDecodable(s, g.Reached) {
			continue
		}
		if g.practises(sentenceSteps(s)) {
			fresh = append(fresh, s)
		} else {
			older = append(older, s)
		}
	}
	return mixFocus(g, fresh, older)
}

func (g *Generator) sentenceQuestion(level Level, s string) Question {
	q := Question{Level: level, Full: strings.Fields(s)}
	q.Shown = append([]string(nil), q.Full...)
	if level == LevelSmallWord {
		var at []int
		for i, w := range q.Full {
			if isSmallWord(w) {
				at = append(at, i)
			}
		}
		i := at[g.Rand.Intn(len(at))]
		q.Shown[i] = ""
		q.Answer = []string{q.Full[i]}
		q.Keys = smallWords
		return q
	}
	for i := range q.Shown {
		q.Shown[i] = ""
	}
	q.Answer = q.Full
	q.Keys = append([]string(nil), q.Full...)
	for try := 0; try < 10; try++ { // never hand the sentence over already in order
		g.Rand.Shuffle(len(q.Keys), func(i, j int) { q.Keys[i], q.Keys[j] = q.Keys[j], q.Keys[i] })
		if strings.Join(q.Keys, " ") != s {
			break
		}
	}
	return q
}

var dropAccent = strings.NewReplacer(
	"ά", "α", "έ", "ε", "ή", "η", "ί", "ι", "ό", "ο", "ύ", "υ", "ώ", "ω", "ΐ", "ϊ", "ΰ", "ϋ")

// accentAt is the position of a word's only accent, or -1.
func accentAt(word string) int {
	at := -1
	for i, l := range letters(word) {
		if dropAccent.Replace(l) != l {
			if at >= 0 {
				return -1
			}
			at = i
		}
	}
	return at
}

// AccentTap turns a tap on letter i into the position it means: either
// letter of ού, εί... stands for the whole sound, whose accent is on the
// second one. ok is false for consonants, which are never a guess.
func (q Question) AccentTap(i int) (pos int, ok bool) {
	if i < 0 || i >= len(q.Full) || !isVowel(q.Full[i]) {
		return 0, false
	}
	d := inDigraph(q.Word.Text)
	if d[i] && i+1 < len(d) && d[i+1] && digraphs[baseLetter(q.Full[i])+baseLetter(q.Full[i+1])] {
		return i + 1, true
	}
	return i, true
}
