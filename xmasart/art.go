// Package xmasart draws the Christmas round: its objects, the village tree
// with its lamps, and the night scene. All of it is our own drawing.
package xmasart

import (
	"image/color"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"school_games/engine"
	"school_games/xmas"
)

// Jobs is how many lamps the tree has.
const Jobs = xmas.Jobs

// Open reports whether the round is shown now. Test mode always shows it.
func Open() bool { return engine.TestMode || xmas.InSeason(time.Now()) }

var (
	red    = color.RGBA{200, 40, 50, 255}
	dkRed  = color.RGBA{150, 25, 35, 255}
	gold   = color.RGBA{250, 195, 40, 255}
	dkGold = color.RGBA{190, 135, 20, 255}
	green  = color.RGBA{35, 125, 75, 255}
	dkGrn  = color.RGBA{25, 95, 55, 255}
	brown  = color.RGBA{130, 80, 45, 255}
	dkBrn  = color.RGBA{85, 50, 30, 255}
	tan    = color.RGBA{205, 150, 90, 255}
	cream  = color.RGBA{250, 235, 205, 255}
	white  = color.RGBA{255, 255, 255, 255}
	snow   = color.RGBA{235, 242, 252, 255}
	ice    = color.RGBA{175, 200, 228, 255}
	ink    = color.RGBA{40, 45, 70, 255}
	blue   = color.RGBA{50, 115, 200, 255}
	skin   = color.RGBA{250, 210, 175, 255}
)

// Theme is the colours of the Christmas round in both games.
var Theme = engine.Theme{
	Name:             xmas.Title,
	ItemNameSingular: "στολίδι", ItemNamePlural: "στολίδια",
	BgColor: color.RGBA{240, 246, 253, 255}, BannerColor: color.RGBA{247, 214, 214, 255},
	CardBg: white, CardBorder: red, PrimaryColor: color.RGBA{165, 30, 45, 255}, AccentColor: color.RGBA{30, 125, 70, 255},
	ItemColor: red, ItemSecondary: gold, TextColor: ink,
}

// pen draws in units of r around a centre.
type pen struct {
	dst       *ebiten.Image
	cx, cy, r float64
}

func (p pen) dot(x, y, rad float64, c color.RGBA) {
	vector.DrawFilledCircle(p.dst, float32(p.cx+x*p.r), float32(p.cy+y*p.r), float32(rad*p.r), c, true)
}

func (p pen) ring(x, y, rad, w float64, c color.RGBA) {
	vector.StrokeCircle(p.dst, float32(p.cx+x*p.r), float32(p.cy+y*p.r), float32(rad*p.r), float32(w*p.r), c, true)
}

func (p pen) box(x, y, w, h float64, c color.RGBA) {
	vector.DrawFilledRect(p.dst, float32(p.cx+x*p.r), float32(p.cy+y*p.r), float32(w*p.r), float32(h*p.r), c, true)
}

func (p pen) line(x0, y0, x1, y1, w float64, c color.RGBA) {
	vector.StrokeLine(p.dst, float32(p.cx+x0*p.r), float32(p.cy+y0*p.r), float32(p.cx+x1*p.r), float32(p.cy+y1*p.r), float32(w*p.r), c, true)
}

func (p pen) poly(c color.RGBA, pts ...float64) {
	out := make([]float64, len(pts))
	for i := 0; i+1 < len(pts); i += 2 {
		out[i], out[i+1] = p.cx+pts[i]*p.r, p.cy+pts[i+1]*p.r
	}
	engine.FillPoly(p.dst, c, out...)
}

func (p pen) oval(x, y, rx, ry float64, c color.RGBA) {
	var pts []float64
	for i := 0; i < 28; i++ {
		a := 2 * math.Pi * float64(i) / 28
		pts = append(pts, x+rx*math.Cos(a), y+ry*math.Sin(a))
	}
	p.poly(c, pts...)
}

func (p pen) star(x, y, rad float64, c color.RGBA) {
	at := func(i int, k float64) (float64, float64) {
		a := math.Pi*float64(i)/5 - math.Pi/2
		return x + rad*k*math.Cos(a), y + rad*k*math.Sin(a)
	}
	p.dot(x, y, rad*0.42, c)
	for i := 0; i < 10; i += 2 {
		ax, ay := at(i, 1)
		bx, by := at(i+1, 0.45)
		dx, dy := at(i+9, 0.45)
		p.poly(c, ax, ay, bx, by, x, y, dx, dy)
	}
}

// face is a round child's face.
func (p pen) face(x, y, rad float64) {
	p.dot(x, y, rad, skin)
	p.dot(x-rad*0.36, y-rad*0.05, rad*0.11, ink)
	p.dot(x+rad*0.36, y-rad*0.05, rad*0.11, ink)
	p.line(x-rad*0.32, y+rad*0.36, x-rad*0.14, y+rad*0.52, rad*0.11, red) // a smile
	p.line(x-rad*0.14, y+rad*0.52, x+rad*0.14, y+rad*0.52, rad*0.11, red)
	p.line(x+rad*0.14, y+rad*0.52, x+rad*0.32, y+rad*0.36, rad*0.11, red)
}

var drawings map[string]func(p pen)

func init() {
	drawings = map[string]func(p pen){
		"ornament": func(p pen) {
			p.box(-0.16, -0.95, 0.32, 0.3, dkGold)
			p.dot(0, 0.1, 0.8, dkRed)
			p.dot(0, 0.1, 0.72, red)
			p.box(-0.69, -0.02, 1.38, 0.22, gold)
			p.dot(-0.28, -0.25, 0.13, color.RGBA{255, 200, 200, 255})
		},
		"present": func(p pen) {
			p.box(-0.8, -0.35, 1.6, 1.2, red)
			p.box(-0.9, -0.5, 1.8, 0.35, dkRed)
			p.box(-0.15, -0.5, 0.3, 1.35, gold)
			p.poly(gold, 0, -0.5, -0.55, -0.95, -0.6, -0.55)
			p.poly(gold, 0, -0.5, 0.55, -0.95, 0.6, -0.55)
			p.dot(0, -0.52, 0.14, dkGold)
		},
		"ornament-gold": func(p pen) {
			p.box(-0.16, -0.95, 0.32, 0.3, dkBrn)
			p.dot(0, 0.1, 0.8, dkGold)
			p.dot(0, 0.1, 0.72, gold)
			p.box(-0.69, -0.02, 1.38, 0.22, red)
			p.dot(-0.28, -0.25, 0.13, white)
		},
		"present-small": func(p pen) { pen{p.dst, p.cx, p.cy + 0.3*p.r, 0.62 * p.r}.draw("present") },
		"bell": func(p pen) {
			p.dot(0, 0.72, 0.2, dkGold)
			p.dot(0, -0.25, 0.52, gold)
			p.poly(gold, -0.52, -0.25, 0.52, -0.25, 0.85, 0.65, -0.85, 0.65)
			p.box(-0.88, 0.52, 1.76, 0.17, dkGold)
			p.poly(red, 0, -0.75, -0.5, -1, -0.5, -0.5)
			p.poly(red, 0, -0.75, 0.5, -1, 0.5, -0.5)
		},
		"candle": func(p pen) {
			p.oval(0, 0.85, 0.65, 0.16, dkGold)
			p.box(-0.27, -0.25, 0.54, 1.1, red)
			p.box(-0.27, 0.1, 0.54, 0.12, cream)
			p.line(0, -0.25, 0, -0.45, 0.06, ink)
			p.oval(0, -0.65, 0.18, 0.33, gold)
			p.oval(0, -0.58, 0.08, 0.17, white)
		},
		"cookie": func(p pen) { // μελομακάρονο: syrupy brown oval with walnut on top
			p.oval(0, 0.05, 0.95, 0.62, dkBrn)
			p.oval(0, -0.02, 0.88, 0.55, color.RGBA{165, 95, 40, 255})
			p.line(-0.5, -0.3, -0.25, 0.3, 0.06, dkBrn)
			p.line(0.25, -0.3, 0.5, 0.3, 0.06, dkBrn)
			for _, d := range [][2]float64{{-0.2, -0.15}, {0.1, -0.2}, {0, 0.05}, {0.25, 0.05}, {-0.3, 0.1}} {
				p.dot(d[0], d[1], 0.1, cream)
			}
		},
		"kourabies": func(p pen) {
			p.dot(0, 0.05, 0.8, ice)
			p.dot(0, -0.02, 0.76, white)
			p.ring(0, 0.02, 0.8, 0.06, ice)
			p.dot(0, -0.05, 0.12, tan)
			for _, d := range [][2]float64{{-0.35, -0.3}, {0.35, -0.25}, {-0.4, 0.25}, {0.3, 0.35}} {
				p.dot(d[0], d[1], 0.05, ice)
			}
		},
		"chestnut": func(p pen) {
			p.dot(0, 0.12, 0.75, color.RGBA{120, 60, 30, 255})
			p.poly(color.RGBA{120, 60, 30, 255}, -0.45, -0.45, 0, -0.98, 0.45, -0.45)
			p.oval(0, 0.68, 0.5, 0.2, tan)
			p.oval(-0.28, -0.08, 0.1, 0.28, color.RGBA{190, 120, 80, 255})
		},
		"lamp": func(p pen) {
			p.dot(0, 0.15, 0.9, color.RGBA{90, 75, 20, 90})
			p.box(-0.22, -0.85, 0.44, 0.4, green)
			p.oval(0, 0.15, 0.48, 0.7, gold)
			p.oval(-0.13, -0.05, 0.1, 0.25, white)
		},
		"toy": func(p pen) { // teddy bear
			p.dot(-0.5, -0.55, 0.28, brown)
			p.dot(0.5, -0.55, 0.28, brown)
			p.dot(0, 0, 0.8, brown)
			p.oval(0, 0.28, 0.42, 0.32, cream)
			p.dot(-0.28, -0.15, 0.09, ink)
			p.dot(0.28, -0.15, 0.09, ink)
			p.dot(0, 0.15, 0.12, ink)
		},
		"child": func(p pen) {
			p.poly(blue, -0.3, 0.1, 0.3, 0.1, 0.6, 0.95, -0.6, 0.95)
			p.face(0, -0.2, 0.48)
			p.poly(red, -0.48, -0.42, 0.48, -0.42, 0, -1)
			p.dot(0, -0.98, 0.13, white)
			p.box(-0.5, -0.5, 1, 0.15, white)
		},
		"tree": func(p pen) { drawTree(p.dst, p.cx, p.cy-p.r, p.r*2, Jobs, Jobs) },
		"sleigh": func(p pen) {
			p.poly(red, -0.95, -0.35, -0.6, -0.35, -0.4, 0, 0.55, 0, 0.95, -0.6, 0.8, 0.5, -0.7, 0.5)
			p.box(-0.7, 0.3, 1.5, 0.12, gold)
			p.line(-0.5, 0.5, -0.5, 0.8, 0.09, dkBrn)
			p.line(0.5, 0.5, 0.5, 0.8, 0.09, dkBrn)
			p.line(-0.9, 0.8, 0.85, 0.8, 0.1, dkGold)
			p.line(-0.9, 0.8, -1, 0.6, 0.1, dkGold)
		},
		"sack": func(p pen) {
			p.dot(0, 0.25, 0.7, dkRed)
			p.poly(dkRed, -0.62, 0, 0.62, 0, 0.25, -0.5, -0.25, -0.5)
			p.poly(red, -0.22, -0.55, 0.22, -0.55, 0.5, -0.95, -0.5, -0.95)
			p.box(-0.32, -0.6, 0.64, 0.16, gold)
			p.star(0, 0.28, 0.32, gold)
		},
		"plate": func(p pen) {
			p.oval(0, 0.2, 1, 0.45, ice)
			p.oval(0, 0.12, 0.95, 0.4, white)
			p.oval(0, 0.12, 0.6, 0.22, snow)
		},
		"window": func(p pen) {
			p.box(-0.8, -0.9, 1.6, 1.7, brown)
			p.box(-0.66, -0.76, 1.32, 1.42, color.RGBA{45, 65, 120, 255})
			p.box(-0.06, -0.76, 0.12, 1.42, brown)
			p.box(-0.66, -0.1, 1.32, 0.12, brown)
			p.box(-0.95, 0.72, 1.9, 0.2, white)
			p.dot(0.32, -0.42, 0.13, gold)
		},
		"card": func(p pen) {
			p.box(-0.72, -0.92, 1.44, 1.84, red)
			p.box(-0.62, -0.82, 1.24, 1.64, cream)
			drawTree(p.dst, p.cx, p.cy-0.7*p.r, 1.3*p.r, 0, 0)
		},
		"star": func(p pen) {
			p.star(0, 0.05, 1, dkGold)
			p.star(0, 0.05, 0.86, gold)
		},
		"reindeer": func(p pen) {
			for _, s := range []float64{-1, 1} {
				p.line(0.25*s, -0.35, 0.5*s, -0.95, 0.09, dkBrn)
				p.line(0.38*s, -0.65, 0.75*s, -0.8, 0.08, dkBrn)
				p.oval(0.62*s, -0.25, 0.25, 0.12, brown)
			}
			p.oval(0, 0.1, 0.52, 0.7, brown)
			p.oval(0, 0.45, 0.4, 0.36, tan)
			p.dot(-0.22, -0.1, 0.09, ink)
			p.dot(0.22, -0.1, 0.09, ink)
			p.dot(0, 0.35, 0.19, red)
			p.dot(-0.05, 0.29, 0.05, white)
		},
		"ship": func(p pen) {
			p.poly(brown, -0.95, 0.35, 0.95, 0.35, 0.6, 0.85, -0.6, 0.85)
			p.box(-0.95, 0.3, 1.9, 0.12, gold)
			p.line(0, 0.35, 0, -0.95, 0.07, dkBrn)
			p.poly(cream, 0.08, -0.85, 0.08, 0.15, 0.75, 0.15)
			p.poly(cream, -0.08, -0.65, -0.08, 0.15, -0.65, 0.15)
			for i, c := range []color.RGBA{red, gold, green, blue, red} {
				p.dot(-0.7+0.35*float64(i), 0.55, 0.08, c)
			}
		},
		"cake": func(p pen) { // βασιλόπιτα
			p.oval(0, 0.35, 0.98, 0.5, ice)
			p.oval(0, 0.25, 0.85, 0.42, tan)
			p.box(-0.85, -0.05, 1.7, 0.3, tan)
			p.oval(0, -0.05, 0.85, 0.42, white)
			p.oval(0, -0.05, 0.68, 0.32, cream)
			p.star(0, -0.07, 0.24, red)
			p.dot(0.62, 0.72, 0.17, dkGold)
			p.dot(0.62, 0.72, 0.13, gold)
		},
		"elf": func(p pen) {
			p.poly(skin, -0.4, -0.05, -0.95, -0.2, -0.42, 0.25)
			p.poly(skin, 0.4, -0.05, 0.95, -0.2, 0.42, 0.25)
			p.poly(green, -0.35, 0.5, 0.35, 0.5, 0.6, 1, -0.6, 1)
			p.face(0, 0.12, 0.52)
			p.poly(green, -0.55, -0.15, 0.55, -0.15, 0.2, -1)
			p.box(-0.58, -0.25, 1.16, 0.16, red)
			p.dot(0.2, -0.98, 0.12, gold)
		},
		"snowman": func(p pen) {
			p.dot(0, 0.45, 0.55, ice)
			p.dot(0, 0.45, 0.51, white)
			p.dot(0, -0.25, 0.4, ice)
			p.dot(0, -0.25, 0.36, white)
			p.box(-0.32, -0.95, 0.64, 0.4, ink)
			p.box(-0.5, -0.6, 1, 0.1, ink)
			p.dot(-0.13, -0.32, 0.05, ink)
			p.dot(0.13, -0.32, 0.05, ink)
			p.poly(color.RGBA{240, 130, 30, 255}, 0, -0.26, 0, -0.14, 0.32, -0.18)
			p.box(-0.35, 0, 0.7, 0.12, red)
			p.dot(0, 0.35, 0.06, ink)
			p.dot(0, 0.6, 0.06, ink)
		},
		"carols": func(p pen) { // two children with a triangle
			pen{p.dst, p.cx - 0.45*p.r, p.cy + 0.2*p.r, 0.62 * p.r}.draw("child")
			pen{p.dst, p.cx + 0.45*p.r, p.cy + 0.2*p.r, 0.62 * p.r}.draw("child")
			p.line(0, -0.95, -0.25, -0.5, 0.07, dkGold)
			p.line(0, -0.95, 0.25, -0.5, 0.07, dkGold)
			p.line(-0.25, -0.5, 0.2, -0.5, 0.07, dkGold)
		},
		"sock": func(p pen) {
			p.box(-0.35, -0.7, 0.65, 1.1, red)
			p.dot(-0.02, 0.48, 0.35, red)
			p.dot(0.42, 0.55, 0.28, red)
			p.box(-0.02, 0.28, 0.44, 0.54, red)
			p.dot(0.55, 0.57, 0.2, green)
			p.box(-0.45, -0.92, 0.85, 0.32, white)
		},
	}
}

func (p pen) draw(kind string) {
	if f, ok := drawings[kind]; ok {
		f(p)
	}
}

// Has reports whether there is a drawing of this kind.
func Has(kind string) bool { return drawings[kind] != nil }

// Draw draws one object that fits in a circle of radius r.
func Draw(dst *ebiten.Image, kind string, cx, cy, r float64) { pen{dst, cx, cy, r}.draw(kind) }

var lampColors = []color.RGBA{{255, 210, 60, 255}, {255, 95, 95, 255}, {110, 190, 255, 255}, {255, 160, 60, 255}, {240, 140, 230, 255}}

// lampRows are the lamps per row, top to bottom: Jobs in all.
var lampRows = []int{1, 2, 3, 4}

// DrawTree draws the village tree with lit of its Jobs lamps on. The star on
// top lights up with the last one.
func DrawTree(dst *ebiten.Image, cx, top, h float64, lit int) {
	drawTree(dst, cx, top, h, lit, Jobs)
}

func drawTree(dst *ebiten.Image, cx, top, h float64, lit, lamps int) {
	p := pen{dst, cx, top, h}
	p.box(-0.05, 0.82, 0.1, 0.16, brown)
	for k := 2; k >= 0; k-- {
		f := float64(k)
		apex, base, half := 0.06+0.2*f, 0.4+0.22*f, 0.17+0.08*f
		p.poly(dkGrn, 0, apex-0.01, half+0.015, base+0.02, -half-0.015, base+0.02)
		p.poly(green, 0, apex, half, base, -half, base)
	}
	n := 0
	for row, count := range lampRows {
		for i := 0; i < count && n < lamps; i++ {
			x := (float64(i) - float64(count-1)/2) * 0.125
			y := 0.27 + 0.165*float64(row)
			if n < lit {
				c := lampColors[n%len(lampColors)]
				p.dot(x, y, 0.045, color.RGBA{c.R / 3, c.G / 3, c.B / 3, 85})
				p.dot(x, y, 0.027, c)
				p.dot(x-0.008, y-0.008, 0.008, white)
			} else {
				p.dot(x, y, 0.025, color.RGBA{70, 85, 85, 255})
			}
			n++
		}
	}
	if lit >= lamps {
		p.star(0, 0.055, 0.075, gold)
	} else {
		p.star(0, 0.055, 0.075, color.RGBA{150, 155, 160, 255})
	}
}

// DrawStarBand goes behind the ten stars of the end card, so the ones not
// won can be seen on it.
func DrawStarBand(dst *ebiten.Image) {
	pen{dst, 0, 0, 1}.box(282, 88, 366, 44, Theme.PrimaryColor)
}

// DrawScene fills the screen with the village square at night, the tree in
// the middle with lit lamps on, and the elf next to it.
func DrawScene(dst *ebiten.Image, lit int) {
	const w, h = float64(engine.ScreenWidth), float64(engine.ScreenHeight)
	dst.Fill(color.RGBA{24, 32, 72, 255})
	p := pen{dst, 0, 0, 1}
	for i := 0; i < 60; i++ { // snowflakes at fixed, scattered spots
		p.dot(math.Mod(float64(i)*217.3, w), math.Mod(float64(i)*131.7, 560), 1.5+float64(i%3), color.RGBA{200, 210, 235, 255})
	}
	p.oval(w/2, h+60, w*0.75, 220, snow)
	for _, x := range []float64{90, 270, 930, 1110} {
		y := 400 + 40*math.Abs(x+60-w/2)/w
		p.box(x, y, 130, 140, color.RGBA{120, 75, 65, 255})
		p.poly(snow, x-18, y+4, x+65, y-75, x+148, y+4)
		for _, wx := range []float64{x + 18, x + 76} {
			p.box(wx, y+35, 36, 40, gold)
			p.line(wx+18, y+35, wx+18, y+75, 3, brown)
		}
		p.box(x+48, y+92, 34, 48, dkBrn)
	}
	if lit >= Jobs {
		for i := 5; i > 0; i-- {
			p.dot(w/2, 370, 200+float64(i)*14, color.RGBA{16, 13, 5, 14})
		}
	}
	DrawTree(dst, w/2, 165, 430, lit)
	Draw(dst, "elf", 850, 545, 58)
	Draw(dst, "present", 440, 575, 34)
	Draw(dst, "present", 385, 590, 26)
}
