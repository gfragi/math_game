package engine

import "testing"

func TestFitScreenFollowsTheLetterbox(t *testing.T) {
	b := Button{X: 640, Y: 360, W: 128, H: 72}
	for _, c := range []struct {
		name       string
		x, y, w, h float64
		want       Button
	}{
		{"same size", 0, 0, 1280, 720, Button{X: 640, Y: 360, W: 128, H: 72}},
		{"half size, moved", 10, 20, 640, 360, Button{X: 330, Y: 200, W: 64, H: 36}},
		{"bars above and below", 0, 0, 1280, 920, Button{X: 640, Y: 460, W: 128, H: 72}},
		{"bars at the sides", 0, 0, 1480, 720, Button{X: 740, Y: 360, W: 128, H: 72}},
	} {
		if got := fitScreen(b, c.x, c.y, c.w, c.h); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}
