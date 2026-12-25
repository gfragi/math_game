package engine

// Link is a button that opens a web page outside the game. The caller draws
// the button; Link only handles the opening.
//
// Browsers block new tabs that a page opens by itself, and the game sees a
// tap only on its next frame, which is too late to count as the visitor's own
// click (Safari is the strictest). So on the web, Show lays a real, invisible
// <a target="_blank"> over the drawn button, and the browser follows it.
// Natively, Click opens the default browser.
type Link struct {
	URL, Label string
	Button     Button
}

// fitScreen maps b from game coordinates to a page area of size w x h at x, y,
// where the game is centred at the largest scale that fits (as Ebitengine does).
func fitScreen(b Button, x, y, w, h float64) Button {
	scale := min(w/float64(ScreenWidth), h/float64(ScreenHeight))
	x += (w - scale*float64(ScreenWidth)) / 2
	y += (h - scale*float64(ScreenHeight)) / 2
	return Button{X: x + b.X*scale, Y: y + b.Y*scale, W: b.W * scale, H: b.H * scale}
}
