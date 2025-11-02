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

func preparePosition() {
	Left()
	Forward(1)
	Right()
	Forward(1)
	Right()
}

func drawPyramid(stagesCount int) {
	stage := 0
	sideLength := 2
	for stage < stagesCount {
		drawSquare(sideLength)
		// Move to the next square starting point
		preparePosition()
		// Increase next square size
		sideLength += 2
		stage++
	}
}

func main() {
	drawPyramid(5)

	// --- Lancer l’animation ---
	Play()
}
