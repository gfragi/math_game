package game

import (
	"slices"

	"school_games/engine"
)

// Every world teaches its own unit (Unit.World). The lesson worlds open one
// after the other, when each exercise of the previous one has LevelPassStars.
// The review worlds open with diamonds (Theme.RequiredDiamonds).

// unitOfWorld is the unit a world teaches.
func unitOfWorld(id ThemeID) Unit {
	for _, u := range Units {
		if u.World == id {
			return u
		}
	}
	return Units[0]
}

// passedLevels counts the unit's levels with at least LevelPassStars.
func (s SaveData) passedLevels(u Unit) int {
	n := 0
	for _, lv := range u.Levels {
		if s.LevelHighScores[int(lv.Mode)] >= LevelPassStars {
			n++
		}
	}
	return n
}

// previousUnit is the unit to finish before world id opens. It reports false
// for the first world and for the worlds that open with diamonds.
func previousUnit(id ThemeID) (Unit, bool) {
	u := unitOfWorld(id)
	if u.ID == 0 || Themes[id].RequiredDiamonds > 0 {
		return Unit{}, false
	}
	return Units[u.ID-1], true
}

func (g *Game) isThemeUnlocked(th *Theme) bool {
	if engine.TestMode || slices.Contains(g.saveData.OpenWorlds, themeVoiceKey(th)) {
		return true
	}
	if prev, ok := previousUnit(th.ID); ok {
		return g.saveData.passedLevels(prev) == len(prev.Levels)
	}
	return g.saveData.Diamonds >= th.RequiredDiamonds
}

// isLevelUnlocked: a world's first level is open with the world; a later one
// opens once the level before it scored LevelPassStars. Played levels stay open.
func (g *Game) isLevelUnlocked(m GameMode) bool {
	u := Units[unitOf(m)]
	i := slices.IndexFunc(u.Levels, func(lv Level) bool { return lv.Mode == m })
	switch {
	case i < 0:
		return false
	case engine.TestMode || g.saveData.LevelHighScores[int(m)] > 0:
		return true
	case i == 0:
		return g.isThemeUnlocked(Themes[u.World])
	}
	return g.saveData.LevelHighScores[int(u.Levels[i-1].Mode)] >= LevelPassStars
}

// nextLevel is the level after m in the same world.
func nextLevel(m GameMode) (GameMode, bool) {
	levels := Units[unitOf(m)].Levels
	for i, lv := range levels {
		if lv.Mode == m && i+1 < len(levels) {
			return levels[i+1].Mode, true
		}
	}
	return 0, false
}

// What the «Επόμενο» button does after a round.
type nextAction int

const (
	nextPlay   nextAction = iota // play the returned level
	nextLocked                   // more stars are needed first
	nextWorlds                   // nothing follows directly: show the worlds
)

func (g *Game) afterRound() (GameMode, nextAction) {
	if m, ok := nextLevel(g.mode); ok {
		if g.isLevelUnlocked(m) {
			return m, nextPlay
		}
		return m, nextLocked
	}
	n := int(unitOf(g.mode)) + 1
	if n >= len(Units) {
		return 0, nextWorlds
	}
	th := Themes[Units[n].World]
	if g.isThemeUnlocked(th) {
		return Units[n].Levels[0].Mode, nextPlay
	}
	if _, ok := previousUnit(th.ID); ok {
		return 0, nextLocked
	}
	return 0, nextWorlds // it opens with diamonds, which the world list shows
}

// ---------- Saves from before each world had its own unit ----------

// worldRules is the version of the opening rules a save was made with.
// 0: every world had every unit; Space was open to all and Sweets cost
// oldBakeryDiamonds. 1: one unit per world.
const (
	worldRules        = 1
	oldBakeryDiamonds = 10
)

// keepOpenWorlds moves an older save to the current rules. Whatever the
// child could already enter stays open.
func keepOpenWorlds(s SaveData) SaveData {
	if s.WorldRules >= worldRules {
		return s
	}
	s.WorldRules = worldRules
	s.OpenWorlds = []string{themeVoiceKey(Themes[ThemeSpace])}
	reachedUnit3 := s.LevelHighScores[int(ModeMixed)] >= LevelPassStars
	for m := ModeSymbols; m < NumModes; m++ {
		reachedUnit3 = reachedUnit3 || s.LevelHighScores[int(m)] > 0
	}
	if s.BakeryUnlocked || s.Diamonds >= oldBakeryDiamonds || reachedUnit3 {
		s.OpenWorlds = append(s.OpenWorlds, themeVoiceKey(Themes[ThemeBakery]))
	}
	return s
}
