package voice

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"school_games/xmas"
)

// The Christmas round (game/xmas.go). Its texts live here because the clips
// are cut from them: each stretch of words between numbers is one clip.

// XmasSkill is what a Christmas text practises.
type XmasSkill int

const (
	XmasCount XmasSkill = iota
	XmasWord
	XmasNeighbours
	XmasCompare
	XmasPairs
	XmasAdd
	XmasSub
	XmasColumn
)

// XmasText is one job. {a} and {b} are its numbers; "|" separates the prompt
// from the line under it. In pairs {b} is the whole, and Total fixes it.
type XmasText struct {
	Skill  XmasSkill
	Text   string
	Say    string // spoken instead of the prompt, when that gives the answer away
	Thing  string // what to draw (xmasart)
	Thing2 string // the second kind, in the column addition
	Holder string // what the things are on or in, if it is worth drawing
	Total  int
	Masc   bool // the things are masculine: τρεις, τέσσερις
}

// XmasTexts are our own texts, not taken from any book or worksheet.
var XmasTexts = []XmasText{
	{Skill: XmasCount, Text: "Πόσα στολίδια έχει το έλατο;|Πάτησε πάνω τους για να τα μετρήσεις!", Thing: "ornament", Holder: "tree"},
	{Skill: XmasCount, Text: "Πόσα δώρα είναι κάτω από το έλατο;|Πάτησε πάνω τους για να τα μετρήσεις!", Thing: "present", Holder: "tree"},
	{Skill: XmasCount, Text: "Πόσα κουδουνάκια έχει το έλκηθρο;|Πάτησε πάνω τους για να τα μετρήσεις!", Thing: "bell", Holder: "sleigh"},
	{Skill: XmasCount, Text: "Πόσα κεράκια είναι στο παράθυρο;|Πάτησε πάνω τους για να τα μετρήσεις!", Thing: "candle", Holder: "window"},
	{Skill: XmasCount, Text: "Πόσα μελομακάρονα είναι στην πιατέλα;|Πάτησε πάνω τους για να τα μετρήσεις!", Thing: "cookie", Holder: "plate"},

	{Skill: XmasWord, Text: "Το δώρο γράφει «{w}».|Ποιος αριθμός είναι;", Say: "Διάβασε τι γράφει το δώρο.", Thing: "present"},
	{Skill: XmasWord, Text: "Το στολίδι γράφει «{w}».|Ποιος αριθμός είναι;", Say: "Διάβασε τι γράφει το στολίδι.", Thing: "ornament"},
	{Skill: XmasWord, Text: "Η κάρτα γράφει «{w}».|Ποιος αριθμός είναι;", Say: "Διάβασε τι γράφει η κάρτα.", Thing: "card"},

	{Skill: XmasNeighbours, Text: "Τα λαμπάκια είναι στη σειρά.", Thing: "lamp"},
	{Skill: XmasNeighbours, Text: "Οι τάρανδοι φορούν αριθμούς.", Thing: "reindeer"},
	{Skill: XmasNeighbours, Text: "Τα δώρα έχουν αριθμούς.", Thing: "present"},

	{Skill: XmasCompare, Text: "Ποιο έλκηθρο έχει περισσότερα δώρα; Ή έχουν ίσα;", Thing: "present", Holder: "sleigh"},
	{Skill: XmasCompare, Text: "Ποιο έλατο έχει περισσότερα στολίδια; Ή έχουν ίσα;", Thing: "ornament", Holder: "tree"},
	{Skill: XmasCompare, Text: "Ποια πιατέλα έχει περισσότερα μελομακάρονα; Ή έχουν ίσα;", Thing: "cookie", Holder: "plate"},
	{Skill: XmasCompare, Text: "Ποιο παράθυρο έχει περισσότερα κεράκια; Ή έχουν ίσα;", Thing: "candle", Holder: "window"},
	{Skill: XmasCompare, Text: "Ποιος σάκος έχει περισσότερα παιχνίδια; Ή έχουν ίσα;", Thing: "toy", Holder: "sack"},

	{Skill: XmasPairs, Text: "Μοιράζουμε {b} δώρα σε δύο σάκους. Ο ένας έχει {a}.|Πόσα έχει ο άλλος;", Thing: "present", Holder: "sack", Total: 10},
	{Skill: XmasPairs, Text: "Έχουμε {b} στολίδια για δύο κλαδιά. Στο ένα βάζουμε {a}.|Πόσα μπαίνουν στο άλλο;", Thing: "ornament"},
	{Skill: XmasPairs, Text: "Το ξωτικό θέλει {b} λαμπάκια. Έχει {a}.|Πόσα λείπουν;", Thing: "lamp"},
	{Skill: XmasPairs, Text: "Βάζουμε {b} μελομακάρονα σε δύο πιάτα. Το ένα έχει {a}.|Πόσα έχει το άλλο;", Thing: "cookie", Holder: "plate"},
	{Skill: XmasPairs, Text: "Το έλκηθρο χωράει {b} δώρα. Έχει ήδη {a}.|Πόσα χωράνε ακόμα;", Thing: "present", Total: 10},

	{Skill: XmasAdd, Text: "Το έλατο έχει {a} στολίδια. Βάζουμε άλλα {b}.|Πόσα έχει τώρα;", Thing: "ornament"},
	{Skill: XmasAdd, Text: "Ο σάκος έχει {a} δώρα. Το ξωτικό βάζει άλλα {b}.|Πόσα έχει τώρα;", Thing: "present"},
	{Skill: XmasAdd, Text: "Ανάψαμε {a} κεράκια. Ανάβουμε άλλα {b}.|Πόσα είναι αναμμένα;", Thing: "candle"},
	{Skill: XmasAdd, Text: "{a} παιδιά λένε τα κάλαντα. Έρχονται άλλα {b}.|Πόσα είναι όλα μαζί;", Thing: "child"},
	{Skill: XmasAdd, Text: "Φτιάξαμε {a} μελομακάρονα. Φτιάχνουμε άλλα {b}.|Πόσα έχουμε;", Thing: "cookie"},

	{Skill: XmasSub, Text: "Είχαμε {a} κουραμπιέδες. Φάγαμε {b}.|Πόσοι έμειναν;", Thing: "kourabies", Masc: true},
	{Skill: XmasSub, Text: "Ο σάκος είχε {a} δώρα. Δώσαμε {b}.|Πόσα έμειναν;", Thing: "present"},
	{Skill: XmasSub, Text: "Άναβαν {a} λαμπάκια. Έσβησαν {b}.|Πόσα ανάβουν ακόμα;", Thing: "lamp"},
	{Skill: XmasSub, Text: "Στο έλατο ήταν {a} στολίδια. Έπεσαν {b}.|Πόσα έμειναν;", Thing: "ornament"},
	{Skill: XmasSub, Text: "Είχαμε {a} κάστανα. Φάγαμε {b}.|Πόσα έμειναν;", Thing: "chestnut"},

	{Skill: XmasColumn, Text: "Κόκκινα και χρυσά στολίδια: πόσα είναι όλα μαζί;", Thing: "ornament", Thing2: "ornament-gold"},
	{Skill: XmasColumn, Text: "Μεγάλα και μικρά δώρα: πόσα είναι όλα μαζί;", Thing: "present", Thing2: "present-small"},
	{Skill: XmasColumn, Text: "Κουδουνάκια στα δύο έλκηθρα: πόσα είναι όλα μαζί;", Thing: "bell"},
}

// Christmas clips that are not cut from XmasTexts.
const (
	XmasStory         = "xmas_story"
	XmasEnd           = "xmas_end"
	XmasHintCount     = "xmas_hint_count"
	XmasHintNeighbour = "xmas_hint_neighbour"
	XmasHintAll       = "xmas_hint_all"
	XmasHintLeft      = "xmas_hint_left"
	XmasThree         = "n03m"
	XmasFour          = "n04m"
)

// Hint texts shown and spoken after a mistake.
const (
	XmasHintCountText     = "Μέτρησέ τα ένα ένα!"
	XmasHintNeighbourText = "Μέτρησε με τη σειρά τα λαμπάκια!"
	XmasHintAllText       = "Μέτρησέ τα όλα μαζί!"
	XmasHintLeftText      = "Μέτρησε μόνο όσα έμειναν!"
)

// XmasLamp is the clip of xmas.LampLines[i].
func XmasLamp(i int) string { return fmt.Sprintf("xmas_lamp_%d", i+1) }

var xmasSlot = regexp.MustCompile(`\{[ab]\}`)

// xmasPieces cuts a text into the words around its numbers and the numbers.
func xmasPieces(s string) []string {
	var out []string
	add := func(p string) {
		if p = strings.TrimSpace(strings.TrimLeft(p, " .;,:")); p != "" {
			out = append(out, p)
		}
	}
	at := 0
	for _, m := range xmasSlot.FindAllStringIndex(s, -1) {
		add(s[at:m[0]])
		out = append(out, s[m[0]:m[1]])
		at = m[1]
	}
	add(s[at:])
	return out
}

// xmasKeys gives every stretch of words its clip; equal ones share it.
var xmasKeys, xmasLines = func() (map[string]string, []Line) {
	keys := map[string]string{}
	lines := []Line{
		{XmasStory, xmas.Story, "Σαν αρχή παραμυθιού."},
		{XmasEnd, xmas.End, "Χαρούμενα!"},
		{XmasHintCount, XmasHintCountText, ""},
		{XmasHintNeighbour, XmasHintNeighbourText, ""},
		{XmasHintAll, XmasHintAllText, ""},
		{XmasHintLeft, XmasHintLeftText, ""},
		{XmasThree, "τρεις", "Αρσενικό γένος, σαν μέρος πρότασης."},
		{XmasFour, "τέσσερις", "Αρσενικό γένος, σαν μέρος πρότασης."},
	}
	for i, l := range xmas.LampLines {
		lines = append(lines, Line{XmasLamp(i), l, "Χαρούμενα."})
	}
	for i, t := range XmasTexts {
		n := 0
		for _, half := range t.spoken() {
			for _, p := range xmasPieces(half) {
				if xmasSlot.MatchString(p) || keys[p] != "" {
					continue
				}
				n++
				keys[p] = fmt.Sprintf("xmas_t%02d_%d", i+1, n)
				note := ""
				if !strings.ContainsAny(p[len(p)-1:], ".;!") {
					note = "Ακολουθεί αριθμός."
				}
				lines = append(lines, Line{keys[p], p, note})
			}
		}
	}
	return keys, lines
}()

// spoken is the prompt and the line under it as they are said.
func (t XmasText) spoken() []string {
	halves := strings.SplitN(t.Text, "|", 2)
	if t.Say != "" {
		halves[0] = t.Say
	}
	return halves
}

// Show fills in the numbers (and the word, for XmasWord).
func (t XmasText) Show(a, b int, word string) (prompt, sub string) {
	s := strings.NewReplacer("{a}", strconv.Itoa(a), "{b}", strconv.Itoa(b), "{w}", word).Replace(t.Text)
	prompt, sub, _ = strings.Cut(s, "|")
	return prompt, sub
}

// Clips is what to say for the prompt and for the line under it.
func (t XmasText) Clips(a, b int) (prompt, sub []string) {
	number := func(n int) string {
		switch {
		case t.Masc && n == 3:
			return XmasThree
		case t.Masc && n == 4:
			return XmasFour
		}
		return N(n)
	}
	say := func(s string) (out []string) {
		for _, p := range xmasPieces(s) {
			switch p {
			case "{a}":
				out = append(out, number(a))
			case "{b}":
				out = append(out, number(b))
			default:
				out = append(out, xmasKeys[p])
			}
		}
		return out
	}
	halves := t.spoken()
	prompt = say(halves[0])
	if len(halves) > 1 {
		sub = say(halves[1])
	}
	return prompt, sub
}
