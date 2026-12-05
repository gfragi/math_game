// Package glossa holds the content of the Greek-language (Γλώσσα Α')
// game: the order in which letters and sounds are taught, and a word bank
// tagged so the game only shows words a child can already decode.
package glossa

import "strings"

// Steps is the order in which Α' Δημοτικού meets letters and sounds,
// following the units of the state textbook (units 2–6). Unit 1 only
// introduces a few syllables before the alphabet starts properly in
// unit 2, so it is not a separate step here.
var Steps = []string{
	// Unit 2 «Η παρέα»
	"α", "τ", "π", "ε", "σ", "κ", "ο", "ν", "ρ", "ι",
	// Unit 3 «Μια παράσταση στην πλατεία»
	"θ", "μ", "η", "γ", "λ", "χ", "ζ", "υ",
	// Unit 4 «Το σύννεφο έφερε βροχή»
	"ου", "β", "ω", "δ", "φ", "ξ", "ψ",
	// Unit 5 «Σκανταλιές»
	"ει", "αι", "οι", "μπ", "ντ",
	// Unit 6 «Το χαμένο κλειδί»
	"τσ", "γκ", "γγ", "τζ", "ευ", "αυ",
}

// digraphs are read as one sound, so a word that contains one needs that
// step, not just its two letters (μπ is not μ + π for a beginner).
var digraphs = map[string]bool{
	"ου": true, "ει": true, "αι": true, "οι": true, "μπ": true, "ντ": true,
	"τσ": true, "γκ": true, "γγ": true, "τζ": true, "ευ": true, "αυ": true,
}

var stripAccent = strings.NewReplacer(
	"ά", "α", "έ", "ε", "ή", "η", "ί", "ι", "ό", "ο", "ύ", "υ", "ώ", "ω",
	"ς", "σ",
)

// Graphemes splits a word into the steps it needs, in order. Accents are
// ignored and final ς counts as σ. A diaeresis (ϊ, ϋ, ΐ, ΰ) breaks a
// digraph, so «ταΐζω» needs α and ι, not αι.
func Graphemes(word string) []string {
	w := []rune(stripAccent.Replace(strings.ToLower(word)))
	var out []string
	for i := 0; i < len(w); i++ {
		if i+1 < len(w) && digraphs[string(w[i:i+2])] {
			out = append(out, string(w[i:i+2]))
			i++
			continue
		}
		switch w[i] {
		case 'ϊ', 'ΐ':
			out = append(out, "ι")
		case 'ϋ', 'ΰ':
			out = append(out, "υ")
		default:
			out = append(out, string(w[i]))
		}
	}
	return out
}

// StepIndex returns the position of a step in Steps, or -1.
func StepIndex(step string) int {
	for i, s := range Steps {
		if s == step {
			return i
		}
	}
	return -1
}

// NeededStep is the latest step a word needs: the word is decodable once
// the class has reached it. It returns -1 if the word uses something that
// is not in Steps (for example a space or a Latin letter).
func NeededStep(word string) int {
	max := 0
	for _, g := range Graphemes(word) {
		i := StepIndex(g)
		if i < 0 {
			return -1
		}
		if i > max {
			max = i
		}
	}
	return max
}

// Decodable reports whether a word only uses steps up to and including
// reached (an index into Steps).
func Decodable(word string, reached int) bool {
	n := NeededStep(word)
	return n >= 0 && n <= reached
}
