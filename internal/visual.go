package internal

import (
	"fmt"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

var (
	walkableColor = color.RGBA{200, 200, 200, 255}
	blockedColor  = color.RGBA{255, 252, 224, 255}
	pathColor     = color.RGBA{255, 255, 255, 255}
	startColor    = color.RGBA{0, 200, 0, 255}
	goalColor     = color.RGBA{200, 0, 0, 255}
)

const (
	screenWidth  = 1280
	screenHeight = 720
)

type Camera struct {
	X float64
	Y float64
}

type Visual struct {
	grid     *Grid2D
	cellSize int

	start Node
	goal  Node
	path  []Node

	camera Camera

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

func (v *Visual) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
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
		float64(x*v.cellSize)-v.camera.X,
		float64(y*v.cellSize)-v.camera.Y,
	)

	screen.DrawImage(v.cellImage, &v.op)
}

func (c *Camera) SnapTo(x, y int, cellSize int) {
	worldX := float64(x * cellSize)
	worldY := float64(y * cellSize)

	c.X = worldX - float64(screenWidth)/2
	c.Y = worldY - float64(screenHeight)/2
}

func (c *Camera) snapCenter(v *Visual) {
	c.SnapTo(v.start.X, v.start.Y, v.cellSize)
}

func (v *Visual) Update() error {
	speed := 10.0

	if ebiten.IsKeyPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}

	if ebiten.IsKeyPressed(ebiten.KeyW) {
		v.camera.Y -= speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		v.camera.Y += speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		v.camera.X -= speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		v.camera.X += speed
	}
	if ebiten.IsKeyPressed(ebiten.KeySpace) {
		v.camera.snapCenter(v)
	}
	if ebiten.IsKeyPressed(ebiten.KeyEnter) {
		path, _ := AStar(v.grid, v.start, v.goal)
		v.SetPath(path)
	}

	return nil
}

func (v *Visual) Run() {
	ebiten.SetWindowTitle("Pathfinding Sandbox")
	ebiten.SetVsyncEnabled(false)
	ebiten.SetWindowSize(1280, 720)

	if err := ebiten.RunGame(v); err != nil {
		log.Fatal(err)
	}
}

// TODO: Explore DrawTriangles. Try vertex buffer.
func (v *Visual) Draw(screen *ebiten.Image) {

	screen.Fill(color.Black)

	startX := int(math.Floor(v.camera.X / float64(v.cellSize)))
	startY := int(math.Floor(v.camera.Y / float64(v.cellSize)))

	endX := startX + screenWidth/v.cellSize + 2
	endY := startY + screenHeight/v.cellSize + 2

	for y := startY; y < endY; y++ {
		for x := startX; x < endX; x++ {

			n := Node{X: x, Y: y}

			if !v.grid.Passable(n) {
				v.drawCell(screen, x, y, blockedColor)
			} else {
				v.drawCell(screen, x, y, walkableColor)
			}
		}
	}

	// Path
	for _, n := range v.path {
		v.drawCell(screen, n.X, n.Y, pathColor)
	}

	v.drawCell(screen, v.start.X, v.start.Y, startColor)
	v.drawCell(screen, v.goal.X, v.goal.Y, goalColor)

	debugText := fmt.Sprintf(
		"[FPS]: %.2f\n[TPS]: %.2f",
		ebiten.ActualFPS(),
		ebiten.ActualTPS(),
	)

	ebitenutil.DebugPrint(screen, debugText)
}
