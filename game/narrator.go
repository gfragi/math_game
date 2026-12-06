package game

import (
	"embed"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2/audio"

	"school_games/engine"
)

// Voice clips are embedded so the game works offline (web and native).
// See game/voice/lines.go for the list and cmd/voicegen to (re)make them.
//
//go:embed assets/voice
var voiceFS embed.FS

// Narrator is the shared clip player from the engine.
type Narrator = engine.Narrator

func voiceClips() fs.FS {
	sub, err := fs.Sub(voiceFS, "assets/voice")
	if err != nil {
		return nil
	}
	return sub
}

func NewNarrator(ctx *audio.Context) *Narrator { return engine.NewNarrator(ctx, voiceClips()) }

// HasClip reports whether an embedded clip exists for key.
func HasClip(key string) bool {
	_, err := fs.Stat(voiceFS, "assets/voice/"+key+".ogg")
	return err == nil
}
