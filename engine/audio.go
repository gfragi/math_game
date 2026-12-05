package engine

import (
	"bytes"
	"encoding/binary"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const sampleRate = 44100

// SampleRate is the audio context's rate; clips are decoded to it.
const SampleRate = sampleRate

// AudioManager synthesizes and plays procedural audio cues without external assets.
type AudioManager struct {
	ctx           *audio.Context
	sndClick      []byte
	sndCorrect    []byte
	sndWrong      []byte
	sndFanfare    []byte
	sndCountNotes [][]byte
}

func NewAudioManager() *AudioManager {
	// Ebitengine allows one audio context per process; every subject
	// game shares it.
	ctx := audio.CurrentContext()
	if ctx == nil {
		ctx = audio.NewContext(sampleRate)
	}
	am := &AudioManager{
		ctx: ctx,
	}
	am.initSounds()
	return am
}

// Context is the shared audio context, for players outside the engine
// (for example a narrator playing voice clips).
func (a *AudioManager) Context() *audio.Context { return a.ctx }

func (a *AudioManager) initSounds() {
	a.sndClick = synthesizeTone(880, 0.05, 0.2, "pop")
	a.sndWrong = synthesizeWobble(220, 160, 0.35, 0.25)
	a.sndCorrect = synthesizeArpeggio([]float64{523.25, 659.25, 783.99, 1046.50}, 0.08, 0.35)
	a.sndFanfare = synthesizeFanfare()

	// 10 musical notes for counting 1 to 10 (Pentatonic / Major scale: C4, D4, E4, F4, G4, A4, B4, C5, D5, E5)
	notes := []float64{
		261.63, 293.66, 329.63, 349.23, 392.00,
		440.00, 493.88, 523.25, 587.33, 659.25,
	}
	a.sndCountNotes = make([][]byte, len(notes))
	for i, f := range notes {
		a.sndCountNotes[i] = synthesizeTone(f, 0.18, 0.3, "chime")
	}
}

func (a *AudioManager) PlayClick() {
	a.play(a.sndClick)
}

func (a *AudioManager) PlayCorrect() {
	a.play(a.sndCorrect)
}

func (a *AudioManager) PlayWrong() {
	a.play(a.sndWrong)
}

func (a *AudioManager) PlayFanfare() {
	a.play(a.sndFanfare)
}

func (a *AudioManager) PlayCount(number int) {
	if number < 1 {
		number = 1
	}
	if number > len(a.sndCountNotes) {
		number = len(a.sndCountNotes)
	}
	a.play(a.sndCountNotes[number-1])
}

func (a *AudioManager) play(b []byte) {
	if a == nil || a.ctx == nil || len(b) == 0 {
		return
	}
	p := a.ctx.NewPlayerFromBytes(b)
	p.Play()
}

// synthesizeTone creates a 16-bit stereo PCM tone with envelope
func synthesizeTone(freq, duration, volume float64, waveType string) []byte {
	numSamples := int(float64(sampleRate) * duration)
	buf := new(bytes.Buffer)

	for i := 0; i < numSamples; i++ {
		t := float64(i) / float64(sampleRate)
		progress := float64(i) / float64(numSamples)

		// Envelope
		var env float64
		if progress < 0.1 {
			env = progress / 0.1
		} else {
			env = math.Exp(-3.5 * (progress - 0.1))
		}

		// Waveform
		var val float64
		switch waveType {
		case "pop":
			val = math.Sin(2*math.Pi*freq*t) * (1.0 - progress)
		case "chime":
			// Fundamental + soft overtone
			val = 0.75*math.Sin(2*math.Pi*freq*t) + 0.25*math.Sin(4*math.Pi*freq*t)
		default:
			val = math.Sin(2 * math.Pi * freq * t)
		}

		sample := int16(val * env * volume * 32767)
		// Write stereo 16-bit
		binary.Write(buf, binary.LittleEndian, sample)
		binary.Write(buf, binary.LittleEndian, sample)
	}

	// 4-byte align
	pad := (4 - (buf.Len() % 4)) % 4
	for i := 0; i < pad; i++ {
		buf.WriteByte(0)
	}

	return buf.Bytes()
}

// synthesizeWobble makes a gentle slide down wobble (not a harsh buzzer!)
func synthesizeWobble(startFreq, endFreq, duration, volume float64) []byte {
	numSamples := int(float64(sampleRate) * duration)
	buf := new(bytes.Buffer)

	phase := 0.0
	for i := 0; i < numSamples; i++ {
		progress := float64(i) / float64(numSamples)
		freq := startFreq + (endFreq-startFreq)*progress + 8.0*math.Sin(progress*math.Pi*8)
		phase += 2 * math.Pi * freq / float64(sampleRate)

		// Soft bell envelope
		env := math.Sin(progress * math.Pi)
		sample := int16(math.Sin(phase) * env * volume * 32767)

		binary.Write(buf, binary.LittleEndian, sample)
		binary.Write(buf, binary.LittleEndian, sample)
	}

	pad := (4 - (buf.Len() % 4)) % 4
	for i := 0; i < pad; i++ {
		buf.WriteByte(0)
	}

	return buf.Bytes()
}

// synthesizeArpeggio combines ascending notes for victory / correct
func synthesizeArpeggio(freqs []float64, noteDur, volume float64) []byte {
	buf := new(bytes.Buffer)

	for _, freq := range freqs {
		noteBytes := synthesizeTone(freq, noteDur, volume, "chime")
		buf.Write(noteBytes)
	}

	pad := (4 - (buf.Len() % 4)) % 4
	for i := 0; i < pad; i++ {
		buf.WriteByte(0)
	}
	return buf.Bytes()
}

// synthesizeFanfare generates celebratory end-of-round fanfare
func synthesizeFanfare() []byte {
	melody := []struct {
		freq float64
		dur  float64
	}{
		{523.25, 0.12}, // C5
		{523.25, 0.12}, // C5
		{523.25, 0.12}, // C5
		{659.25, 0.36}, // E5
		{587.33, 0.16}, // D5
		{783.99, 0.50}, // G5
	}

	buf := new(bytes.Buffer)
	for _, m := range melody {
		b := synthesizeTone(m.freq, m.dur, 0.35, "chime")
		buf.Write(b)
	}

	pad := (4 - (buf.Len() % 4)) % 4
	for i := 0; i < pad; i++ {
		buf.WriteByte(0)
	}
	return buf.Bytes()
}
