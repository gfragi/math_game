package app

import (
	"os"
	"strings"
	"testing"

	"school_games/engine"
)

func TestAboutTextFitsItsBox(t *testing.T) {
	r, err := engine.NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	a := &App{r: r}
	y := aboutY + 40
	for i, lines := range a.aboutLines() {
		if got := strings.Join(lines, " "); got != aboutText[i] {
			t.Errorf("wrapping changed the text: %q", got)
		}
		for _, l := range lines {
			if w := r.TextWidth(l, "medium"); w > aboutW-2*aboutPad {
				t.Errorf("line too wide (%.0f): %q", w, l)
			}
			y += aboutLine
		}
		y += aboutGap
	}
	if y > codeLink.Button.Y {
		t.Errorf("text ends at %.0f, over the button at %.0f", y, codeLink.Button.Y)
	}
}

func TestReadmeHasTheDisclaimer(t *testing.T) {
	b, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range aboutText {
		if !strings.Contains(string(b), p) {
			t.Errorf("README.md is missing: %q", p)
		}
	}
}

func TestAboutButtonIsAwayFromTheSubjects(t *testing.T) {
	for i := range 2 {
		if c := card(i); aboutButton.Y < c.Y+c.H+60 {
			t.Errorf("the button is too close to subject card %d", i)
		}
	}
}
