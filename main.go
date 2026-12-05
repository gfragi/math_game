package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"school_games/app"
)

func main() {
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle(app.Name)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	a, err := app.New()
	if err != nil {
		log.Fatalf("Σφάλμα εκκίνησης παιχνιδιού: %v", err)
	}
	if err := ebiten.RunGame(a); err != nil {
		log.Fatal(err)
	}
}
