package glossa

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// VoiceLine is one spoken clip for the Γλώσσα game, stored as
// glossagame/assets/voice/<Key>.ogg. cmd/voicegen -set glossa makes them.
type VoiceLine struct {
	Key, Text, Note string
}

// Fixed clip keys. Sentences that name a word or letter are spoken as two
// clips: the phrase, then the word («Ποιο γράμμα λείπει από τη λέξη» + «κότα»).
const (
	VFindA         = "find_a" // "Πάτα όλα τα" + letter name
	VFindB         = "find_b" // "κεφαλαία και μικρά!"
	VFirst         = "first"  // + word
	VSyllable      = "syllable"
	VMissing       = "missing"
	VSpell         = "spell"
	VHintFind      = "hint_find"
	VHintFirst     = "hint_first"
	VHintSyl       = "hint_syl" // + word
	VHintSlow      = "hint_slow"
	VAccent        = "accent"  // + word
	VArticle       = "article" // + word
	VSmallWord     = "small_word"
	VSentence      = "sentence"
	VHintAccent    = "hint_accent"
	VHintArticle   = "hint_article"
	VHintSmallWord = "hint_small_word"
	VHintSentence  = "hint_sentence"
	VSigma         = "sigma" // + word
	VHintSigma     = "hint_sigma"
	VPraise1       = "praise_1"
	VPraise2       = "praise_2"
	VPraise3       = "praise_3"
	VMenu          = "menu_level"
	VDoneGood      = "done_good"
	VDoneTry       = "done_try"
	VDoneOpen      = "done_open"
	VDoneRetry     = "done_retry"

	// The train (glossagame/worlds.go)
	VHelp          = "help"
	VStations      = "menu_station"
	VLocked        = "locked_station"
	VLockedTickets = "locked_review"
	VNewWagon      = "new_wagon"
	VReviewOpen    = "review_open"
)

// VoiceReviewTickets is the ticket count the help and locked_review clips
// say; a test keeps it equal to glossagame.ReviewTickets.
const VoiceReviewTickets = 60

// StationVoice is the clip key of station i's name.
func StationVoice(i int) string { return fmt.Sprintf("station_%d", i) }

// StationNames are spoken on entering a station; a test keeps them equal
// to glossagame.Stations.
var StationNames = []string{
	"Το Λιβάδι", "Ο Κήπος με τα Λουλούδια", "Η Ακροθαλασσιά",
	"Η Ζούγκλα", "Οι Πάγοι", "Το Τέρμα: Η Γιορτή",
}

// VoicePassStars is the star count the VDoneRetry clip says; a test keeps it
// equal to glossagame.LevelPassStars.
const VoicePassStars = 4

var voiceFixed = []VoiceLine{
	{VFindA, "Πάτα όλα τα", "Ακολουθεί όνομα γράμματος."},
	{VFindB, "κεφαλαία και μικρά!", ""},
	{VFirst, "Με ποιο γράμμα αρχίζει η λέξη", "Ακολουθεί η λέξη, ερωτηματικός τόνος."},
	{VSyllable, "Ποια συλλαβή λείπει από τη λέξη", "Ακολουθεί η λέξη."},
	{VMissing, "Ποιο γράμμα λείπει από τη λέξη", "Ακολουθεί η λέξη."},
	{VSpell, "Γράψε τη λέξη", "Ακολουθεί η λέξη."},
	{VHintFind, "Ψάξε και τα κεφαλαία και τα μικρά!", ""},
	{VHintFirst, "Πες τη λέξη αργά: ποιος είναι ο πρώτος ήχος;", ""},
	{VHintSyl, "Χώρισε τη λέξη σε συλλαβές:", "Ακολουθεί η λέξη."},
	{VHintSlow, "Πες τη λέξη αργά, γράμμα γράμμα.", ""},
	{VAccent, "Πού μπαίνει ο τόνος στη λέξη", "Ακολουθεί η λέξη, ερωτηματικός τόνος."},
	{VArticle, "Ταιριάζει ο, η, ή το, μπροστά από τη λέξη", "Ακολουθεί η λέξη, ερωτηματικός τόνος."},
	{VSmallWord, "Διάβασε την πρόταση. Ποια λέξη λείπει;", ""},
	{VSentence, "Βάλε τις λέξεις στη σειρά και φτιάξε μια πρόταση!", ""},
	{VHintAccent, "Φώναξε τη λέξη: ποιο κομμάτι ακούγεται πιο δυνατά;", "Ακολουθεί η λέξη."},
	{VHintArticle, "Πες και τα τρία μπροστά από τη λέξη: ποιο ακούγεται σωστό;", ""},
	{VHintSmallWord, "Διάβασε την πρόταση με κάθε λέξη: ποια ταιριάζει;", ""},
	{VHintSentence, "Η πρώτη λέξη έχει κεφαλαίο, και η τελευταία έχει τελεία!", ""},
	{VSigma, "Ποιο σίγμα ταιριάζει στη λέξη", "Ακολουθεί η λέξη, ερωτηματικός τόνος."},
	{VHintSigma, "Το τελικό σίγμα μπαίνει μόνο στο τέλος της λέξης!", ""},
	{VPraise1, "Μπράβο!", ""},
	{VPraise2, "Σωστά!", ""},
	{VPraise3, "Τέλεια!", ""},
	{VMenu, "Διάλεξε επίπεδο!", ""},
	{VDoneGood, "Μπράβο!", ""},
	{VDoneTry, "Καλή προσπάθεια!", ""},
	{VDoneOpen, "Άνοιξε το επόμενο επίπεδο!", ""},
	{VDoneRetry, "Μάζεψε τέσσερα αστέρια για το επόμενο επίπεδο.", ""},
	{VHelp, "Πώς παίζουμε; Κάθε σωστή λέξη σου δίνει ένα αστέρι. Με τέσσερα αστέρια ανοίγει το επόμενο επίπεδο. " +
		"Κάθε αστέρι είναι κι ένα εισιτήριο. Με εξήντα εισιτήρια ανοίγει ο σταθμός, η Γιορτή. " +
		"Κάθε γράμμα είναι ένα βαγόνι. Όταν το βρίσκεις σωστά, το βαγόνι παίρνει χρώμα! " +
		"Πάτα το ηχείο για να ξανακούσεις τι ζητάμε.", "Ήρεμα, σαν να εξηγείς σε παιδί."},
	{VStations, "Διάλεξε σταθμό!", ""},
	{VLocked, "Αυτός ο σταθμός θα ανοίξει όταν φτάσει εκεί η τάξη σου.", ""},
	{VLockedTickets, "Μάζεψε εξήντα εισιτήρια για να ανοίξει η Γιορτή.", ""},
	{VNewWagon, "Κέρδισες νέο βαγόνι!", "Χαρούμενα."},
	{VReviewOpen, "Άνοιξε ο σταθμός, η Γιορτή!", "Χαρούμενα."},
}

// letterNames are the Greek names of the letters, spoken in «Βρες το γράμμα».
var letterNames = map[string]string{
	"α": "άλφα", "β": "βήτα", "γ": "γάμμα", "δ": "δέλτα", "ε": "έψιλον", "ζ": "ζήτα",
	"η": "ήτα", "θ": "θήτα", "ι": "γιώτα", "κ": "κάπα", "λ": "λάμδα", "μ": "μι",
	"ν": "νι", "ξ": "ξι", "ο": "όμικρον", "π": "πι", "ρ": "ρο", "σ": "σίγμα",
	"τ": "ταυ", "υ": "ύψιλον", "φ": "φι", "χ": "χι", "ψ": "ψι", "ω": "ωμέγα",
}

var latin = map[rune]string{
	'α': "a", 'β': "v", 'γ': "g", 'δ': "d", 'ε': "e", 'ζ': "z", 'η': "i", 'θ': "th",
	'ι': "i", 'κ': "k", 'λ': "l", 'μ': "m", 'ν': "n", 'ξ': "x", 'ο': "o", 'π': "p",
	'ρ': "r", 'σ': "s", 'τ': "t", 'υ': "y", 'φ': "f", 'χ': "ch", 'ψ': "ps", 'ω': "o",
	'ϊ': "i", 'ϋ': "y", 'ΐ': "i", 'ΰ': "y",
}

// translit gives an ASCII file name for a word (accents dropped).
func translit(s string) string {
	var b strings.Builder
	for _, r := range stripAccent.Replace(strings.ToLower(s)) {
		if l, ok := latin[r]; ok {
			b.WriteString(l)
		} else if r < 128 && r != ' ' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}

// WordVoice is the clip key that says a word.
func WordVoice(w Word) string { return "w_" + translit(w.Text) }

// LetterVoice is the clip key that says a letter's name ("ταυ").
func LetterVoice(letter string) string {
	return "l_" + strings.Map(func(r rune) rune {
		if r < 128 {
			return r
		}
		return -1
	}, translit(letterNames[baseLetter(letter)]))
}

// PromptVoice is what the narrator says for a question.
func (q Question) PromptVoice() []string {
	if q.Xmas {
		return q.xmasPromptVoice()
	}
	switch q.Level {
	case LevelFindLetter:
		return []string{VFindA, LetterVoice(q.Target), VFindB}
	case LevelFirstLetter:
		return []string{VFirst, WordVoice(q.Word)}
	case LevelMissingSyllable:
		return []string{VSyllable, WordVoice(q.Word)}
	case LevelMissingLetter:
		return []string{VMissing, WordVoice(q.Word)}
	case LevelAccent:
		return []string{VAccent, WordVoice(q.Word)}
	case LevelArticle:
		return []string{VArticle, WordVoice(q.Word)}
	case LevelSmallWord:
		return []string{VSmallWord}
	case LevelSentence:
		return []string{VSentence}
	case LevelSigma:
		return []string{VSigma, WordVoice(q.Word)}
	default:
		return []string{VSpell, WordVoice(q.Word)}
	}
}

// HintVoice matches Hint.
func (q Question) HintVoice() []string {
	switch q.Level {
	case LevelFindLetter:
		return []string{VHintFind}
	case LevelFirstLetter:
		return []string{VHintFirst, WordVoice(q.Word)}
	case LevelMissingSyllable:
		return []string{VHintSyl, WordVoice(q.Word)}
	case LevelAccent:
		return []string{VHintAccent, WordVoice(q.Word)}
	case LevelArticle:
		return []string{VHintArticle}
	case LevelSmallWord:
		return []string{VHintSmallWord}
	case LevelSentence:
		return []string{VHintSentence}
	case LevelSigma:
		return []string{VHintSigma}
	default:
		return []string{VHintSlow, WordVoice(q.Word)}
	}
}

// VoiceLines lists every Γλώσσα clip, sorted by key.
func VoiceLines() []VoiceLine {
	out := append([]VoiceLine(nil), voiceFixed...)
	out = append(out, xmasVoiceLines()...)
	for i, name := range StationNames {
		out = append(out, VoiceLine{StationVoice(i), name, "Όνομα σταθμού."})
	}
	for l, name := range letterNames {
		out = append(out, VoiceLine{LetterVoice(l), name, "Όνομα γράμματος."})
	}
	seen := map[string]bool{}
	for _, w := range slices.Concat(Words, XmasWords) {
		k := WordVoice(w)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, VoiceLine{k, w.Text, "Λέξη, καθαρά και λίγο αργά."})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
