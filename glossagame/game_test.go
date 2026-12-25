package glossagame

import (
	"math/rand"
	"testing"

	"school_games/engine"
	"school_games/glossa"
)

// newTestGame builds a Game without a renderer or audio, enough for the
// answer logic.
func newTestGame(t *testing.T) *Game {
	t.Helper()
	g := &Game{save: defaultSave()}
	g.gen = glossa.Generator{Rand: rand.New(rand.NewSource(3)), Reached: g.save.Reached}
	return g
}

func TestUnlockRule(t *testing.T) {
	s := defaultSave()
	if !s.levelUnlocked(0, 0) || s.levelUnlocked(0, 1) {
		t.Fatal("only level 1 open at start")
	}
	s.setBest(0, 0, LevelPassStars-1)
	if s.levelUnlocked(0, 1) {
		t.Error("3 stars should not open level 2")
	}
	s.setBest(0, 0, LevelPassStars)
	if !s.levelUnlocked(0, 1) {
		t.Error("4 stars should open level 2")
	}
	if s.levelUnlocked(1, 1) {
		t.Error("levels open per station")
	}
}

func TestNormalizeFixesBadReached(t *testing.T) {
	s := normalize(SaveData{Reached: 999, Station: 42})
	if s.Reached != defaultSave().Reached || s.StationBest == nil || s.Letters == nil || s.Recent == nil || s.Station != 0 {
		t.Errorf("normalize = %+v", s)
	}
}

func TestSpellWordFillsInOrder(t *testing.T) {
	g := newTestGame(t)
	g.qs = []glossa.Question{g.gen.Round(glossa.LevelSpellWord)[0]}
	g.grades = make([]int, 1)
	g.loadQuestion()
	answer := append([]string(nil), g.q.Answer...)
	for i, k := range answer {
		if g.filled != i {
			t.Fatalf("filled = %d, want %d", g.filled, i)
		}
		if r := g.answer(k); r == ignored || r == wrongKey {
			t.Fatalf("key %q rejected", k)
		}
	}
	if g.filled != len(answer) || g.attempts != 0 {
		t.Errorf("filled %d attempts %d", g.filled, g.attempts)
	}
	for i, s := range g.q.Shown {
		if s != g.orig[i] {
			t.Errorf("slot %d shows %q, want %q", i, s, g.orig[i])
		}
	}
}

func TestWrongKeyIsDisabledUntilTheNextLetter(t *testing.T) {
	g := newTestGame(t)
	g.qs = []glossa.Question{g.gen.Round(glossa.LevelMissingLetter)[0]}
	g.grades = make([]int, 1)
	g.loadQuestion()
	want := g.q.Answer[0]
	var bad string
	for _, k := range g.q.Keys {
		if k != want {
			bad = k
			break
		}
	}
	if g.answer(bad) != wrongKey || g.answer(bad) != ignored {
		t.Fatal("a wrong key should count once, then be disabled")
	}
	if g.attempts != 1 {
		t.Errorf("attempts = %d", g.attempts)
	}
	if g.answer(want) != wordDone {
		t.Error("the right key should finish a one-blank word")
	}
}

// Every clip a round can ask for exists, and each clip decodes.
func TestVoiceClips(t *testing.T) {
	n := engine.NewNarrator(nil, voiceClips())
	for _, l := range glossa.VoiceLines() {
		if pcm := n.Load(l.Key); len(pcm) < 4410 {
			t.Errorf("clip %s (%q) missing or empty: run go run ./cmd/voicegen -set glossa", l.Key, l.Text)
		}
	}
	known := map[string]bool{}
	for _, l := range glossa.VoiceLines() {
		known[l.Key] = true
	}
	for reached := range glossa.Steps {
		gen := glossa.Generator{Rand: rand.New(rand.NewSource(int64(reached))), Reached: reached}
		for lv := glossa.Level(0); lv < glossa.NumLevels; lv++ {
			for _, q := range gen.Round(lv) {
				for _, k := range append(q.PromptVoice(), q.HintVoice()...) {
					if !known[k] {
						t.Fatalf("level %d asks for unknown clip %s", lv, k)
					}
				}
			}
		}
	}
	if glossa.VoicePassStars != LevelPassStars {
		t.Fatalf("done_retry clip says %d stars, LevelPassStars is %d", glossa.VoicePassStars, LevelPassStars)
	}
}

// The later levels can be solved from start to finish, and do not touch the
// letter statistics that earn wagons.
func TestLaterLevelsCanBeSolved(t *testing.T) {
	g := newTestGame(t)
	g.gen.Reached = len(glossa.Steps) - 1
	for lv := glossa.LevelAccent; lv < glossa.NumLevels; lv++ {
		g.qs = g.gen.Round(lv)
		g.grades = make([]int, len(g.qs))
		for g.qi = range g.qs {
			g.loadQuestion()
			answer := append([]string(nil), g.q.Answer...)
			for i, k := range answer {
				want := rightKey
				if i == len(answer)-1 {
					want = wordDone
				}
				if r := g.answer(k); r != want {
					t.Fatalf("level %d: key %q gave %v, want %v", lv, k, r, want)
				}
				if lv == glossa.LevelSentence && g.answer(k) != ignored {
					t.Fatalf("a word already in the sentence must not count again")
				}
			}
			for i, s := range g.q.Shown {
				if s != g.orig[i] {
					t.Errorf("level %d: slot %d shows %q, want %q", lv, i, s, g.orig[i])
				}
			}
		}
	}
	if len(g.save.Letters) != 0 || g.attempts != 0 {
		t.Errorf("letters %v attempts %d", g.save.Letters, g.attempts)
	}
}

// Cards and tiles must not overlap or leave the screen.
func TestNewLayoutsFit(t *testing.T) {
	last := levelCard(int(glossa.NumLevels) - 1)
	if last.Y+last.H > 545 { // the train's engine starts at 552
		t.Errorf("level cards end at %v, over the train", last.Y+last.H)
	}
	a, b := wordKey(0, 6), wordKey(5, 6)
	if a.X < 0 || b.X+b.W > sw {
		t.Errorf("six word tiles span %v to %v", a.X, b.X+b.W)
	}
}
