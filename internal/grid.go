package internal

type Node struct {
	X, Y int
}

const (
	CellDefault = 1 << iota
	CellDynamic
	CellFlowable
)

type Cell struct {
	Walkable bool
	Cost     float64
	Custom   uint32
}

type Grid2D struct {
	width, height int
	grid          [][]Cell // TODO: Switch to 1D with offset calc.
	allowDiagonal bool
}

func NewGrid2D(width, height int, allowDiagonal bool) *Grid2D {
	g := &Grid2D{
		width:         width,
		height:        height,
		allowDiagonal: allowDiagonal,
		grid:          make([][]Cell, height),
	}

	for y := range height {
		g.grid[y] = make([]Cell, width)
		for x := range width {
			g.grid[y][x] = Cell{
				Walkable: true,
				Cost:     1.0,
				Custom:   CellDefault,
			}
		}
	}

	return g
}

func (g *Grid2D) InBounds(n Node) bool {
	return n.X >= 0 && n.X < g.width &&
		n.Y >= 0 && n.Y < g.height
}

func (g *Grid2D) Get(n Node) *Cell {
	if !g.InBounds(n) {
		return nil
	}
	return &g.grid[n.Y][n.X]
}

func (g *Grid2D) Passable(n Node) bool {
	if !g.InBounds(n) {
		return false
	}
	return g.grid[n.Y][n.X].Walkable
}

func (g *Grid2D) Cost(from, to Node) float64 {
	if !g.InBounds(to) {
		return 0
	}

	base := g.grid[to.Y][to.X].Cost

	// Diagonal cost adjustment
	if from.X != to.X && from.Y != to.Y {
		return base * 1.41421356237 // sqrt(2)
	}

	return base
}

func (g *Grid2D) Neighbors(n Node) []Node {
	dirs4 := []Node{
		{1, 0}, {-1, 0},
		{0, 1}, {0, -1},
	}

	dirs8 := []Node{
		{1, 1}, {1, -1},
		{-1, 1}, {-1, -1},
	}

	var neighbors []Node

	for _, d := range dirs4 {
		next := Node{n.X + d.X, n.Y + d.Y}
		if g.InBounds(next) && g.Passable(next) {
			neighbors = append(neighbors, next)
		}
	}

	if g.allowDiagonal {
		for _, d := range dirs8 {
			next := Node{n.X + d.X, n.Y + d.Y}
			if g.InBounds(next) && g.Passable(next) {
				neighbors = append(neighbors, next)
			}
		}
	}

	return neighbors
}
