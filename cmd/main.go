package main

import (
	"github.com/aenlemmea/aopf/internal"
)

func main() {
	width := 30
	height := 20
	cellSize := 25

	grid := internal.NewGrid2D(width, height, true)

	for x := 5; x < 20; x++ {
		n := internal.Node{X: x, Y: 10}
		cell := grid.Get(n)
		if cell != nil {
			cell.Walkable = false
		}
	}

	visual := internal.NewVisual(grid, cellSize)

	visual.SetStart(internal.Node{X: 2, Y: 2})
	visual.SetGoal(internal.Node{X: 25, Y: 15})

	visual.Run()
}
