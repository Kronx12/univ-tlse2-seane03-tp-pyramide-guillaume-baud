package main

import (
	. "pyramide/peterlib"
)

func drawSquare(sideLength int) {
	Down()
	Forward(sideLength)
	Right()
	Forward(sideLength)
	Right()
	Forward(sideLength)
	Right()
	Forward(sideLength)
	Up()
}

func drawPyramid(layerCount int) {
	sideLength := 2
	for range layerCount {
		drawSquare(sideLength)

		// Move to the next square starting point
		South()
		Forward(1)
		West()
		Forward(1)

		// Reset orientation
		North()

		// Increase next sqaure size
		sideLength += 2
	}
}

func main() {
	drawPyramid(5)

	// --- Lancer l’animation ---
	Play()
}
