package game

import (
	"bytes"
	"embed"
	"io"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

// Voice clips are embedded so the game works offline (web and native).
// See game/voice/lines.go for the list and cmd/voicegen to (re)make them.
//
//go:embed assets/voice
var voiceFS embed.FS

// gapFrames is the pause between two clips of one sentence (60 TPS → ~70 ms).
const gapFrames = 4

// Narrator plays a queue of voice clips back to back.
// Say replaces whatever is playing, so a new prompt never overlaps an old one.
// A missing clip is skipped, so the game still works with a partial set.
type Narrator struct {
	ctx     *audio.Context
	clips   fs.FS
	cache   map[string][]byte
	queue   []string
	cur     *audio.Player
	gap     int
	Enabled bool
}

func NewNarrator(ctx *audio.Context) *Narrator {
	sub, err := fs.Sub(voiceFS, "assets/voice")
	if err != nil {
		sub = nil
	}
	return &Narrator{ctx: ctx, clips: sub, cache: map[string][]byte{}, Enabled: true}
}

// Say stops the current speech and speaks the given clips in order.
func (n *Narrator) Say(keys ...string) {
	if n == nil {
		return
	}
	n.Stop()
	if !n.Enabled {
		return
	}
	n.queue = append(n.queue, keys...)
	n.Update() // start the first clip this frame
}

// Stop silences the narrator and clears the queue.
func (n *Narrator) Stop() {
	if n == nil {
		return
	}
	if n.cur != nil {
		n.cur.Pause()
		_ = n.cur.Close()
		n.cur = nil
	}
	n.queue = n.queue[:0]
	n.gap = 0
}

// Speaking reports whether a clip is playing or queued.
func (n *Narrator) Speaking() bool {
	return n != nil && (n.cur != nil || len(n.queue) > 0)
}

// Update advances the queue; call it once per game tick.
func (n *Narrator) Update() {
	if n == nil || n.ctx == nil {
		return
	}
	if n.cur != nil {
		if n.cur.IsPlaying() {
			return
		}
		_ = n.cur.Close()
		n.cur = nil
		n.gap = gapFrames
	}
	if n.gap > 0 {
		n.gap--
		return
	}
	for len(n.queue) > 0 {
		key := n.queue[0]
		n.queue = n.queue[1:]
		pcm := n.load(key)
		if len(pcm) == 0 {
			continue
		}
		n.cur = n.ctx.NewPlayerFromBytes(pcm)
		n.cur.Play()
		return
	}
}

// load decodes a clip on first use and caches the PCM.
func (n *Narrator) load(key string) []byte {
	if pcm, ok := n.cache[key]; ok {
		return pcm
	}
	var pcm []byte
	if n.clips != nil {
		if data, err := fs.ReadFile(n.clips, key+".ogg"); err == nil {
			if s, err := vorbis.DecodeWithSampleRate(sampleRate, bytes.NewReader(data)); err == nil {
				pcm, _ = io.ReadAll(s)
			}
		}
	}
	n.cache[key] = pcm // nil marks a missing clip so we don't retry
	return pcm
}

// HasClip reports whether an embedded clip exists for key.
func HasClip(key string) bool {
	_, err := fs.Stat(voiceFS, "assets/voice/"+key+".ogg")
	return err == nil
}
