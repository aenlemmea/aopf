package main

import (
	"github.com/aenlemmea/aopf/internal"
)

func main() {
	cellSize := 25

	// Infinite sparse grid
	grid := internal.NewGrid2D(true)

	// Add a horizontal wall
	for x := 5; x < 20; x++ {
		n := internal.Node{X: x, Y: 10}

		grid.Set(n, internal.Cell{
			Walkable: false,
			Cost:     1.0,
			Custom:   internal.CellDefault,
		})
	}

	visual := internal.NewVisual(grid, cellSize)

	visual.SetStart(internal.Node{X: 2, Y: 2})
	visual.SetGoal(internal.Node{X: 25, Y: 15})

	visual.Run()
}
