package glossagame

import (
	"testing"

	"school_games/glossa"
	"school_games/xmas"
)

func TestXmasRoundKeepsStationProgress(t *testing.T) {
	g := newTestGame(t)
	g.save.Tickets = ReviewTickets - 4
	g.save.setBest(0, 0, 3)
	g.xmas = true
	g.settleXmas(xmas.Jobs)
	if g.save.XmasBest != glossa.QuestionsPerRound {
		t.Errorf("best is %d, want %d", g.save.XmasBest, glossa.QuestionsPerRound)
	}
	if g.save.Tickets != ReviewTickets+xmas.Jobs-4 || !g.reviewOpened {
		t.Errorf("tickets %d, review opened %v", g.save.Tickets, g.reviewOpened)
	}
	if g.save.levelUnlocked(0, 1) {
		t.Error("the Christmas round opened a level")
	}
	g.settleXmas(2)
	if g.save.XmasBest != glossa.QuestionsPerRound {
		t.Error("a worse round lowered the best score")
	}
}

func TestXmasPictures(t *testing.T) {
	for _, w := range glossa.XmasWords {
		if xmasPicture(w) == nil && !hasEmoji(w) {
			t.Errorf("no picture for %q", w.Text)
		}
	}
}

func hasEmoji(w glossa.Word) bool {
	b, err := glossa.PicturePNG(w)
	return err == nil && len(b) > 0
}
