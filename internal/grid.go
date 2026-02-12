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
	//grid          [][]Cell // TODO: Switch to 1D with offset calc.
	cells         map[Node]Cell
	allowDiagonal bool
}

func NewGrid2D(allowDiagonal bool) *Grid2D {
	return &Grid2D{
		cells:         make(map[Node]Cell),
		allowDiagonal: allowDiagonal,
	}
}

func (g *Grid2D) InBounds(n Node) bool {
	return n.X >= 0 && n.X < g.width &&
		n.Y >= 0 && n.Y < g.height
}

func (g *Grid2D) Set(n Node, c Cell) {
	g.cells[n] = c
}

func (g *Grid2D) Get(n Node) Cell {
	cell, ok := g.cells[n]
	if !ok {
		return Cell{
			Walkable: true,
			Cost:     1.0,
			Custom:   CellDefault,
		}
	}
	return cell
}

func (g *Grid2D) Passable(n Node) bool {
	return g.Get(n).Walkable
}

func (g *Grid2D) Cost(from, to Node) float64 {
	base := g.Get(to).Cost

	if from.X != to.X && from.Y != to.Y {
		return base * 1.41421356237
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
		if g.Passable(next) {
			neighbors = append(neighbors, next)
		}
	}

	if g.allowDiagonal {
		for _, d := range dirs8 {
			next := Node{n.X + d.X, n.Y + d.Y}
			if g.Passable(next) {
				neighbors = append(neighbors, next)
			}
		}
	}

	return neighbors
}
