package glossagame

import (
	"school_games/engine"
	"school_games/glossa"
)

// storageKey is separate from the math game's save, so each subject keeps
// its own progress and either can ship alone later.
const storageKey = "glossa_save"

// LevelPassStars matches the math game: 4 of 5 stars open the next level.
const LevelPassStars = 4

// SaveData is the Γλώσσα progress kept on the device.
type SaveData struct {
	// Reached is the index in glossa.Steps of the last letter or sound the
	// class has reached, set by a grown-up.
	Reached int `json:"reached"`
	// Best is the best stars per level from before the train existed. It
	// is only read, once, to move that progress into StationBest.
	Best map[int]int `json:"best,omitempty"`
	// StationBest is the best stars per station, then per level.
	StationBest map[int]map[int]int `json:"station_best"`
	// Tickets: 1 per star of every round, replays too. They open the
	// review station.
	Tickets int `json:"tickets"`
	// Station is the station the child was last in.
	Station int `json:"station"`
	// Letters counts right and wrong answers per letter key, for a later
	// parent view: [0] right, [1] wrong.
	Letters map[string][2]int `json:"letters,omitempty"`
	// Recent holds the last RecentAnswers answers per step key (a letter,
	// or a digraph such as μπ): true is right. It decides the wagons.
	Recent map[string][]bool `json:"recent,omitempty"`
	// The Christmas round: best stars out of 5, and the jobs of the last
	// round, so the next one can use others.
	XmasBest int      `json:"xmas_best,omitempty"`
	XmasSeen []string `json:"xmas_seen,omitempty"`
	// VoiceOff: the child or a grown-up muted the narration.
	VoiceOff bool `json:"voice_off,omitempty"`
}

func defaultSave() SaveData {
	return SaveData{
		Reached:     glossa.StepIndex("ι"), // end of unit 2 «Η παρέα»; a grown-up moves it
		StationBest: map[int]map[int]int{},
		Letters:     map[string][2]int{},
		Recent:      map[string][]bool{},
	}
}

// RecentAnswers and WagonRight: a step earns its wagon with WagonRight
// right of its last RecentAnswers answers. GUESS: same 80% as the math
// parent view; tune after playtesting.
const (
	RecentAnswers = 5
	WagonRight    = 4
)

func normalize(s SaveData) SaveData {
	if s.StationBest == nil {
		s.StationBest = map[int]map[int]int{}
	}
	if s.Letters == nil {
		s.Letters = map[string][2]int{}
	}
	if s.Recent == nil {
		s.Recent = map[string][]bool{}
	}
	if s.Reached < 0 || s.Reached >= len(glossa.Steps) {
		s.Reached = defaultSave().Reached
	}
	if s.Station < 0 || s.Station >= len(Stations) {
		s.Station = 0
	}
	// A save from before the train: its levels count for the station of
	// the class's current unit, and its stars become tickets. Nothing the
	// child earned is lost.
	if len(s.Best) > 0 {
		cur := s.currentStation()
		if s.StationBest[cur] == nil {
			s.StationBest[cur] = map[int]int{}
		}
		for l, b := range s.Best {
			s.Tickets += b
			if b > s.StationBest[cur][l] {
				s.StationBest[cur][l] = b
			}
		}
		s.Station = cur
		s.Best = nil
	}
	return s
}

func loadSave() SaveData {
	s := defaultSave()
	if !engine.LoadJSON(storageKey, &s) {
		return testModeSave(defaultSave())
	}
	return testModeSave(normalize(s))
}

// testModeSave starts engine.TestMode with every letter reached, which opens
// every station. «Φτάσαμε στο…» can still be moved to try an earlier point.
func testModeSave(s SaveData) SaveData {
	if engine.TestMode {
		s.Reached = len(glossa.Steps) - 1
	}
	return s
}

func (s SaveData) store() { engine.SaveJSON(storageKey, s) }

func (s *SaveData) record(key string, right bool) {
	c := s.Letters[key]
	if right {
		c[0]++
	} else {
		c[1]++
	}
	s.Letters[key] = c
	s.remember(key, right)
}

// remember keeps the last RecentAnswers answers for a step key.
func (s *SaveData) remember(key string, right bool) {
	r := append(s.Recent[key], right)
	if len(r) > RecentAnswers {
		r = r[len(r)-RecentAnswers:]
	}
	s.Recent[key] = r
}

// hasWagon reports whether the child has earned step i's wagon.
func (s SaveData) hasWagon(i int) bool {
	n := 0
	for _, ok := range s.Recent[glossa.Steps[i]] {
		if ok {
			n++
		}
	}
	return n >= WagonRight
}

// wagons counts the earned wagons among steps.
func (s SaveData) wagons(steps []int) int {
	n := 0
	for _, i := range steps {
		if s.hasWagon(i) {
			n++
		}
	}
	return n
}

func (s SaveData) best(station int, l glossa.Level) int {
	return s.StationBest[station][int(l)]
}

func (s *SaveData) setBest(station int, l glossa.Level, stars int) {
	if s.StationBest[station] == nil {
		s.StationBest[station] = map[int]int{}
	}
	if stars > s.StationBest[station][int(l)] {
		s.StationBest[station][int(l)] = stars
	}
}

// levelUnlocked: in every station level 1 is open; a later level opens
// once the one before scored LevelPassStars. Levels played stay open.
func (s SaveData) levelUnlocked(station int, l glossa.Level) bool {
	if l <= 0 {
		return true
	}
	if l >= glossa.NumLevels {
		return false
	}
	return engine.TestMode || s.best(station, l-1) >= LevelPassStars || s.best(station, l) > 0
}

// Texts for the reset dialog in the parent view.
const (
	ResetWipes = "Αστέρια, εισιτήρια, βαγόνια, επίπεδα, στατιστικά."
	ResetKeeps = "Το «Φτάσαμε στο…» (πρόοδος της τάξης) και η φωνή."
)

// resetSave returns a fresh save that keeps only the grown-up settings:
// where the class has reached, and the voice switch. Anything else the child
// earned goes, including fields added later.
func resetSave(old SaveData) SaveData {
	s := defaultSave()
	s.Reached, s.VoiceOff = old.Reached, old.VoiceOff
	return s
}
