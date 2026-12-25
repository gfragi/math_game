package engine

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

//go:embed assets/NotoSans-Regular.ttf
var fontBytes []byte

type Renderer struct {
	fontSource *text.GoTextFaceSource
	faceTitle  *text.GoTextFace
	faceLarge  *text.GoTextFace
	faceMedium *text.GoTextFace
	faceSmall  *text.GoTextFace
	faceHuge   *text.GoTextFace // big letters for reading games
}

func NewRenderer() (*Renderer, error) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(fontBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to parse font: %w", err)
	}

	r := &Renderer{
		fontSource: src,
		faceTitle:  &text.GoTextFace{Source: src, Size: 38},
		faceLarge:  &text.GoTextFace{Source: src, Size: 26},
		faceMedium: &text.GoTextFace{Source: src, Size: 21},
		faceSmall:  &text.GoTextFace{Source: src, Size: 16},
		faceHuge:   &text.GoTextFace{Source: src, Size: 64},
	}
	return r, nil
}

func (r *Renderer) face(size string) *text.GoTextFace {
	switch size {
	case "huge":
		return r.faceHuge
	case "title":
		return r.faceTitle
	case "large":
		return r.faceLarge
	case "medium":
		return r.faceMedium
	}
	return r.faceSmall
}

func (r *Renderer) DrawText(dst *ebiten.Image, str string, x, y float64, size string, clr color.Color, align text.Align) {
	face := r.face(size)

	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	op.PrimaryAlign = align
	text.Draw(dst, str, face, op)
}

// DrawTextWith draws str with caller-set options (alignment, position).
func (r *Renderer) DrawTextWith(dst *ebiten.Image, str, size string, op *text.DrawOptions) {
	text.Draw(dst, str, r.face(size), op)
}

// TextWidth is how wide str is when drawn at the given size.
func (r *Renderer) TextWidth(str, size string) float64 {
	w, _ := text.Measure(str, r.face(size), 0)
	return w
}

// DrawPlayTriangle renders a right-facing play arrow
func (r *Renderer) DrawPlayTriangle(screen *ebiten.Image, cx, cy, size float64, clr color.RGBA) {
	var path vector.Path
	path.MoveTo(float32(cx-size*0.6), float32(cy-size*0.8))
	path.LineTo(float32(cx+size*0.8), float32(cy))
	path.LineTo(float32(cx-size*0.6), float32(cy+size*0.8))
	path.Close()

	vs, is := path.AppendVerticesAndIndicesForFilling(nil, nil)
	for i := range vs {
		vs[i].ColorR = float32(clr.R) / 255
		vs[i].ColorG = float32(clr.G) / 255
		vs[i].ColorB = float32(clr.B) / 255
		vs[i].ColorA = float32(clr.A) / 255
	}
	screen.DrawTriangles(vs, is, emptySubImage, nil)
}

// FillPoly fills a closed polygon given as x,y pairs (for icons drawn outside engine).
func FillPoly(screen *ebiten.Image, clr color.RGBA, pts ...float64) { fillPoly(screen, clr, pts...) }

// fillPoly fills a closed polygon given as x,y pairs.
func fillPoly(screen *ebiten.Image, clr color.RGBA, pts ...float64) {
	var path vector.Path
	path.MoveTo(float32(pts[0]), float32(pts[1]))
	for i := 2; i+1 < len(pts); i += 2 {
		path.LineTo(float32(pts[i]), float32(pts[i+1]))
	}
	path.Close()
	vs, is := path.AppendVerticesAndIndicesForFilling(nil, nil)
	for i := range vs {
		vs[i].ColorR = float32(clr.R) / 255
		vs[i].ColorG = float32(clr.G) / 255
		vs[i].ColorB = float32(clr.B) / 255
		vs[i].ColorA = float32(clr.A) / 255
	}
	screen.DrawTriangles(vs, is, emptySubImage, nil)
}

// DrawCrossOut marks an item as taken away (subtraction).
func (r *Renderer) DrawCrossOut(screen *ebiten.Image, cx, cy, radius float64) {
	p := float32(radius * 0.85)
	x, y := float32(cx), float32(cy)
	red := color.RGBA{220, 50, 50, 230}
	vector.StrokeLine(screen, x-p, y-p, x+p, y+p, 5, red, true)
	vector.StrokeLine(screen, x-p, y+p, x+p, y-p, 5, red, true)
}

// DrawGem draws the blue diamond used as the world-unlock currency.
func (r *Renderer) DrawGem(screen *ebiten.Image, cx, cy, radius float64) {
	edge := color.RGBA{40, 100, 180, 255}
	fillPoly(screen, edge,
		cx-radius*0.95, cy-radius*0.3, cx-radius*0.52, cy-radius*0.8,
		cx+radius*0.52, cy-radius*0.8, cx+radius*0.95, cy-radius*0.3, cx, cy+radius*0.95)
	fillPoly(screen, color.RGBA{110, 195, 250, 255},
		cx-radius*0.8, cy-radius*0.28, cx-radius*0.45, cy-radius*0.68,
		cx+radius*0.45, cy-radius*0.68, cx+radius*0.8, cy-radius*0.28, cx, cy+radius*0.78)
	fillPoly(screen, color.RGBA{190, 235, 255, 255},
		cx-radius*0.45, cy-radius*0.68, cx+radius*0.45, cy-radius*0.68, cx, cy-radius*0.28)
	vector.StrokeLine(screen, float32(cx-radius*0.8), float32(cy-radius*0.28), float32(cx+radius*0.8), float32(cy-radius*0.28), 1.5, edge, true)
}

// DrawHomeIcon draws a cute house shape
func (r *Renderer) DrawHomeIcon(screen *ebiten.Image, cx, cy, size float64, clr color.RGBA) {
	var path vector.Path
	path.MoveTo(float32(cx), float32(cy-size*1.1))
	path.LineTo(float32(cx+size*1.1), float32(cy-size*0.1))
	path.LineTo(float32(cx-size*1.1), float32(cy-size*0.1))
	path.Close()

	vs, is := path.AppendVerticesAndIndicesForFilling(nil, nil)
	for i := range vs {
		vs[i].ColorR = float32(clr.R) / 255
		vs[i].ColorG = float32(clr.G) / 255
		vs[i].ColorB = float32(clr.B) / 255
		vs[i].ColorA = float32(clr.A) / 255
	}
	screen.DrawTriangles(vs, is, emptySubImage, nil)

	vector.DrawFilledRect(screen, float32(cx-size*0.8), float32(cy-size*0.1), float32(size*1.6), float32(size*1.1), clr, true)
	vector.DrawFilledRect(screen, float32(cx-size*0.3), float32(cy+size*0.3), float32(size*0.6), float32(size*0.7), color.RGBA{255, 255, 255, 240}, true)
}

// DrawListIcon draws a 3-bullet list icon (for levels menu)
func (r *Renderer) DrawListIcon(screen *ebiten.Image, cx, cy, size float64, clr color.RGBA) {
	for i := -1; i <= 1; i++ {
		y := cy + float64(i)*size*0.65
		vector.DrawFilledCircle(screen, float32(cx-size*0.7), float32(y), float32(size*0.22), clr, true)
		vector.DrawFilledRect(screen, float32(cx-size*0.35), float32(y-size*0.18), float32(size*1.2), float32(size*0.36), clr, true)
	}
}

// DrawPaletteIcon draws an artist palette
func (r *Renderer) DrawPaletteIcon(screen *ebiten.Image, cx, cy, size float64, clr color.RGBA) {
	vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(size*0.9), clr, true)
	vector.DrawFilledCircle(screen, float32(cx-size*0.4), float32(cy-size*0.3), float32(size*0.22), color.RGBA{255, 80, 80, 255}, true)
	vector.DrawFilledCircle(screen, float32(cx+size*0.3), float32(cy-size*0.3), float32(size*0.22), color.RGBA{255, 220, 0, 255}, true)
	vector.DrawFilledCircle(screen, float32(cx-size*0.2), float32(cy+size*0.4), float32(size*0.22), color.RGBA{50, 180, 255, 255}, true)
}

// DrawRetryIcon draws a circular arrow
func (r *Renderer) DrawRetryIcon(screen *ebiten.Image, cx, cy, size float64, clr color.RGBA) {
	vector.StrokeCircle(screen, float32(cx), float32(cy), float32(size*0.75), 3, clr, true)
	r.DrawPlayTriangle(screen, cx+size*0.75, cy, size*0.45, clr)
}

// DrawLockIcon renders a clean padlock shape
func (r *Renderer) DrawLockIcon(screen *ebiten.Image, cx, cy, size float64, clr color.RGBA) {
	vector.StrokeCircle(screen, float32(cx), float32(cy-size*0.4), float32(size*0.5), 3, clr, true)
	vector.DrawFilledRect(screen, float32(cx-size*0.7), float32(cy-size*0.2), float32(size*1.4), float32(size*1.1), clr, true)
	vector.DrawFilledCircle(screen, float32(cx), float32(cy+size*0.2), float32(size*0.22), color.RGBA{255, 255, 255, 255}, true)
}

// DrawNextIcon draws a double chevron >>
func (r *Renderer) DrawNextIcon(screen *ebiten.Image, cx, cy, size float64, clr color.RGBA) {
	r.DrawPlayTriangle(screen, cx-size*0.3, cy, size*0.55, clr)
	r.DrawPlayTriangle(screen, cx+size*0.35, cy, size*0.55, clr)
}

var emptySubImage = func() *ebiten.Image {
	img := ebiten.NewImage(3, 3)
	img.Fill(color.White)
	return img.SubImage(img.Bounds()).(*ebiten.Image)
}()

// DrawTenFrame renders the primary school grid (1 row x 5 if target <= 5, else 2 rows x 5)
func (r *Renderer) DrawTenFrame(screen *ebiten.Image, startX, startY float64, filled int, targetTotal int, theme *Theme) {
	boxW := 86.0
	boxH := 86.0
	gap := 12.0
	cols := 5
	rows := 2
	if targetTotal <= 5 {
		rows = 1
	}

	totalW := float64(cols)*boxW + float64(cols-1)*gap
	totalH := float64(rows)*boxH + float64(rows-1)*gap

	vector.DrawFilledRect(screen, float32(startX-14), float32(startY-14), float32(totalW+28), float32(totalH+28), color.RGBA{255, 255, 255, 245}, true)
	vector.StrokeRect(screen, float32(startX-14), float32(startY-14), float32(totalW+28), float32(totalH+28), 4, theme.PrimaryColor, true)

	slot := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			x := startX + float64(col)*(boxW+gap)
			y := startY + float64(row)*(boxH+gap)

			vector.DrawFilledRect(screen, float32(x), float32(y), float32(boxW), float32(boxH), color.RGBA{246, 249, 252, 255}, true)
			vector.StrokeRect(screen, float32(x), float32(y), float32(boxW), float32(boxH), 2, color.RGBA{185, 200, 215, 255}, true)

			cx := x + boxW/2
			cy := y + boxH/2

			if slot < filled {
				r.DrawItem(screen, cx, cy, 27, theme, slot+1, true)
			} else if slot < targetTotal {
				// Empty placeholder ring showing the missing spot to reach target
				vector.StrokeCircle(screen, float32(cx), float32(cy), 20, 3, theme.AccentColor, true)
				r.DrawText(screen, "?", cx, cy-11, "medium", theme.AccentColor, text.AlignCenter)
			} else {
				vector.DrawFilledRect(screen, float32(x), float32(y), float32(boxW), float32(boxH), color.RGBA{225, 230, 235, 160}, true)
			}
			slot++
		}
	}
}

// DrawItem renders thematic items (Acorn, Star, Cupcake, Egg, Coin, Flower)
func (r *Renderer) DrawItem(screen *ebiten.Image, cx, cy, radius float64, theme *Theme, labelNum int, showBadge bool) {
	switch theme.ID {
	case ThemeForest:
		// Acorn body
		vector.DrawFilledCircle(screen, float32(cx), float32(cy+radius*0.15), float32(radius*0.75), theme.ItemColor, true)
		vector.StrokeCircle(screen, float32(cx), float32(cy+radius*0.15), float32(radius*0.75), 2, color.RGBA{140, 50, 0, 255}, true)
		// Cap
		vector.DrawFilledCircle(screen, float32(cx), float32(cy-radius*0.35), float32(radius*0.7), color.RGBA{120, 70, 30, 255}, true)
		vector.StrokeCircle(screen, float32(cx), float32(cy-radius*0.35), float32(radius*0.7), 2, color.RGBA{80, 45, 20, 255}, true)
		// Stem
		vector.DrawFilledRect(screen, float32(cx-2), float32(cy-radius*0.9), 4, float32(radius*0.5), color.RGBA{80, 45, 20, 255}, true)
		// Gloss
		vector.DrawFilledCircle(screen, float32(cx-radius*0.25), float32(cy), float32(radius*0.2), color.RGBA{255, 255, 255, 170}, true)

	case ThemeSpace:
		// Golden Star
		r.DrawStar(screen, cx, cy, radius, theme.ItemColor)
		vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(radius*0.3), color.RGBA{255, 255, 255, 220}, true)

	case ThemeBakery:
		// Cupcake base
		vector.DrawFilledRect(screen, float32(cx-radius*0.55), float32(cy), float32(radius*1.1), float32(radius*0.75), color.RGBA{210, 160, 100, 255}, true)
		vector.StrokeRect(screen, float32(cx-radius*0.55), float32(cy), float32(radius*1.1), float32(radius*0.75), 2, color.RGBA{160, 110, 60, 255}, true)
		// Frosting dome
		vector.DrawFilledCircle(screen, float32(cx), float32(cy-radius*0.1), float32(radius*0.7), theme.ItemColor, true)
		vector.StrokeCircle(screen, float32(cx), float32(cy-radius*0.1), float32(radius*0.7), 2, color.RGBA{200, 40, 120, 255}, true)
		// Cherry on top
		vector.DrawFilledCircle(screen, float32(cx), float32(cy-radius*0.8), float32(radius*0.25), color.RGBA{220, 20, 60, 255}, true)
		// Sprinkles
		vector.DrawFilledCircle(screen, float32(cx-radius*0.3), float32(cy-radius*0.1), 3, color.RGBA{255, 255, 255, 255}, true)
		vector.DrawFilledCircle(screen, float32(cx+radius*0.3), float32(cy-radius*0.15), 3, color.RGBA{50, 205, 50, 255}, true)

	case ThemeDino:
		// Dinosaur egg: two stacked circles make an egg shape, outlined then filled
		outline := color.RGBA{170, 150, 110, 255}
		vector.DrawFilledCircle(screen, float32(cx), float32(cy+radius*0.18), float32(radius*0.74), outline, true)
		vector.DrawFilledCircle(screen, float32(cx), float32(cy-radius*0.2), float32(radius*0.62), outline, true)
		vector.DrawFilledCircle(screen, float32(cx), float32(cy+radius*0.18), float32(radius*0.7), theme.ItemColor, true)
		vector.DrawFilledCircle(screen, float32(cx), float32(cy-radius*0.2), float32(radius*0.58), theme.ItemColor, true)
		// Green spots
		vector.DrawFilledCircle(screen, float32(cx+radius*0.25), float32(cy-radius*0.3), float32(radius*0.16), theme.ItemSecondary, true)
		vector.DrawFilledCircle(screen, float32(cx-radius*0.3), float32(cy+radius*0.1), float32(radius*0.13), theme.ItemSecondary, true)
		vector.DrawFilledCircle(screen, float32(cx+radius*0.2), float32(cy+radius*0.45), float32(radius*0.12), theme.ItemSecondary, true)
		// Gloss
		vector.DrawFilledCircle(screen, float32(cx-radius*0.25), float32(cy-radius*0.35), float32(radius*0.12), color.RGBA{255, 255, 255, 200}, true)

	case ThemePirate:
		// Gold coin with a star stamp
		vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(radius*0.8), theme.ItemColor, true)
		vector.StrokeCircle(screen, float32(cx), float32(cy), float32(radius*0.8), 3, theme.ItemSecondary, true)
		vector.StrokeCircle(screen, float32(cx), float32(cy), float32(radius*0.58), 2, theme.ItemSecondary, true)
		r.DrawStar(screen, cx, cy, radius*0.3, theme.ItemSecondary)
		vector.DrawFilledCircle(screen, float32(cx-radius*0.4), float32(cy-radius*0.4), float32(radius*0.13), color.RGBA{255, 255, 255, 200}, true)

	case ThemeUnicorn:
		// Magic flower: five petals around a golden centre
		for i := 0; i < 5; i++ {
			a := float64(i)*2*math.Pi/5 - math.Pi/2
			px := cx + math.Cos(a)*radius*0.45
			py := cy + math.Sin(a)*radius*0.45
			vector.DrawFilledCircle(screen, float32(px), float32(py), float32(radius*0.36), theme.ItemSecondary, true)
			vector.StrokeCircle(screen, float32(px), float32(py), float32(radius*0.36), 1.5, color.RGBA{200, 80, 160, 255}, true)
		}
		vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(radius*0.3), color.RGBA{255, 210, 60, 255}, true)
		vector.StrokeCircle(screen, float32(cx), float32(cy), float32(radius*0.3), 1.5, color.RGBA{220, 160, 20, 255}, true)
		vector.DrawFilledCircle(screen, float32(cx-radius*0.08), float32(cy-radius*0.08), float32(radius*0.08), color.RGBA{255, 255, 255, 220}, true)
	}

	if showBadge && labelNum > 0 {
		bx := cx + radius*0.6
		by := cy - radius*0.6
		vector.DrawFilledCircle(screen, float32(bx), float32(by), 14, color.RGBA{255, 255, 255, 250}, true)
		vector.StrokeCircle(screen, float32(bx), float32(by), 14, 2, theme.PrimaryColor, true)
		r.DrawText(screen, fmt.Sprintf("%d", labelNum), bx, by-9, "small", theme.PrimaryColor, text.AlignCenter)
	}
}

func (r *Renderer) DrawStar(screen *ebiten.Image, cx, cy, radius float64, clr color.RGBA) {
	vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(radius*0.65), clr, true)
	for i := 0; i < 5; i++ {
		angle := float64(i)*2*math.Pi/5.0 - math.Pi/2.0
		px := cx + math.Cos(angle)*radius
		py := cy + math.Sin(angle)*radius
		vector.DrawFilledCircle(screen, float32(px), float32(py), float32(radius*0.36), clr, true)
	}
}

// DrawMascot renders friendly, high-contrast mascots
func (r *Renderer) DrawMascot(screen *ebiten.Image, themeID ThemeID, x, y float64) {
	switch themeID {
	case ThemeForest:
		// Nutty Squirrel
		vector.DrawFilledCircle(screen, float32(x-36), float32(y-15), 34, color.RGBA{185, 95, 30, 255}, true)
		vector.StrokeCircle(screen, float32(x-36), float32(y-15), 34, 2, color.RGBA{140, 65, 20, 255}, true)
		vector.DrawFilledCircle(screen, float32(x-46), float32(y-36), 24, color.RGBA{220, 130, 50, 255}, true)
		vector.DrawFilledCircle(screen, float32(x), float32(y+16), 32, color.RGBA{195, 105, 35, 255}, true)
		vector.StrokeCircle(screen, float32(x), float32(y+16), 32, 2, color.RGBA{140, 65, 20, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+8), float32(y+18), 20, color.RGBA{250, 235, 215, 255}, true)
		vector.DrawFilledCircle(screen, float32(x), float32(y-24), 28, color.RGBA{210, 115, 45, 255}, true)
		vector.StrokeCircle(screen, float32(x), float32(y-24), 28, 2, color.RGBA{140, 65, 20, 255}, true)
		vector.DrawFilledCircle(screen, float32(x-18), float32(y-48), 12, color.RGBA{185, 95, 30, 255}, true)
		vector.DrawFilledCircle(screen, float32(x-18), float32(y-48), 6, color.RGBA{250, 210, 200, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+18), float32(y-48), 12, color.RGBA{185, 95, 30, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+18), float32(y-48), 6, color.RGBA{250, 210, 200, 255}, true)
		vector.DrawFilledCircle(screen, float32(x-8), float32(y-26), 6, color.RGBA{30, 30, 30, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+8), float32(y-26), 6, color.RGBA{30, 30, 30, 255}, true)
		vector.DrawFilledCircle(screen, float32(x-6), float32(y-28), 2, color.RGBA{255, 255, 255, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+10), float32(y-28), 2, color.RGBA{255, 255, 255, 255}, true)
		vector.DrawFilledCircle(screen, float32(x), float32(y-18), 4, color.RGBA{100, 40, 20, 255}, true)
		vector.DrawFilledCircle(screen, float32(x-14), float32(y-16), 5, color.RGBA{255, 180, 180, 160}, true)
		vector.DrawFilledCircle(screen, float32(x+14), float32(y-16), 5, color.RGBA{255, 180, 180, 160}, true)

	case ThemeSpace:
		// Astro-Bot
		vector.StrokeLine(screen, float32(x), float32(y-40), float32(x), float32(y-62), 4, color.RGBA{180, 220, 255, 255}, true)
		vector.DrawFilledCircle(screen, float32(x), float32(y-64), 8, color.RGBA{255, 215, 0, 255}, true)
		vector.StrokeCircle(screen, float32(x), float32(y-64), 8, 2, color.RGBA{200, 160, 0, 255}, true)
		vector.DrawFilledRect(screen, float32(x-30), float32(y-42), 60, 44, color.RGBA{80, 150, 230, 255}, true)
		vector.StrokeRect(screen, float32(x-30), float32(y-42), 60, 44, 2, color.RGBA{40, 90, 170, 255}, true)
		vector.DrawFilledRect(screen, float32(x-24), float32(y-36), 48, 26, color.RGBA{20, 30, 55, 255}, true)
		vector.StrokeRect(screen, float32(x-24), float32(y-36), 48, 26, 2, color.RGBA{0, 210, 210, 255}, true)
		vector.DrawFilledCircle(screen, float32(x-11), float32(y-23), 6, color.RGBA{0, 255, 230, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+11), float32(y-23), 6, color.RGBA{0, 255, 230, 255}, true)
		vector.DrawFilledCircle(screen, float32(x-9), float32(y-25), 2, color.RGBA{255, 255, 255, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+13), float32(y-25), 2, color.RGBA{255, 255, 255, 255}, true)
		vector.DrawFilledRect(screen, float32(x-25), float32(y+8), 50, 44, color.RGBA{65, 125, 205, 255}, true)
		vector.StrokeRect(screen, float32(x-25), float32(y+8), 50, 44, 2, color.RGBA{40, 90, 170, 255}, true)
		vector.DrawFilledRect(screen, float32(x-14), float32(y+20), 28, 12, color.RGBA{15, 25, 45, 255}, true)
		vector.DrawFilledCircle(screen, float32(x-6), float32(y+26), 3, color.RGBA{50, 255, 80, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+6), float32(y+26), 3, color.RGBA{255, 220, 0, 255}, true)

	case ThemeBakery:
		// Chef Cookie with high contrast hat and details
		hatFill := color.RGBA{248, 248, 252, 255}
		hatBorder := color.RGBA{170, 150, 160, 255}

		vector.DrawFilledCircle(screen, float32(x), float32(y-58), 24, hatFill, true)
		vector.StrokeCircle(screen, float32(x), float32(y-58), 24, 2, hatBorder, true)
		vector.DrawFilledCircle(screen, float32(x-18), float32(y-52), 18, hatFill, true)
		vector.StrokeCircle(screen, float32(x-18), float32(y-52), 18, 2, hatBorder, true)
		vector.DrawFilledCircle(screen, float32(x+18), float32(y-52), 18, hatFill, true)
		vector.StrokeCircle(screen, float32(x+18), float32(y-52), 18, 2, hatBorder, true)

		vector.DrawFilledRect(screen, float32(x-28), float32(y-44), 56, 16, hatFill, true)
		vector.StrokeRect(screen, float32(x-28), float32(y-44), 56, 16, 2, hatBorder, true)
		vector.DrawFilledRect(screen, float32(x-28), float32(y-32), 56, 4, color.RGBA{233, 60, 110, 255}, true)

		vector.DrawFilledCircle(screen, float32(x), float32(y-12), 26, color.RGBA{255, 225, 195, 255}, true)
		vector.StrokeCircle(screen, float32(x), float32(y-12), 26, 2, color.RGBA{200, 160, 130, 255}, true)

		vector.DrawFilledCircle(screen, float32(x-9), float32(y-15), 4, color.RGBA{50, 30, 20, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+9), float32(y-15), 4, color.RGBA{50, 30, 20, 255}, true)
		vector.DrawFilledCircle(screen, float32(x-16), float32(y-8), 6, color.RGBA{255, 140, 140, 180}, true)
		vector.DrawFilledCircle(screen, float32(x+16), float32(y-8), 6, color.RGBA{255, 140, 140, 180}, true)

		vector.DrawFilledCircle(screen, float32(x-5), float32(y-6), 5, color.RGBA{130, 80, 50, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+5), float32(y-6), 5, color.RGBA{130, 80, 50, 255}, true)

		vector.DrawFilledRect(screen, float32(x-18), float32(y+12), 36, 10, color.RGBA{220, 30, 70, 255}, true)

		vector.DrawFilledRect(screen, float32(x-24), float32(y+22), 48, 38, color.RGBA{255, 255, 255, 255}, true)
		vector.StrokeRect(screen, float32(x-24), float32(y+22), 48, 38, 2, color.RGBA{233, 60, 110, 255}, true)
		vector.DrawFilledCircle(screen, float32(x), float32(y+38), 7, color.RGBA{233, 60, 110, 255}, true)

	case ThemeDino:
		// Baby T-Rex
		green := color.RGBA{100, 180, 80, 255}
		dark := color.RGBA{50, 110, 40, 255}
		spike := color.RGBA{240, 140, 40, 255}
		// Back spikes and tail
		fillPoly(screen, spike, x-30, y-42, x-44, y-30, x-24, y-26)
		fillPoly(screen, spike, x-36, y-14, x-52, y-2, x-30, y+2)
		fillPoly(screen, green, x-20, y+20, x-72, y+46, x-16, y+44)
		// Legs
		vector.DrawFilledRect(screen, float32(x-22), float32(y+42), 16, 18, dark, true)
		vector.DrawFilledRect(screen, float32(x+8), float32(y+42), 16, 18, dark, true)
		// Body + belly
		vector.DrawFilledCircle(screen, float32(x), float32(y+20), 32, green, true)
		vector.StrokeCircle(screen, float32(x), float32(y+20), 32, 2, dark, true)
		vector.DrawFilledCircle(screen, float32(x+8), float32(y+24), 20, color.RGBA{215, 240, 170, 255}, true)
		// Tiny arms
		vector.DrawFilledCircle(screen, float32(x+30), float32(y+10), 7, green, true)
		vector.StrokeCircle(screen, float32(x+30), float32(y+10), 7, 2, dark, true)
		// Head + snout
		vector.DrawFilledCircle(screen, float32(x+4), float32(y-28), 30, green, true)
		vector.StrokeCircle(screen, float32(x+4), float32(y-28), 30, 2, dark, true)
		vector.DrawFilledCircle(screen, float32(x+26), float32(y-18), 18, green, true)
		vector.DrawFilledCircle(screen, float32(x+36), float32(y-22), 2.5, dark, true)
		// Big cute eye
		vector.DrawFilledCircle(screen, float32(x), float32(y-36), 11, color.RGBA{255, 255, 255, 255}, true)
		vector.StrokeCircle(screen, float32(x), float32(y-36), 11, 2, dark, true)
		vector.DrawFilledCircle(screen, float32(x+3), float32(y-35), 6, color.RGBA{30, 30, 30, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+5), float32(y-38), 2, color.RGBA{255, 255, 255, 255}, true)
		// Smile and cheek
		vector.StrokeLine(screen, float32(x+18), float32(y-8), float32(x+34), float32(y-10), 3, dark, true)
		vector.DrawFilledCircle(screen, float32(x+12), float32(y-18), 6, color.RGBA{255, 160, 160, 170}, true)

	case ThemePirate:
		// Captain Polly the parrot
		red := color.RGBA{220, 55, 45, 255}
		darkRed := color.RGBA{150, 30, 25, 255}
		// Tail feathers
		fillPoly(screen, color.RGBA{250, 200, 40, 255}, x-12, y+42, x+12, y+42, x+4, y+70, x-4, y+70)
		fillPoly(screen, color.RGBA{40, 120, 210, 255}, x-4, y+44, x+4, y+44, x, y+72)
		// Feet
		vector.StrokeLine(screen, float32(x-8), float32(y+46), float32(x-12), float32(y+58), 4, color.RGBA{240, 150, 40, 255}, true)
		vector.StrokeLine(screen, float32(x+8), float32(y+46), float32(x+12), float32(y+58), 4, color.RGBA{240, 150, 40, 255}, true)
		// Body + wing
		vector.DrawFilledCircle(screen, float32(x), float32(y+18), 30, red, true)
		vector.StrokeCircle(screen, float32(x), float32(y+18), 30, 2, darkRed, true)
		vector.DrawFilledCircle(screen, float32(x-14), float32(y+22), 19, color.RGBA{40, 120, 210, 255}, true)
		vector.DrawFilledCircle(screen, float32(x-14), float32(y+30), 12, color.RGBA{60, 180, 90, 255}, true)
		// Head
		vector.DrawFilledCircle(screen, float32(x), float32(y-22), 26, red, true)
		vector.StrokeCircle(screen, float32(x), float32(y-22), 26, 2, darkRed, true)
		// Beak
		fillPoly(screen, color.RGBA{250, 200, 60, 255}, x+20, y-28, x+42, y-16, x+20, y-10)
		fillPoly(screen, color.RGBA{60, 60, 60, 255}, x+20, y-14, x+32, y-12, x+20, y-6)
		// Eye
		vector.DrawFilledCircle(screen, float32(x+6), float32(y-26), 9, color.RGBA{255, 255, 255, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+8), float32(y-26), 5, color.RGBA{30, 30, 30, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+10), float32(y-28), 2, color.RGBA{255, 255, 255, 255}, true)
		// Pirate hat (tricorn) with skull badge
		black := color.RGBA{35, 35, 45, 255}
		fillPoly(screen, black, x-36, y-40, x+36, y-40, x+24, y-66, x, y-58, x-24, y-66)
		vector.DrawFilledRect(screen, float32(x-36), float32(y-44), 72, 6, color.RGBA{250, 200, 40, 255}, true)
		vector.DrawFilledCircle(screen, float32(x), float32(y-54), 6, color.RGBA{255, 255, 255, 255}, true)
		vector.DrawFilledCircle(screen, float32(x-2), float32(y-55), 1.5, black, true)
		vector.DrawFilledCircle(screen, float32(x+2), float32(y-55), 1.5, black, true)

	case ThemeUnicorn:
		// Sparkle the unicorn
		white := color.RGBA{252, 250, 255, 255}
		edge := color.RGBA{200, 185, 225, 255}
		rainbow := []color.RGBA{
			{240, 80, 80, 255}, {250, 160, 50, 255}, {250, 220, 60, 255},
			{90, 200, 110, 255}, {80, 160, 240, 255}, {160, 100, 220, 255},
		}
		// Rainbow tail
		for i, c := range rainbow {
			vector.DrawFilledCircle(screen, float32(x-38-float64(i)*3), float32(y+8+float64(i)*7), 8, c, true)
		}
		// Legs
		vector.DrawFilledRect(screen, float32(x-26), float32(y+40), 13, 20, white, true)
		vector.StrokeRect(screen, float32(x-26), float32(y+40), 13, 20, 2, edge, true)
		vector.DrawFilledRect(screen, float32(x+4), float32(y+40), 13, 20, white, true)
		vector.StrokeRect(screen, float32(x+4), float32(y+40), 13, 20, 2, edge, true)
		// Body
		vector.DrawFilledCircle(screen, float32(x-6), float32(y+22), 30, white, true)
		vector.StrokeCircle(screen, float32(x-6), float32(y+22), 30, 2, edge, true)
		// Rainbow mane
		for i, c := range rainbow {
			vector.DrawFilledCircle(screen, float32(x-14-float64(i)*1.5), float32(y-46+float64(i)*10), 10, c, true)
		}
		// Head + snout
		vector.DrawFilledCircle(screen, float32(x+8), float32(y-24), 26, white, true)
		vector.StrokeCircle(screen, float32(x+8), float32(y-24), 26, 2, edge, true)
		vector.DrawFilledCircle(screen, float32(x+28), float32(y-12), 14, color.RGBA{255, 230, 242, 255}, true)
		vector.StrokeCircle(screen, float32(x+28), float32(y-12), 14, 2, edge, true)
		vector.DrawFilledCircle(screen, float32(x+33), float32(y-14), 2, color.RGBA{180, 120, 150, 255}, true)
		// Golden horn
		fillPoly(screen, color.RGBA{250, 200, 50, 255}, x+2, y-46, x+18, y-48, x+6, y-80)
		vector.StrokeLine(screen, float32(x+4), float32(y-54), float32(x+14), float32(y-56), 2, color.RGBA{210, 150, 20, 255}, true)
		vector.StrokeLine(screen, float32(x+5), float32(y-64), float32(x+11), float32(y-66), 2, color.RGBA{210, 150, 20, 255}, true)
		// Ear
		fillPoly(screen, white, x-6, y-42, x+2, y-46, x-6, y-58)
		// Eye with lashes
		vector.DrawFilledCircle(screen, float32(x+10), float32(y-28), 6, color.RGBA{40, 30, 60, 255}, true)
		vector.DrawFilledCircle(screen, float32(x+12), float32(y-30), 2, color.RGBA{255, 255, 255, 255}, true)
		vector.StrokeLine(screen, float32(x+6), float32(y-34), float32(x+3), float32(y-39), 2, color.RGBA{40, 30, 60, 255}, true)
		vector.StrokeLine(screen, float32(x+11), float32(y-35), float32(x+11), float32(y-40), 2, color.RGBA{40, 30, 60, 255}, true)
		// Cheek
		vector.DrawFilledCircle(screen, float32(x+16), float32(y-18), 6, color.RGBA{255, 160, 200, 170}, true)
	}
}

// DrawStarMeter displays one star per question (gold, silver or gray).
//
// A round of more than 5 questions packs its stars closer and ends at the
// same place, so it grows to the left.
func (r *Renderer) DrawStarMeter(screen *ebiten.Image, startX, startY float64, grades []int) {
	step := 46.0
	if n := float64(len(grades)); n > 5 {
		step = 35
		startX += 4*46 - (n-1)*step
	}
	for i := 0; i < len(grades); i++ {
		x := startX + float64(i)*step
		y := startY

		switch grades[i] {
		case 2:
			r.DrawStar(screen, x, y, 16, color.RGBA{255, 215, 0, 255})
		case 1:
			r.DrawStar(screen, x, y, 14, color.RGBA{195, 215, 230, 255})
		default:
			r.DrawStar(screen, x, y, 12, color.RGBA{185, 195, 205, 160})
		}
	}
}

// DrawSpeakerIcon draws a speaker centred near (cx, cy): sound waves when on, a cross when off.
func DrawSpeakerIcon(screen *ebiten.Image, cx, cy, size float64, clr color.RGBA, on bool) {
	s := size
	vector.DrawFilledRect(screen, float32(cx-s), float32(cy-s*0.4), float32(s*0.6), float32(s*0.8), clr, true)
	fillPoly(screen, clr, cx-s*0.45, cy-s*0.4, cx+s*0.25, cy-s, cx+s*0.25, cy+s, cx-s*0.45, cy+s*0.4)
	if !on {
		x0 := cx + s*0.55
		vector.StrokeLine(screen, float32(x0), float32(cy-s*0.45), float32(x0+s*0.9), float32(cy+s*0.45), 3, clr, true)
		vector.StrokeLine(screen, float32(x0), float32(cy+s*0.45), float32(x0+s*0.9), float32(cy-s*0.45), 3, clr, true)
		return
	}
	for _, r := range []float64{s * 0.75, s * 1.25} {
		const steps = 8
		for i := 0; i < steps; i++ {
			a0 := -math.Pi/4 + math.Pi/2*float64(i)/steps
			a1 := -math.Pi/4 + math.Pi/2*float64(i+1)/steps
			x0, y0 := cx+s*0.25+r*math.Cos(a0), cy+r*math.Sin(a0)
			x1, y1 := cx+s*0.25+r*math.Cos(a1), cy+r*math.Sin(a1)
			vector.StrokeLine(screen, float32(x0), float32(y0), float32(x1), float32(y1), 2.5, clr, true)
		}
	}
}
