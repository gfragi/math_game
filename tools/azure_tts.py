#!/usr/bin/env python3
"""Make the game's Greek voice clips with Azure neural text-to-speech (free F0 tier).

Reads the line list (the CSV from `go run ./cmd/voicegen -script lines.csv`,
or a key<TAB>text TSV) and writes <out>/<key>.wav. Standard library only.
Then convert: go run ./cmd/voicegen -force -from <out>

Setup: put your key and region in azure.env in the current folder (never commit it):
    AZURE_SPEECH_KEY=...
    AZURE_SPEECH_REGION=westeurope

Usage:
    python3 tools/azure_tts.py --samples                  # one test sentence per Greek voice
    python3 tools/azure_tts.py --lines lines.csv --voice el-GR-AthinaNeural
"""
import argparse
import os
import pathlib
import sys
import time
import urllib.error
import urllib.request
from xml.sax.saxutils import escape

import csv

HERE = pathlib.Path.cwd()
VOICES = ["el-GR-AthinaNeural", "el-GR-NestorasNeural"]
SAMPLE = "Το πέντε χωρίζεται σε δύο και πόσα; Μπράβο! Πολύ καλή σκέψη!"


def load_env():
    env = {}
    f = HERE / "azure.env"
    if f.exists():
        for line in f.read_text(encoding="utf-8").splitlines():
            if "=" in line and not line.strip().startswith("#"):
                k, v = line.split("=", 1)
                env[k.strip()] = v.strip()
    key = os.environ.get("AZURE_SPEECH_KEY") or env.get("AZURE_SPEECH_KEY")
    region = os.environ.get("AZURE_SPEECH_REGION") or env.get("AZURE_SPEECH_REGION")
    if not key or not region:
        sys.exit("Missing AZURE_SPEECH_KEY / AZURE_SPEECH_REGION (put them in azure.env)")
    return key, region


def synth(key, region, voice, text, rate, out):
    ssml = (
        '<speak version="1.0" xml:lang="el-GR" xmlns="http://www.w3.org/2001/10/synthesis">'
        f'<voice name="{voice}"><prosody rate="{rate}">{escape(text)}</prosody></voice></speak>'
    )
    req = urllib.request.Request(
        f"https://{region}.tts.speech.microsoft.com/cognitiveservices/v1",
        data=ssml.encode("utf-8"),
        headers={
            "Ocp-Apim-Subscription-Key": key,
            "Content-Type": "application/ssml+xml",
            "X-Microsoft-OutputFormat": "riff-24khz-16bit-mono-pcm",
            "User-Agent": "school-games-voicegen",
        },
    )
    for attempt in range(5):
        try:
            with urllib.request.urlopen(req, timeout=30) as r:
                out.write_bytes(r.read())
                return
        except urllib.error.HTTPError as e:
            if e.code == 429 and attempt < 4:  # free tier rate limit: back off
                time.sleep(2 ** attempt)
                continue
            sys.exit(f"{out.name}: HTTP {e.code} {e.read()[:200]!r}")
        except (urllib.error.URLError, TimeoutError, ConnectionError, OSError) as e:
            if attempt < 4:  # network glitch: retry
                time.sleep(2 ** attempt)
                continue
            sys.exit(f"{out.name}: {e}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--voice", default=VOICES[0])
    ap.add_argument("--rate", default="-8%", help="slightly slower for young children")
    ap.add_argument("--samples", action="store_true")
    ap.add_argument("--lines", default="voice_lines.tsv", help="CSV from voicegen -script, or TSV")
    ap.add_argument("--out", default="", help="output folder (default azure_<voice>)")
    a = ap.parse_args()
    key, region = load_env()

    if a.samples:
        for v in VOICES:
            out = HERE / f"sample_{v}.wav"
            synth(key, region, v, SAMPLE, a.rate, out)
            print("wrote", out.name)
        return

    outdir = pathlib.Path(a.out or f"azure_{a.voice}")
    outdir.mkdir(exist_ok=True)
    src = pathlib.Path(a.lines)
    if src.suffix == ".csv":
        with src.open(encoding="utf-8-sig") as f:
            lines = [(r["key"], r["text"]) for r in csv.DictReader(f)]
    else:
        lines = [l.split("\t", 1) for l in src.read_text(encoding="utf-8").splitlines() if "\t" in l]
    for i, (k, text) in enumerate(lines, 1):
        out = outdir / f"{k}.wav"
        if out.exists():
            continue
        synth(key, region, a.voice, text, a.rate, out)
        print(f"{i}/{len(lines)} {k}")
        time.sleep(0.3)
    print("done:", len(list(outdir.glob("*.wav"))), "clips in", outdir.name)


if __name__ == "__main__":
    main()
