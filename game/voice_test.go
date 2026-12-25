package game

import (
	"io/fs"
	"testing"

	"school_games/engine"
	"school_games/game/voice"
)

// Every clip a generated question asks for must be a known line with an embedded file.
func TestQuestionVoiceClipsExist(t *testing.T) {
	for _, id := range ThemeOrder {
		th := Themes[id]
		for _, mode := range append(allLessons(), ModeNumberWord) {
			for round := 0; round < RoundsPerGame; round++ {
				for i := 0; i < 50; i++ { // questions are random; sample many
					q := GenerateQuestion(mode, round, th)
					if len(q.PromptVoice) == 0 || len(q.SubVoice) == 0 {
						t.Fatalf("mode %d theme %v: question %q has no voice", mode, id, q.Prompt)
					}
					for _, k := range append(q.PromptVoice, q.SubVoice...) {
						if !voice.Has(k) {
							t.Fatalf("mode %d: unknown voice key %q", mode, k)
						}
					}
				}
			}
		}
	}
}

func TestEveryLineHasAClip(t *testing.T) {
	for _, l := range voice.All() {
		if !HasClip(l.Key) {
			t.Errorf("no clip for %s (%q): run go run ./cmd/voicegen", l.Key, l.Text)
		}
	}
}

// The help clip says a level needs this many stars; keep it in step with the rule.
func TestHelpClipMatchesPassStars(t *testing.T) {
	if voice.HelpPassStars != LevelPassStars {
		t.Fatalf("help clip says %d stars but LevelPassStars is %d: update voice.Help and re-record it",
			voice.HelpPassStars, LevelPassStars)
	}
}

// Each embedded clip must decode as Vorbis at the game's sample rate.
func TestClipsDecode(t *testing.T) {
	n := engine.NewNarrator(nil, mustSubVoiceFS(t))
	for _, l := range voice.All() {
		if pcm := n.Load(l.Key); len(pcm) < sampleRate/10 { // < ~25 ms of stereo 16-bit audio
			t.Errorf("clip %s decoded to %d bytes", l.Key, len(pcm))
		}
	}
}

func mustSubVoiceFS(t *testing.T) fs.FS {
	t.Helper()
	sub, err := fs.Sub(voiceFS, "assets/voice")
	if err != nil {
		t.Fatal(err)
	}
	return sub
}
