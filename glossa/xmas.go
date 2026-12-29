package glossa

import (
	"slices"
	"strings"

	"school_games/xmas"
)

// The Christmas round: the usual exercises with Christmas words, on the
// story of package xmas. Words and sentences are our own choice.

// XmasPicture is the prefix of a Word.Picture that package xmasart draws.
const XmasPicture = "xmas:"

// XmasWords are kept out of Words, so they come up only in this round. Those
// with an emoji are in Words too and share its picture and clip.
var XmasWords = []Word{
	{"αστέρι", "το", "xmas:star"},
	{"κερί", "το", "🕯️"},
	{"σπίτι", "το", "🏠"},
	{"κάστανο", "το", "xmas:chestnut"},
	{"τρένο", "το", "🚆"},
	{"κάρτα", "η", "xmas:card"},
	{"σάκος", "ο", "xmas:sack"},
	{"έλατο", "το", "xmas:tree"},
	{"χιόνι", "το", "❄️"},
	{"έλκηθρο", "το", "xmas:sleigh"},
	{"μελομακάρονο", "το", "xmas:cookie"},
	{"δώρο", "το", "🎁"},
	{"καράβι", "το", "xmas:ship"},
	{"τάρανδος", "ο", "xmas:reindeer"},
	{"βασιλόπιτα", "η", "xmas:cake"},
	{"στολίδι", "το", "xmas:ornament"},
	{"ξωτικό", "το", "xmas:elf"},
	{"χιονάνθρωπος", "ο", "xmas:snowman"},
	{"καμπάνα", "η", "🔔"},
	{"κάλαντα", "τα", "xmas:carols"},
	{"κουραμπιές", "ο", "xmas:kourabies"},
	{"άγγελος", "ο", "👼"},
	{"κάλτσα", "η", "xmas:sock"},
}

// XmasSentences are put in order (LevelSentence). No sentence has a word twice.
var XmasSentences = []string{
	// Unit 2 letters
	"Το κερί είναι στο σπίτι.",
	"Το αστέρι είναι κίτρινο.",
	"Το κεράκι είναι κόκκινο.",
	"Το σπίτι έχει ένα κερί.",
	"Ο Νίκος έχει ένα κόκκινο κερί.",
	"Ο σάκος έχει ένα τρενάκι.",
	// Unit 3
	"Το αστέρι είναι στο έλατο.",
	"Το έλατο έχει ένα αστέρι.",
	"Το χιόνι είναι άσπρο.",
	"Το έλκηθρο είναι στο χιόνι.",
	// Unit 4
	"Το δώρο είναι στον σάκο.",
	"Το ξωτικό έχει κόκκινο σκούφο.",
	"Ο τάρανδος έχει κόκκινη μύτη.",
	"Το καράβι έχει φωτάκια.",
	// Unit 5
	"Τα παιδιά λένε τα κάλαντα.",
	"Το παιδί έχει ένα δώρο.",
	"Η καμπάνα είναι στο χωριό.",
	"Η γιαγιά έχει μελομακάρονα και κουραμπιέδες.",
	// Unit 6
	"Η κάλτσα είναι στο τζάκι.",
	"Το τζάκι είναι ζεστό.",
}

// xmasSpellMax is the longest word a child is asked to build.
const xmasSpellMax = 8

// xmasPlan is the exercise of each job, the ones with the fewest words first
// so they choose before the others.
var xmasPlan = [xmas.Jobs]Level{
	LevelSentence, LevelSentence,
	LevelSpellWord, LevelSpellWord,
	LevelAccent, LevelAccent,
	LevelFirstLetter, LevelFirstLetter,
	LevelArticle, LevelArticle,
}

// xmasFits reports whether the class can do this exercise with the word.
// The child reads the word only to build it or to accent it; otherwise the
// picture and the voice are enough.
func (g *Generator) xmasFits(level Level, w Word) bool {
	switch level {
	case LevelSpellWord:
		return Decodable(w.Text, g.Reached) && len(letters(w.Text)) <= xmasSpellMax
	case LevelAccent:
		return Decodable(w.Text, g.Reached) && accentAt(w.Text) >= 0
	case LevelFirstLetter:
		return slices.Contains(Keys(g.Reached), baseLetter(letters(w.Text)[0])) && !inDigraph(w.Text)[0]
	case LevelArticle:
		return w.Article != "τα"
	}
	return false
}

// xmasKey names a job, to tell what the last round asked.
func xmasKey(level Level, text string) string { return string(rune('a'+int(level))) + ":" + text }

// XmasRound builds the ten jobs of a Christmas round. No job of the last
// round (seen) comes back while there are others, and a word comes twice in
// a round only when the class can read too few. Exercises nothing fits yet
// become «find the letter».
func (g *Generator) XmasRound(seen []string) (qs []Question, used []string) {
	words := map[string]bool{}
	// best takes the first option of the lowest cost.
	pick := func(level Level, options []string) string {
		found, cost := "", 9
		for _, i := range g.Rand.Perm(len(options)) {
			t := options[i]
			key, c := xmasKey(level, t), 0
			if slices.Contains(used, key) {
				continue
			}
			if words[t] {
				c++
			}
			if slices.Contains(seen, key) {
				c += 2
			}
			if c < cost {
				found, cost = t, c
			}
		}
		if found != "" {
			used = append(used, xmasKey(level, found))
			words[found] = true
		}
		return found
	}
	for i, level := range xmasPlan {
		var options []string
		if level == LevelSentence {
			for _, s := range XmasSentences {
				if SentenceDecodable(s, g.Reached) {
					options = append(options, s)
				}
			}
		} else {
			for _, w := range XmasWords {
				if g.xmasFits(level, w) {
					options = append(options, w.Text)
				}
			}
		}
		var q Question
		switch text := pick(level, options); {
		case text == "":
			q = g.findLetter(i)
		case level == LevelSentence:
			q = g.sentenceQuestion(level, text)
		default:
			at := slices.IndexFunc(XmasWords, func(w Word) bool { return w.Text == text })
			q = g.wordQuestion(level, XmasWords[at])
			if level == LevelArticle && !Decodable(text, g.Reached) {
				q.Full, q.Shown = q.Full[:1], q.Shown[:1] // picture and voice only
			}
		}
		q.Xmas = true
		qs = append(qs, q)
	}
	g.Rand.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
	return qs, used
}

// xmasPrompt is the instruction line of a job. Hints are the usual ones.
func (q Question) xmasPrompt() string {
	switch q.Level {
	case LevelFindLetter:
		return "Βρες όλα τα " + strings.ToUpper(q.Target) + " και " + q.Target + " στα στολίδια!"
	case LevelFirstLetter:
		return "Με ποιο γράμμα αρχίζει η λέξη;"
	case LevelArticle:
		return "Βάλε ο, η ή το στην ετικέτα!"
	case LevelSentence:
		return "Βάλε τις λέξεις στη σειρά για την κάρτα!"
	case LevelSpellWord:
		return "Γράψε τη λέξη στην κάρτα!"
	}
	return "Πού μπαίνει ο τόνος;"
}

// Christmas voice clips.
const (
	VXmasStory    = "xmas_story"
	VXmasEnd      = "xmas_end"
	VXmasFind     = "xmas_find" // + letter + VFindB
	VXmasSpell    = "xmas_spell"
	VXmasArticle  = "xmas_article"
	VXmasSentence = "xmas_sentence"
)

// VXmasLamps are said after a finished job (xmas.LampLines).
var VXmasLamps = []string{"xmas_lamp_1", "xmas_lamp_2", "xmas_lamp_3"}

func (q Question) xmasPromptVoice() []string {
	switch q.Level {
	case LevelFindLetter:
		return []string{VXmasFind, LetterVoice(q.Target), VFindB}
	case LevelFirstLetter:
		return []string{VFirst, WordVoice(q.Word)}
	case LevelArticle:
		return []string{VXmasArticle, WordVoice(q.Word)}
	case LevelSentence:
		return []string{VXmasSentence}
	case LevelSpellWord:
		return []string{VXmasSpell, WordVoice(q.Word)}
	}
	return []string{VAccent, WordVoice(q.Word)}
}

func xmasVoiceLines() []VoiceLine {
	out := []VoiceLine{
		{VXmasStory, xmas.Story, "Σαν αρχή παραμυθιού."},
		{VXmasEnd, xmas.End, "Χαρούμενα!"},
		{VXmasFind, "Βρες στα στολίδια όλα τα", "Ακολουθεί όνομα γράμματος."},
		{VXmasSpell, "Γράψε στην κάρτα τη λέξη", "Ακολουθεί η λέξη."},
		{VXmasArticle, "Βάλε ο, η, ή το, στην ετικέτα. Η λέξη είναι:", "Ακολουθεί η λέξη."},
		{VXmasSentence, "Βάλε τις λέξεις στη σειρά για την κάρτα!", ""},
	}
	for i, k := range VXmasLamps {
		out = append(out, VoiceLine{k, xmas.LampLines[i], "Χαρούμενα."})
	}
	return out
}
