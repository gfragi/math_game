package glossa

import (
	"reflect"
	"testing"
)

func TestGraphemes(t *testing.T) {
	cases := map[string][]string{
		"κότα":    {"κ", "ο", "τ", "α"},
		"σπίτι":   {"σ", "π", "ι", "τ", "ι"},
		"κράνος":  {"κ", "ρ", "α", "ν", "ο", "σ"},
		"μπάλα":   {"μπ", "α", "λ", "α"},
		"παιδί":   {"π", "αι", "δ", "ι"},
		"μαϊμού":  {"μ", "α", "ι", "μ", "ου"},
		"Ευχή":    {"ευ", "χ", "η"},
		"αγγελος": {"α", "γγ", "ε", "λ", "ο", "σ"},
	}
	for w, want := range cases {
		if got := Graphemes(w); !reflect.DeepEqual(got, want) {
			t.Errorf("Graphemes(%q) = %q, want %q", w, got, want)
		}
	}
}

func TestDecodable(t *testing.T) {
	endUnit2 := StepIndex("ι")
	if !Decodable("κότα", endUnit2) {
		t.Error("κότα should be decodable after unit 2")
	}
	if Decodable("μήλο", endUnit2) {
		t.Error("μήλο needs μ, η, λ from unit 3")
	}
	// μπ is one sound: knowing μ and π is not enough.
	if Decodable("μπάλα", StepIndex("ψ")) {
		t.Error("μπάλα needs the μπ step")
	}
	if !Decodable("μπάλα", StepIndex("μπ")) {
		t.Error("μπάλα should be decodable once μπ is reached")
	}
}

func TestWordBank(t *testing.T) {
	texts := map[string]bool{}
	pics := map[string]string{}
	for _, w := range Words {
		if texts[w.Text] {
			t.Errorf("duplicate word %q", w.Text)
		}
		texts[w.Text] = true
		if other, ok := pics[w.Picture]; ok {
			t.Errorf("%q and %q share picture %s", w.Text, other, w.Picture)
		}
		pics[w.Picture] = w.Text
		if NeededStep(w.Text) < 0 {
			t.Errorf("%q uses a letter outside Steps", w.Text)
		}
		switch w.Article {
		case "ο", "η", "το":
		default:
			t.Errorf("%q has article %q", w.Text, w.Article)
		}
	}
	// Each unit needs enough new words for a 10-question round.
	ends := []string{"ι", "υ", "ψ", "ντ", "αυ"}
	for _, e := range ends {
		n := 0
		for _, w := range Words {
			if Decodable(w.Text, StepIndex(e)) {
				n++
			}
		}
		t.Logf("decodable up to %s: %d words", e, n)
		if n < 10 {
			t.Errorf("only %d words decodable up to %s", n, e)
		}
	}
}

func TestEveryWordHasAPicture(t *testing.T) {
	for _, w := range Words {
		if b, err := PicturePNG(w); err != nil || len(b) == 0 {
			t.Errorf("%q: no picture (%v)", w.Text, err)
		}
	}
}

// UnitStarts must match the unit comments in Steps.
func TestUnitStarts(t *testing.T) {
	for i, want := range []string{"α", "θ", "ου", "ει", "τσ"} {
		if Steps[UnitStarts[i]] != want {
			t.Errorf("unit %d starts at %q, want %q", i+2, Steps[UnitStarts[i]], want)
		}
	}
	if UnitOf(len(Steps)-1) != NumUnits()-1 || UnitOf(9) != 0 || UnitOf(10) != 1 {
		t.Error("UnitOf")
	}
}
