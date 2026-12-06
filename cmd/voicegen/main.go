// Command voicegen makes the Greek voice clips in game/assets/voice.
//
// It reads the line list in game/voice and can:
//
// Add -set glossa to work on the Γλώσσα game's lines instead of the math game's.
//
//	go run ./cmd/voicegen -script voice_script.csv
//	    write a recording script (key, file, text, note) for a human voice
//
//	go run ./cmd/voicegen -from ~/recordings
//	    convert human recordings named <key>.wav / .m4a / .mp3 / .aiff
//
//	go run ./cmd/voicegen -tts 'espeak-ng -v el -s 140 -w {out} {text}'
//	go run ./cmd/voicegen -tts 'say -v Melina -o {out} {text}'   (macOS)
//	    generate clips with any text-to-speech command
//
// Every clip is trimmed of silence, loudness-normalised and saved as mono
// Ogg Vorbis (needs ffmpeg). Existing clips are kept unless -force is set.
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"school_games/game/voice"
	"school_games/glossa"
)

func main() {
	set := flag.String("set", "math", "which game's lines: math or glossa")
	out := flag.String("out", "", "folder for the .ogg clips (default: the game's assets/voice)")
	script := flag.String("script", "", "write a recording script CSV to this file and exit")
	from := flag.String("from", "", "folder of recordings named <key>.<ext>")
	tts := flag.String("tts", "", "TTS command; {text} and {out} (a .wav/.aiff path) are replaced")
	force := flag.Bool("force", false, "overwrite clips that already exist")
	only := flag.String("only", "", "comma-separated keys to process (default: all)")
	flag.Parse()

	var lines []voice.Line
	switch *set {
	case "math":
		lines = voice.All()
		if *out == "" {
			*out = "game/assets/voice"
		}
	case "glossa":
		for _, l := range glossa.VoiceLines() {
			lines = append(lines, voice.Line{Key: l.Key, Text: l.Text, Note: l.Note})
		}
		if *out == "" {
			*out = "glossagame/assets/voice"
		}
	default:
		log.Fatalf("unknown -set %q (math or glossa)", *set)
	}
	if *only != "" {
		want := map[string]bool{}
		for _, k := range strings.Split(*only, ",") {
			want[strings.TrimSpace(k)] = true
		}
		var sel []voice.Line
		for _, l := range lines {
			if want[l.Key] {
				sel = append(sel, l)
			}
		}
		lines = sel
	}

	if *script != "" {
		if err := writeScript(*script, lines); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("wrote %d lines to %s\n", len(lines), *script)
		return
	}
	if (*from == "") == (*tts == "") {
		log.Fatal("give exactly one of -script, -from or -tts")
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	tmp, err := os.MkdirTemp("", "voicegen")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(tmp)

	made, skipped, missing := 0, 0, 0
	for _, l := range lines {
		dst := filepath.Join(*out, l.Key+".ogg")
		if _, err := os.Stat(dst); err == nil && !*force {
			skipped++
			continue
		}
		var src string
		if *from != "" {
			src = findRecording(*from, l.Key)
			if src == "" {
				fmt.Printf("missing recording: %s  (%s)\n", l.Key, l.Text)
				missing++
				continue
			}
		} else {
			ext := ".wav"
			if strings.Contains(*tts, "say ") {
				ext = ".aiff"
			}
			src = filepath.Join(tmp, l.Key+ext)
			if err := runTTS(*tts, l.Text, src); err != nil {
				log.Fatalf("%s: %v", l.Key, err)
			}
		}
		if err := encode(src, dst); err != nil {
			log.Fatalf("%s: %v", l.Key, err)
		}
		made++
	}
	fmt.Printf("made %d, kept %d existing, %d missing\n", made, skipped, missing)
}

func writeScript(path string, lines []voice.Line) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	f.WriteString("\ufeff") // BOM so Excel/Numbers open the Greek text correctly
	w := csv.NewWriter(f)
	w.Write([]string{"key", "file", "text", "note"})
	for _, l := range lines {
		w.Write([]string{l.Key, l.Key + ".wav", l.Text, l.Note})
	}
	w.Flush()
	return w.Error()
}

func findRecording(dir, key string) string {
	for _, ext := range []string{".wav", ".m4a", ".mp3", ".aiff", ".aif", ".ogg", ".flac"} {
		p := filepath.Join(dir, key+ext)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func runTTS(tmpl, text, out string) error {
	fields := strings.Fields(tmpl)
	for i, f := range fields {
		f = strings.ReplaceAll(f, "{out}", out)
		f = strings.ReplaceAll(f, "{text}", text)
		fields[i] = f
	}
	cmd := exec.Command(fields[0], fields[1:]...)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// encode trims leading/trailing silence, normalises loudness and writes mono Vorbis.
func encode(src, dst string) error {
	const trim = "silenceremove=start_periods=1:start_threshold=-45dB:start_silence=0.03"
	filter := trim + ",areverse," + trim + ",areverse,loudnorm=I=-18:TP=-2:LRA=11"
	cmd := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y", "-i", src,
		"-af", filter, "-ac", "1", "-ar", "22050", "-c:a", "libvorbis", "-q:a", "3", dst)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
