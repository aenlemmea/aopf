package internal

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Visual struct {
	grid     *Grid2D
	cellSize int

	start Node
	goal  Node
	path  []Node

	cellImage *ebiten.Image
	op        ebiten.DrawImageOptions
}

func NewVisual(g *Grid2D, cellSize int) *Visual {
	img := ebiten.NewImage(cellSize, cellSize)
	return &Visual{
		grid:      g,
		cellSize:  cellSize,
		cellImage: img,
	}
}

func (v *Visual) SetStart(n Node) {
	v.start = n
}

func (v *Visual) SetGoal(n Node) {
	v.goal = n
}

func (v *Visual) SetPath(p []Node) {
	v.path = p
}

func (v *Visual) drawCell(screen *ebiten.Image, x, y int, clr color.Color) {
	v.cellImage.Fill(clr)

	v.op.GeoM.Reset()
	v.op.GeoM.Translate(
		float64(x*v.cellSize),
		float64(y*v.cellSize),
	)

	screen.DrawImage(v.cellImage, &v.op)
}

func (v *Visual) Update() error {
	return nil
}

func (v *Visual) Layout(outsideWidth, outsideHeight int) (int, int) {
	return v.grid.width * v.cellSize,
		v.grid.height * v.cellSize
}

func (v *Visual) Run() {
	ebiten.SetWindowTitle("Pathfinding Sandbox")
	ebiten.SetVsyncEnabled(false)

	if err := ebiten.RunGame(v); err != nil {
		log.Fatal(err)
	}
}

// TODO: Explore DrawTriangles. Try vertex buffer.
func (v *Visual) Draw(screen *ebiten.Image) {

	for y := 0; y < v.grid.height; y++ {
		for x := 0; x < v.grid.width; x++ {

			cell := v.grid.grid[y][x]

			var clr color.Color

			if !cell.Walkable {
				clr = color.RGBA{30, 30, 30, 255}
			} else {
				clr = color.RGBA{200, 200, 200, 255}
			}

			v.drawCell(screen, x, y, clr)
		}
	}

	// Draw path
	for _, n := range v.path {
		v.drawCell(screen, n.X, n.Y, color.RGBA{255, 255, 255, 255})
	}

	// Draw start
	v.drawCell(screen, v.start.X, v.start.Y, color.RGBA{0, 200, 0, 255})

	// Draw goal
	v.drawCell(screen, v.goal.X, v.goal.Y, color.RGBA{200, 0, 0, 255})

	// Draw FPS + TPS

	fps := ebiten.ActualFPS()
	tps := ebiten.ActualTPS()

	debugText := fmt.Sprintf(
		"[FPS]: %.2f\n[TPS]: %.2f\n",
		fps,
		tps,
	)
	ebitenutil.DebugPrint(screen, debugText)
}
