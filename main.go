package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"school_games/game"
)

func main() {
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle("Μικροί Μαθηματικοί: Οι Αριθμοί ως το 10")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	g, err := game.NewGame()
	if err != nil {
		log.Fatalf("Σφάλμα εκκίνησης παιχνιδιού: %v", err)
	}

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
