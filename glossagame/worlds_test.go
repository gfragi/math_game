package glossagame

import (
	"encoding/json"
	"math/rand"
	"testing"

	"school_games/glossa"
)

// The child should be able to read a mascot's name in its own station.
func TestMascotsDecodableInTheirUnit(t *testing.T) {
	for _, st := range Stations {
		if st.Unit < 0 {
			continue
		}
		w, ok := mascotWord(st)
		if !ok {
			t.Fatalf("%s: mascot %q is not in glossa.Words (its picture and clip come from there)", st.Name, st.Mascot)
		}
		_, last := glossa.UnitRange(st.Unit)
		if !glossa.Decodable(w.Text, last) {
			t.Errorf("%s: %q needs step %d, after the unit's last step %d", st.Name, w.Text, glossa.NeededStep(w.Text), last)
		}
	}
}

func TestEveryUnitHasOneStationAndReviewIsLast(t *testing.T) {
	seen := map[int]bool{}
	for _, st := range Stations[:len(Stations)-1] {
		if seen[st.Unit] || st.Unit < 0 {
			t.Fatalf("bad unit %d at %s", st.Unit, st.Name)
		}
		seen[st.Unit] = true
	}
	if len(seen) != glossa.NumUnits() {
		t.Errorf("%d unit stations for %d units", len(seen), glossa.NumUnits())
	}
	if Stations[len(Stations)-1].Unit != -1 {
		t.Error("the review station should be last")
	}
}

func TestStationsOpenWithTheClass(t *testing.T) {
	s := defaultSave() // class at ι, end of unit 2
	if !s.stationOpen(0) || s.stationOpen(1) {
		t.Fatal("only the first station is open at ι")
	}
	s.Reached = glossa.StepIndex("θ")
	if !s.stationOpen(1) || s.stationOpen(2) {
		t.Error("θ opens station 2 only")
	}
	review := len(Stations) - 1
	if s.stationOpen(review) {
		t.Error("review station needs tickets")
	}
	s.Tickets = ReviewTickets
	if !s.stationOpen(review) {
		t.Error("enough tickets open the review station")
	}
}

// An old save keeps every star: they become tickets and the levels stay
// open in the station of the class's unit.
func TestOldSaveMigrates(t *testing.T) {
	old := `{"reached":12,"best":{"0":5,"1":4,"2":2}}`
	s := defaultSave()
	if err := json.Unmarshal([]byte(old), &s); err != nil {
		t.Fatal(err)
	}
	s = normalize(s)
	cur := s.currentStation()
	if cur != 1 {
		t.Fatalf("reached μ is unit 3, station 1; got %d", cur)
	}
	if s.Tickets != 11 || s.best(cur, 0) != 5 || s.best(cur, 2) != 2 || s.Best != nil {
		t.Errorf("migrated = %+v", s)
	}
	if !s.levelUnlocked(cur, 2) || s.Station != cur {
		t.Error("old progress should stay open")
	}
	again := normalize(s)
	if again.Tickets != 11 {
		t.Error("migration must run once")
	}
}

func TestWagonNeedsFourOfLastFive(t *testing.T) {
	s := defaultSave()
	i := glossa.StepIndex("τ")
	for _, r := range []bool{true, true, true, false} {
		s.record("τ", r)
	}
	if s.hasWagon(i) {
		t.Fatal("3 of 4 is not enough")
	}
	s.record("τ", true)
	if !s.hasWagon(i) {
		t.Fatal("4 of last 5 earns the wagon")
	}
	s.record("τ", false)
	s.record("τ", false)
	if s.hasWagon(i) {
		t.Error("the wagon follows the last 5 answers")
	}
}

func TestSettleRoundGivesTicketsAndWagons(t *testing.T) {
	g := newTestGame(t)
	g.station, g.level = 0, 0
	before := g.wagonSnapshot()
	for k := 0; k < WagonRight; k++ {
		g.save.record("π", true)
	}
	g.save.Tickets = ReviewTickets - 3
	g.settleRound(4, before)
	if g.save.Tickets != ReviewTickets+1 || g.lastTickets != 4 {
		t.Errorf("tickets %d last %d", g.save.Tickets, g.lastTickets)
	}
	if len(g.newWagons) != 1 || g.newWagons[0] != "π" {
		t.Errorf("new wagons %v", g.newWagons)
	}
	if !g.reviewOpened || !g.justUnlocked {
		t.Errorf("reviewOpened %v justUnlocked %v", g.reviewOpened, g.justUnlocked)
	}
}

// In a station most questions use the station's own letters.
func TestStationRoundsFocusOnTheUnit(t *testing.T) {
	s := defaultSave()
	s.Reached = glossa.StepIndex("ψ") // end of unit 4
	gen := glossa.Generator{Rand: rand.New(rand.NewSource(7))}
	s.focusFor(&gen, 1) // unit 3: θ μ η γ λ χ ζ υ
	first, last := glossa.UnitRange(1)
	for lv := glossa.LevelFirstLetter; lv < glossa.NumLevels; lv++ {
		in := 0
		for _, q := range gen.Round(lv) {
			for _, gr := range glossa.Graphemes(q.Word.Text) {
				if i := glossa.StepIndex(gr); i >= first && i <= last {
					in++
					break
				}
			}
		}
		if in < glossa.FocusShare {
			t.Errorf("level %d: %d of %d questions use unit 3", lv, in, glossa.QuestionsPerRound)
		}
	}
}

func TestDigraphWagonsComeFromWords(t *testing.T) {
	g := newTestGame(t)
	g.q = glossa.Question{Level: glossa.LevelSpellWord, Word: glossa.Word{Text: "μπάλα"}}
	for k := 0; k < WagonRight; k++ {
		g.recordDigraphs()
	}
	if !g.save.hasWagon(glossa.StepIndex("μπ")) {
		t.Error("words with μπ right at first try should earn the μπ wagon")
	}
}

// The spoken station names and ticket count match what the screen shows.
func TestStationVoiceMatches(t *testing.T) {
	if len(glossa.StationNames) != len(Stations) {
		t.Fatalf("%d spoken names for %d stations", len(glossa.StationNames), len(Stations))
	}
	for i, st := range Stations {
		if glossa.StationNames[i] != st.Name {
			t.Errorf("station %d: says %q, shows %q", i, glossa.StationNames[i], st.Name)
		}
	}
	if glossa.VoiceReviewTickets != ReviewTickets {
		t.Errorf("clips say %d tickets, ReviewTickets is %d", glossa.VoiceReviewTickets, ReviewTickets)
	}
}
