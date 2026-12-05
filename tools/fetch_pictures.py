"""Fetch the word pictures for the Γλώσσα game from Twemoji.

Reads the emoji used in glossa/words.go, downloads each one's SVG from the
jdecked/twemoji repository (graphics licensed CC BY 4.0) and renders it to
a 192x192 PNG in glossa/pictures/, which the game embeds.

Run from the repo root:  python3 tools/fetch_pictures.py
Needs: pip install cairosvg
"""

import re
import sys
import urllib.error
import urllib.request
from pathlib import Path

import cairosvg

SVG_URL = "https://raw.githubusercontent.com/jdecked/twemoji/main/assets/svg/{}.svg"
SIZE = 192

ROOT = Path(__file__).resolve().parent.parent
WORDS = ROOT / "glossa" / "words.go"
OUT = ROOT / "glossa" / "pictures"


def code_candidates(emoji: str) -> list[str]:
    """Twemoji file names drop U+FE0F except in some ZWJ sequences."""
    full = "-".join(f"{ord(c):x}" for c in emoji)
    stripped = "-".join(f"{ord(c):x}" for c in emoji if c != "️")
    return list(dict.fromkeys([stripped, full]))


def file_name(emoji: str) -> str:
    """Name used inside the repo; must match pictureFile in pictures.go."""
    return code_candidates(emoji)[0] + ".png"


def main() -> int:
    emojis = re.findall(r'\{"[^"]+", "[^"]+", "([^"]+)"\}', WORDS.read_text("utf-8"))
    OUT.mkdir(exist_ok=True)
    failed = []
    for emoji in dict.fromkeys(emojis):
        target = OUT / file_name(emoji)
        if target.exists():
            continue
        for code in code_candidates(emoji):
            try:
                with urllib.request.urlopen(SVG_URL.format(code), timeout=30) as r:
                    svg = r.read()
                break
            except urllib.error.HTTPError:
                svg = None
        if svg is None:
            failed.append(emoji)
            continue
        cairosvg.svg2png(bytestring=svg, write_to=str(target),
                         output_width=SIZE, output_height=SIZE)
    if failed:
        print("No Twemoji picture for:", " ".join(failed), file=sys.stderr)
        return 1
    print(f"{len(list(OUT.glob('*.png')))} pictures in {OUT}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
