package glossa

import (
	"embed"
	"fmt"
	"strings"
)

// Word pictures are Twemoji artwork (https://github.com/jdecked/twemoji),
// licensed CC BY 4.0, rendered to 192x192 PNG by tools/fetch_pictures.py.
//
//go:embed pictures/*.png
var pictures embed.FS

// pictureFile mirrors file_name in tools/fetch_pictures.py: the emoji's
// code points in lowercase hex joined by "-", without U+FE0F.
func pictureFile(emoji string) string {
	var parts []string
	for _, r := range emoji {
		if r == 0xFE0F {
			continue
		}
		parts = append(parts, fmt.Sprintf("%x", r))
	}
	return "pictures/" + strings.Join(parts, "-") + ".png"
}

// PicturePNG returns the PNG bytes of a word's picture.
func PicturePNG(w Word) ([]byte, error) {
	return pictures.ReadFile(pictureFile(w.Picture))
}
