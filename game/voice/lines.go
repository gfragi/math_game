// Package voice lists every Greek line the game can speak.
//
// Each entry is one audio clip, stored as game/assets/voice/<key>.ogg.
// Sentences that contain a number are spoken as several clips in a row
// (for example "Το" + "πέντε" + "χωρίζεται σε" + "δύο" + "και πόσα;"),
// so about 120 clips cover every prompt the game can generate.
//
// This file is the single list that both the game and cmd/voicegen read:
// cmd/voicegen makes placeholder clips from it, or exports it as a
// recording script for a human voice.
//
// All objects the game counts are neuter nouns (βελανίδια, αστεράκια,
// κεκάκια, αυγά, νομίσματα, λουλουδάκια, αστέρια), so the numbers use
// their neuter forms (ένα, τρία, τέσσερα). A new world with a masculine
// or feminine object would need extra number clips.
package voice

import (
	"fmt"
	"sort"
)

// Line is one clip: its key (file name) and the Greek text to say.
type Line struct {
	Key  string
	Text string
	Note string // hint for the speaker, e.g. intonation; optional
}

// numberWords are the neuter forms 0..10.
var numberWords = []string{
	"μηδέν", "ένα", "δύο", "τρία", "τέσσερα", "πέντε",
	"έξι", "επτά", "οχτώ", "εννέα", "δέκα",
}

// N returns the clip key for the number n (0..10).
func N(n int) string { return fmt.Sprintf("n%02d", n) }

// MaxNumber is the largest number that has a clip.
const MaxNumber = 10

// Theme keys, matched to the game's ThemeID order in game/voice_lines.go.
const (
	ThemeForest  = "forest"
	ThemeSpace   = "space"
	ThemeBakery  = "bakery"
	ThemeDino    = "dino"
	ThemePirate  = "pirate"
	ThemeUnicorn = "unicorn"
)

// CountPrompt returns the key of "Μέτρησε πόσα <items> βλέπεις!" for a theme.
func CountPrompt(theme string) string { return "count_prompt_" + theme }

var countPrompts = map[string]string{
	ThemeForest:  "Μέτρησε πόσα βελανίδια βλέπεις!",
	ThemeSpace:   "Μέτρησε πόσα αστεράκια βλέπεις!",
	ThemeBakery:  "Μέτρησε πόσα κεκάκια βλέπεις!",
	ThemeDino:    "Μέτρησε πόσα αυγά βλέπεις!",
	ThemePirate:  "Μέτρησε πόσα νομίσματα βλέπεις!",
	ThemeUnicorn: "Μέτρησε πόσα λουλουδάκια βλέπεις!",
}

// Item returns the key of a theme's object, plural ("βελανίδια") or, with one, singular.
func Item(theme string, n int) string {
	if n == 1 {
		return "item1_" + theme
	}
	return "item_" + theme
}

// Mascot returns the key of a theme's hero name (Unit 2 stories).
func Mascot(theme string) string { return "mascot_" + theme }

var themeWords = map[string][3]string{ // plural, singular, hero name as spoken
	ThemeForest:  {"βελανίδια", "βελανίδι", "Σκιουράκος Νάτι"},
	ThemeSpace:   {"αστεράκια", "αστεράκι", "Ρομποτάκι Άστρο"},
	ThemeBakery:  {"κεκάκια", "κεκάκι", "Σεφ Κουλουράκης"},
	ThemeDino:    {"αυγά", "αυγό", "Μικρός Ρεξ"},
	ThemePirate:  {"νομίσματα", "νόμισμα", "Καπετάνισσα Πόλι"},
	ThemeUnicorn: {"λουλουδάκια", "λουλουδάκι", "Μονόκερος Λάμψη"},
}

// Fixed clip keys.
const (
	// Unit 2: operations
	Plus        = "op_plus"   // "συν"
	Minus       = "op_minus"  // "μείον"
	Equals      = "op_equals" // "ίσον"
	AddHowMany  = "add_howmany"
	AddSubA     = "add_sub_a" // "Ένωσε τις δύο ομάδες με τα" + item
	AddSubB     = "add_sub_b"
	SubHad      = "sub_had"   // "Είχαμε" + N + item
	SubGone     = "sub_gone"  // "Έφυγαν τα" + N
	SubGone1    = "sub_gone1" // "Έφυγε το ένα."
	SubLeft     = "sub_left"  // "Πόσα έμειναν;"
	SubSub      = "sub_sub"
	FamIf       = "fam_if"   // "Αν" + N + συν + N + ίσον + N
	FamThen     = "fam_then" // "τότε πόσο κάνει" + N + μείον + N
	FamSub      = "fam_sub"
	StoryHad    = "story_had"    // mascot + "Είχα" + N + item
	StoryFound  = "story_found"  // "και βρήκα άλλα" + N
	StoryFound1 = "story_found1" // "και βρήκα άλλο ένα!"
	StoryGave   = "story_gave"   // "και χάρισα τα" + N
	StoryGave1  = "story_gave1"  // "και χάρισα το ένα!"
	StoryHow    = "story_how"    // "Πόσα" + item
	StoryNow    = "story_now"    // "έχει τώρα;"
	StoryLeft   = "story_left"   // "έμειναν;"
	MixedQuick  = "mixed_quick"  // "Γρήγορος υπολογισμός:" + N + op + N
	HowMuch     = "how_much"     // "πόσο κάνει;"
	MixedPlus   = "mixed_plus"
	MixedMinus  = "mixed_minus"
	HintFam     = "hint_fam"
	HintAddA    = "hint_add_a" // "Μέτρησε όλα τα" + item
	HintAddB    = "hint_add_b"
	HintSub     = "hint_sub"

	// Level 1: counting
	CountSub = "count_sub"

	// Levels 2-3: number bonds. "Το 5 χωρίζεται σε 2 και ...;"
	BondThe    = "bond_the"
	BondSplit  = "bond_split"
	BondAnd    = "bond_and"
	BondFullA  = "bond_full_a" // "Έχουμε ήδη και τα" + N
	BondFullB  = "bond_full_b" // "Πόσα ακόμη χρειαζόμαστε;"
	BondZero   = "bond_zero"   // "Έχουμε μηδέν! ... φτάσουμε το" + N
	BondPair   = "bond_pair"   // "Βρες το μαγικό ζευγαράκι ... το" + N
	HintBond1  = "hint_bond_1"
	HintBond2A = "hint_bond_2a" // "Σκέψου: πόσα θέλει το" + N
	HintBond2B = "hint_bond_2b" // "για να φτάσει το" + N

	// Level 4: fill the ten-frame
	FillFull    = "fill_full"
	FillFullSub = "fill_full_sub"
	FillHave    = "fill_have"   // "Έχουμε" + N
	FillInBox   = "fill_in_box" // "στο κουτί των δέκα. Πόσα λείπουν;"
	FillSub     = "fill_sub"
	HintFill    = "hint_fill"

	// Level 5: compare
	CompareMore = "compare_more"
	CompareLess = "compare_less"
	CompareSub  = "compare_sub" // "Σύγκρινε:" + N + "ή" + N
	Or          = "or"
	HintCompare = "hint_compare"

	// Shared hints
	No        = "no" // "Όχι" + N
	HintCount = "hint_count"

	// Praise after a correct answer (one is picked at random)
	Praise1 = "praise_1"
	Praise2 = "praise_2"
	Praise3 = "praise_3"

	// Menus and locks
	MenuWorld      = "menu_world"
	MenuLevel      = "menu_level"
	LockWorld      = "lock_world"
	LockWorldStars = "lock_world_stars"
	LockLevelA     = "lock_level_a" // "Μάζεψε" + N
	LockLevelB     = "lock_level_b" // "αστέρια στο προηγούμενο επίπεδο..."

	// End of round
	WinNewWorld  = "win_new_world"
	WinNewLevel  = "win_new_level"
	WinPerfect   = "win_perfect"
	WinPerfect10 = "win_perfect_10"

	// Number words (reviews)
	NumberWord     = "number_word"
	NumberWordSub  = "number_word_sub"
	HintNumberWord = "hint_number_word"

	WinGood   = "win_good"
	WinTry    = "win_try"
	WinRetryA = "win_retry_a" // "Χρειάζεσαι" + N
	WinRetryB = "win_retry_b" // "αστέρια για το επόμενο επίπεδο..."

	// Help card
	Help = "help"

	// Unit 3: practice
	SymbolPrompt    = "symbol_prompt"
	And             = "and" // between two numbers
	HintSymbol      = "hint_symbol"
	Before          = "before" // + N
	After           = "after"  // + N
	NeighbourSub    = "neighbour_sub"
	HintNeighbour   = "hint_neighbour"
	MushroomSub     = "mushroom_sub"
	ColumnSub       = "column_sub"
	StoryAppleA     = "story_apple_a" // + N + StoryAppleB + N
	StoryAppleB     = "story_apple_b"
	StoryBalloonA   = "story_balloon_a"
	StoryBalloonB   = "story_balloon_b"
	StoryFishA      = "story_fish_a"
	StoryFishB      = "story_fish_b"
	AllTogether     = "all_together"
	HintAllTogether = "hint_all_together"
)

var fixed = []Line{
	{Plus, "συν", "Ουδέτερος τόνος, ανάμεσα σε αριθμούς."},
	{Minus, "μείον", "Ουδέτερος τόνος, ανάμεσα σε αριθμούς."},
	{Equals, "ίσον", "Ουδέτερος τόνος, ανάμεσα σε αριθμούς."},
	{AddHowMany, "Πόσα είναι", "Ακολουθεί «αριθμός συν αριθμός»."},
	{AddSubA, "Ένωσε τις δύο ομάδες με τα", "Ακολουθεί το όνομα του αντικειμένου."},
	{AddSubB, "και βρες πόσα είναι όλα μαζί!", ""},
	{SubHad, "Είχαμε", "Ακολουθεί αριθμός και αντικείμενο."},
	{SubGone, "Έφυγαν τα", "Ακολουθεί αριθμός."},
	{SubGone1, "Έφυγε το ένα.", ""},
	{SubLeft, "Πόσα έμειναν;", ""},
	{SubSub, "Μέτρησε όσα δεν έχουν χι!", ""},
	{FamIf, "Αν", "Ακολουθεί «αριθμός συν αριθμός ίσον αριθμός»."},
	{FamThen, "τότε πόσο κάνει", "Ακολουθεί «αριθμός μείον αριθμός»."},
	{FamSub, "Η αφαίρεση είναι το αντίστροφο της πρόσθεσης!", ""},
	{StoryHad, "Είχα", "Η μασκότ μιλά. Ακολουθεί αριθμός και αντικείμενο."},
	{StoryFound, "και βρήκα άλλα", "Ακολουθεί αριθμός."},
	{StoryFound1, "και βρήκα άλλο ένα!", ""},
	{StoryGave, "και χάρισα τα", "Ακολουθεί αριθμός."},
	{StoryGave1, "και χάρισα το ένα!", ""},
	{StoryHow, "Πόσα", "Ακολουθεί το όνομα του αντικειμένου."},
	{StoryNow, "έχει τώρα;", ""},
	{StoryLeft, "έμειναν;", ""},
	{MixedQuick, "Γρήγορος υπολογισμός:", "Ακολουθεί πράξη."},
	{HowMuch, "πόσο κάνει;", "Ερωτηματικός τόνος."},
	{MixedPlus, "Πρόσεξε το σύμβολο: εδώ ενώνουμε!", ""},
	{MixedMinus, "Πρόσεξε το σύμβολο: εδώ βγάζουμε!", ""},
	{HintFam, "Κοίτα την πρόσθεση: ποιος αριθμός λείπει;", ""},
	{HintAddA, "Μέτρησε όλα τα", "Ακολουθεί το όνομα του αντικειμένου."},
	{HintAddB, "και από τις δύο ομάδες!", ""},
	{HintSub, "Μέτρησε μόνο όσα δεν έχουν κόκκινο χι!", ""},

	{CountSub, "Πάτησε πάνω τους για να μετρήσεις, και διάλεξε τον σωστό αριθμό!", ""},

	{BondThe, "Το", "Αρχή πρότασης, ακολουθεί αριθμός."},
	{BondSplit, "χωρίζεται σε", "Μέση πρότασης, ακολουθεί αριθμός."},
	{BondAnd, "και πόσα;", "Ερωτηματικός τόνος, με μικρή παύση πριν το «πόσα»."},
	{BondFullA, "Έχουμε ήδη και τα", "Ακολουθεί αριθμός."},
	{BondFullB, "Πόσα ακόμη χρειαζόμαστε;", ""},
	{BondZero, "Έχουμε μηδέν! Πόσα θέλουμε για να φτάσουμε το", "Ακολουθεί αριθμός."},
	{BondPair, "Βρες το μαγικό ζευγαράκι για να φτάσουμε το", "Ακολουθεί αριθμός."},
	{HintBond1, "Κοίταξε τις κενές θέσεις στον πίνακα!", ""},
	{HintBond2A, "Σκέψου: πόσα θέλει το", "Ακολουθεί αριθμός."},
	{HintBond2B, "για να φτάσει το", "Ακολουθεί αριθμός, ερωτηματικός τόνος στο τέλος."},

	{FillFull, "Το κουτί των δέκα είναι ήδη γεμάτο! Πόσα λείπουν;", ""},
	{FillFullSub, "Σκέψου αν λείπει κάποιο, ή αν είναι μηδέν!", ""},
	{FillHave, "Έχουμε", "Ακολουθεί αριθμός."},
	{FillInBox, "στο κουτί των δέκα. Πόσα λείπουν;", ""},
	{FillSub, "Κοίταξε τις κενές θέσεις στο κουτί για να συμπληρώσεις το δέκα!", ""},
	{HintFill, "Μέτρησε πόσες κενές θέσεις έχει το κουτί των δέκα!", ""},

	{CompareMore, "Ποιος αριθμός είναι μεγαλύτερος;", "Έμφαση στο «μεγαλύτερος»."},
	{CompareLess, "Ποιος αριθμός είναι μικρότερος;", "Έμφαση στο «μικρότερος»."},
	{CompareSub, "Σύγκρινε:", "Ακολουθεί αριθμός."},
	{Or, "ή", "Ανάμεσα σε δύο αριθμούς."},
	{HintCompare, "Σύγκρινε προσεκτικά ποια ομάδα έχει τα περισσότερα!", ""},

	{No, "Όχι", "Ήπιο, όχι αυστηρό. Ακολουθεί αριθμός."},
	{HintCount, "Πάτησε πάνω σε κάθε αντικείμενο για να τα μετρήσεις ένα ένα!", ""},

	{Praise1, "Μπράβο!", ""},
	{Praise2, "Σωστά!", ""},
	{Praise3, "Τέλεια!", ""},

	{MenuWorld, "Διάλεξε τον κόσμο που θέλεις να παίξεις!", ""},
	{MenuLevel, "Διάλεξε επίπεδο!", ""},
	{LockWorld, "Χρειάζεσαι κι άλλα διαμάντια για να ανοίξει αυτός ο κόσμος!", ""},
	{LockWorldStars, "Για να ανοίξει αυτός ο κόσμος, μάζεψε τέσσερα αστέρια σε κάθε επίπεδο του προηγούμενου!", ""},
	{LockLevelA, "Μάζεψε", "Ακολουθεί αριθμός."},
	{LockLevelB, "αστέρια στο προηγούμενο επίπεδο για να ανοίξει!", ""},

	{WinNewWorld, "Ξεκλείδωσες νέο κόσμο!", ""},
	{WinNewLevel, "Νέο επίπεδο ξεκλειδώθηκε!", ""},
	{WinPerfect, "Άριστα! Πέντε χρυσά αστέρια!", ""},
	{WinPerfect10, "Άριστα! Δέκα χρυσά αστέρια!", ""},
	{NumberWord, "Ποιον αριθμό λέει η λέξη;", ""},
	{NumberWordSub, "Διάβασε τη λέξη και πάτησε τον αριθμό!", ""},
	{HintNumberWord, "Διάβασε τη λέξη αργά, και μέτρησε τις εικόνες!", ""},
	{WinGood, "Μπράβο! Πολύ καλή σκέψη!", ""},
	{WinTry, "Καλή προσπάθεια!", ""},
	{WinRetryA, "Χρειάζεσαι", "Ακολουθεί αριθμός."},
	{WinRetryB, "αστέρια για το επόμενο επίπεδο. Δοκίμασε ξανά!", ""},

	{SymbolPrompt, "Ποιο σύμβολο ταιριάζει ανάμεσα στους αριθμούς;", ""},
	{And, "και", "Ανάμεσα σε δύο αριθμούς."},
	{HintSymbol, "Το ανοιχτό στόμα κοιτάζει τα περισσότερα. Αν είναι ίσα, βάζουμε το ίσον!", ""},
	{Before, "Ποιος αριθμός είναι ακριβώς πριν από το", "Έμφαση στο «πριν». Ακολουθεί αριθμός."},
	{After, "Ποιος αριθμός είναι ακριβώς μετά από το", "Έμφαση στο «μετά». Ακολουθεί αριθμός."},
	{NeighbourSub, "Βρες τους δύο γείτονες του αριθμού!", ""},
	{HintNeighbour, "Μέτρησε με τη σειρά πάνω στην κάμπια!", ""},
	{MushroomSub, "Συμπλήρωσε όλους τους αριθμούς που λείπουν!", ""},
	{ColumnSub, "Γράψε το αποτέλεσμα κάτω από τη γραμμή!", ""},
	{StoryAppleA, "Το καλάθι έχει", "Ακολουθεί αριθμός."},
	{StoryAppleB, "μήλα. Βάζουμε άλλα", "Ακολουθεί αριθμός."},
	{StoryBalloonA, "Ο Πάνος κρατά", "Ακολουθεί αριθμός."},
	{StoryBalloonB, "μπαλόνια. Παίρνει άλλα", "Ακολουθεί αριθμός."},
	{StoryFishA, "Η γυάλα έχει", "Ακολουθεί αριθμός."},
	{StoryFishB, "ψαράκια. Έρχονται άλλα", "Ακολουθεί αριθμός."},
	{AllTogether, "Πόσα είναι όλα μαζί;", ""},
	{HintAllTogether, "Μέτρησέ τα όλα μαζί, ένα ένα!", ""},

	// HelpPassStars below must match game.LevelPassStars (a test checks it).
	{Help, "Πώς παίζουμε; Χρυσό αστέρι: σωστή απάντηση με την πρώτη προσπάθεια. " +
		"Ασημένιο αστέρι: σωστή απάντηση με τη δεύτερη. " +
		"Μάζεψε τέσσερα από τα πέντε αστέρια για να ανοίξει το επόμενο επίπεδο, και σε κάθε επίπεδο για να ανοίξει ο επόμενος κόσμος. " +
		"Κάθε χρυσό αστέρι σου δίνει ένα διαμάντι, και με τα διαμάντια ανοίγουν οι κόσμοι της επανάληψης!", ""},
}

// HelpPassStars is the number of stars the Help clip says a level needs.
const HelpPassStars = 4

// All returns every line, sorted by key.
func All() []Line {
	var out []Line
	for i, w := range numberWords {
		out = append(out, Line{N(i), w, "Ουδέτερο γένος. Ουδέτερος τόνος, σαν μέρος πρότασης."})
	}
	for theme, text := range countPrompts {
		out = append(out, Line{CountPrompt(theme), text, ""})
	}
	for theme, w := range themeWords {
		out = append(out,
			Line{Item(theme, 2), w[0], "Πληθυντικός, μέση πρότασης."},
			Line{Item(theme, 1), w[1], "Ενικός, μετά το «ένα»."},
			Line{Mascot(theme), w[2], "Όνομα ήρωα, χαρούμενα."})
	}
	out = append(out, fixed...)
	out = append(out, xmasLines...)
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// Has reports whether key is a known line.
func Has(key string) bool {
	_, ok := index[key]
	return ok
}

var index = func() map[string]Line {
	m := map[string]Line{}
	for _, l := range All() {
		m[l.Key] = l
	}
	return m
}()
