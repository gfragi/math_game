# Greek voice prompts (Φωνή)

Both games speak: the math game (`game/voice/lines.go`, clips in `game/assets/voice`)
and Γλώσσα (`glossa/voice.go`, clips in `glossagame/assets/voice`: phrases, letter
names and every word in the bank). Add `-set glossa` to the `cmd/voicegen` commands
below to work on Γλώσσα. The player itself is `engine/narrator.go`, shared by both.

Every instruction the child sees is also spoken in Greek, from audio clips
that ship inside the game. Nothing is fetched at run time, so the voice works
offline on the web build and on macOS, and no text is sent to any service.

## How it works

| Piece | File | Role |
|---|---|---|
| Line list | `game/voice/lines.go` | Every clip: key, Greek text, note for the speaker. The single source for the game and the generator. |
| Clips | `game/assets/voice/<key>.ogg` | Mono Ogg Vorbis, 22.05 kHz, embedded with `go:embed`. |
| Narrator | `engine/narrator.go` | Plays a queue of clips back to back. A new `Say` stops the old one. A missing clip is skipped. |
| Wiring | `game/math.go`, `game/game.go`, `game/voice_ui.go` | Which clips each question, hint and screen says. Speaker toggle and replay button. |
| Generator | `cmd/voicegen` | Makes clips from a TTS command or from human recordings, and exports a recording script. |

**Sentences with numbers are built from pieces.** "Το 5 χωρίζεται σε 2 και ...;"
is spoken as `Το` + `πέντε` + `χωρίζεται σε` + `δύο` + `και πόσα;`. That keeps
the set at 199 clips for all three units and the Christmas round instead of several hundred
full sentences.
The cost is slightly choppier prosody at the joins; a human recording with a
steady, neutral tone on the number clips hides most of it.

All counted objects are neuter nouns, so the numbers use neuter forms
(ένα, τρία, τέσσερα). A new world with a masculine or feminine object needs
extra number clips, as the κουραμπιέδες of the Christmas round do (τρεις, τέσσερις).

The Christmas texts are in `game/voice/xmas.go` and `glossa/xmas.go`; the maths
clips are cut from the texts at the numbers.

## What the child hears

- **Question start:** the prompt, then the sub-prompt.
- **Wrong answer:** only the new hint ("Όχι τρία! ...").
- **Correct answer:** a short praise (Μπράβο / Σωστά / Τέλεια).
- **Unit 2 (+/−):** "πέντε συν δύο", stories told by the world's hero, and the matching hints.
- **Unit 3 (practice):** symbols, neighbours, the number mushroom, column addition and picture stories, from the same number clips.
- **Γλώσσα sentences:** the narrator reads the instruction, never the sentence: reading it is the exercise.
- **Counting (level 1):** tapping an item says its number.
- **Screens:** world list, level list, locked world or level, end of round, help card.
- **Replay:** tap the speech bubble, the mascot, or the round speaker button.
- **Mute:** the speaker button next to «?». The choice is saved with the progress.

## Making the clips

Needs Go and `ffmpeg`. Each clip is trimmed of silence and loudness-normalised.
Existing clips are kept unless you pass `-force`.

```bash
# Current voice: Azure neural "el-GR-AthinaNeural" (free F0 tier, ~3,000 characters for both games)
go run ./cmd/voicegen -script lines.csv
python3 tools/azure_tts.py --lines lines.csv --voice el-GR-AthinaNeural --out azure_athina
go run ./cmd/voicegen -force -from azure_athina

# Robot placeholder (no account needed)
go run ./cmd/voicegen -force -tts 'espeak-ng -v el -s 135 -p 55 -w {out} {text}'

# macOS "say -v Melina" also works, but Apple's licence allows system voices
# only for personal, non-commercial use, not on the public site.

# Human recordings: export the script, record one file per row, convert
go run ./cmd/voicegen -script voice_script.csv
go run ./cmd/voicegen -force -from ~/Desktop/recordings   # <key>.wav/.m4a/.mp3/.aiff

# Redo a few clips only
go run ./cmd/voicegen -force -from ~/Desktop/recordings -only n03,bond_and
```

Tips for recording: one take per file, a quiet room, the phone or Mac about
20 cm away, and a calm, warm tone. Number clips (`n00`…`n10`) and the short
joining clips (`bond_the`, `bond_split`, `or`, …) should sound flat, like the
middle of a sentence, so they join smoothly.

## Tests

`go test ./game/` checks that every question asks only for known clips, that
every line has a clip that decodes, and that the help clip's "4 stars" still
matches `LevelPassStars`.
