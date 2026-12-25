package glossagame

import (
	"image/color"

	"school_games/engine"
	"school_games/glossa"
)

// The Γλώσσα worlds are «Το Τρενάκι των Γραμμάτων»: one station per
// textbook unit, then a review station bought with tickets. They live here,
// not in engine.Themes, so the math worlds and these never mix.

// Station is one world of the train.
type Station struct {
	Name   string // title on the card and the station screen
	Mascot string // a word in glossa.Words: its picture and clip are reused
	// Unit is the glossa unit (0 = book unit 2) the station practises, or
	// -1 for the review station.
	Unit int
	// Tickets needed to open it (only the review station needs any).
	Tickets int
	Theme   engine.Theme
}

// ReviewTickets opens the last station. 5 levels x 5 stars is 25 tickets
// a station, so 60 is a little over two stations played well. GUESS: tune
// after playtesting.
const ReviewTickets = 60

func palette(bg, banner, primary, accent, txt color.RGBA) engine.Theme {
	return engine.Theme{
		BgColor: bg, BannerColor: banner, CardBg: color.RGBA{255, 255, 255, 255},
		CardBorder: primary, PrimaryColor: primary, AccentColor: accent,
		ItemColor: accent, ItemSecondary: primary, TextColor: txt,
	}
}

// Stations: each mascot's name only uses letters up to its own unit
// (TestMascotsDecodableInTheirUnit), so the child can read it there.
var Stations = []Station{
	{Name: "Το Λιβάδι", Mascot: "παπί", Unit: 0, Theme: palette(
		color.RGBA{243, 250, 235, 255}, color.RGBA{214, 238, 190, 255},
		color.RGBA{70, 140, 50, 255}, color.RGBA{240, 170, 20, 255}, color.RGBA{40, 70, 30, 255})},
	{Name: "Ο Κήπος με τα Λουλούδια", Mascot: "μέλισσα", Unit: 1, Theme: palette(
		color.RGBA{253, 242, 248, 255}, color.RGBA{248, 214, 232, 255},
		color.RGBA{190, 60, 130, 255}, color.RGBA{150, 90, 210, 255}, color.RGBA{90, 30, 70, 255})},
	{Name: "Η Ακροθαλασσιά", Mascot: "δελφίνι", Unit: 2, Theme: palette(
		color.RGBA{236, 248, 253, 255}, color.RGBA{196, 232, 248, 255},
		color.RGBA{20, 120, 180, 255}, color.RGBA{230, 160, 60, 255}, color.RGBA{15, 60, 95, 255})},
	{Name: "Η Ζούγκλα", Mascot: "λιοντάρι", Unit: 3, Theme: palette(
		color.RGBA{240, 248, 236, 255}, color.RGBA{200, 230, 180, 255},
		color.RGBA{30, 110, 60, 255}, color.RGBA{230, 120, 30, 255}, color.RGBA{25, 60, 35, 255})},
	{Name: "Οι Πάγοι", Mascot: "πιγκουίνος", Unit: 4, Theme: palette(
		color.RGBA{240, 246, 252, 255}, color.RGBA{210, 228, 246, 255},
		color.RGBA{50, 90, 160, 255}, color.RGBA{90, 180, 220, 255}, color.RGBA{30, 50, 90, 255})},
	{Name: "Το Τέρμα: Η Γιορτή", Mascot: "", Unit: -1, Tickets: ReviewTickets, Theme: palette(
		color.RGBA{252, 248, 238, 255}, color.RGBA{250, 228, 190, 255},
		color.RGBA{200, 90, 40, 255}, color.RGBA{60, 150, 200, 255}, color.RGBA{90, 40, 20, 255})},
}

// mascotWord finds a station's mascot in the word bank.
func mascotWord(s Station) (glossa.Word, bool) {
	for _, w := range glossa.Words {
		if w.Text == s.Mascot {
			return w, true
		}
	}
	return glossa.Word{}, false
}

// stationOpen: a unit station opens once the class has reached its first
// step («Φτάσαμε στο…»); the review station opens with tickets.
func (s SaveData) stationOpen(i int) bool {
	st := Stations[i]
	if st.Unit < 0 {
		return engine.TestMode || s.Tickets >= st.Tickets
	}
	first, _ := glossa.UnitRange(st.Unit)
	return s.Reached >= first
}

// stationSteps are the step indexes a station's train shows as wagons:
// its unit's steps the class has reached, or every reached step for review.
func (s SaveData) stationSteps(i int) []int {
	first, last := 0, s.Reached
	if u := Stations[i].Unit; u >= 0 {
		first, last = glossa.UnitRange(u)
		last = min(last, s.Reached)
	}
	var out []int
	for j := first; j <= last; j++ {
		out = append(out, j)
	}
	return out
}

// focusFor sets a generator to practise station i.
func (s SaveData) focusFor(gen *glossa.Generator, i int) {
	gen.Reached = s.Reached
	if u := Stations[i].Unit; u >= 0 {
		gen.Focus = glossa.FocusRange
		gen.FocusFirst, gen.FocusLast = glossa.UnitRange(u)
		return
	}
	gen.Focus = glossa.FocusAll
}

// currentStation is the station of the unit the class is in now.
func (s SaveData) currentStation() int {
	u := glossa.UnitOf(s.Reached)
	for i, st := range Stations {
		if st.Unit == u {
			return i
		}
	}
	return 0
}
