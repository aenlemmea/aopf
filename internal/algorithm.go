package internal

import (
	"container/heap"
	"math"
)

type Stats struct {
	NodesExpanded int
	PathLength    int
}

func heuristic(a, b Node) float64 {
	dx := math.Abs(float64(a.X - b.X))
	dy := math.Abs(float64(a.Y - b.Y))

	return dx + dy
}

type item struct {
	node     Node
	priority float64
	index    int
}

type priorityQueue []*item

func (pq priorityQueue) Len() int { return len(pq) }

func (pq priorityQueue) Less(i, j int) bool {
	return pq[i].priority < pq[j].priority
}

func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *priorityQueue) Push(x interface{}) {
	it := x.(*item)
	it.index = len(*pq)
	*pq = append(*pq, it)
}

func (pq *priorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	it := old[n-1]
	old[n-1] = nil
	*pq = old[0 : n-1]
	return it
}

func AStar(grid *Grid2D, start, goal Node) ([]Node, Stats) {

	openSet := &priorityQueue{}
	heap.Init(openSet)

	heap.Push(openSet, &item{
		node:     start,
		priority: 0,
	})

	cameFrom := make(map[Node]Node)

	gScore := make(map[Node]float64)
	gScore[start] = 0

	fScore := make(map[Node]float64)
	fScore[start] = heuristic(start, goal)

	stats := Stats{}

	for openSet.Len() > 0 {

		current := heap.Pop(openSet).(*item).node
		stats.NodesExpanded++

		if current == goal {
			path := reconstructPath(cameFrom, current)
			stats.PathLength = len(path)
			return path, stats
		}

		for _, neighbor := range grid.Neighbors(current) {

			tentativeG := gScore[current] + grid.Cost(current, neighbor)

			prevG, seen := gScore[neighbor]
			if !seen || tentativeG < prevG {

				cameFrom[neighbor] = current
				gScore[neighbor] = tentativeG

				f := tentativeG + heuristic(neighbor, goal)
				fScore[neighbor] = f

				heap.Push(openSet, &item{
					node:     neighbor,
					priority: f,
				})
			}
		}
	}

	return nil, stats
}

func reconstructPath(cameFrom map[Node]Node, current Node) []Node {
	var totalPath []Node
	totalPath = append(totalPath, current)

	for {
		prev, ok := cameFrom[current]
		if !ok {
			break
		}
		current = prev
		totalPath = append(totalPath, current)
	}

	// reverse
	for i, j := 0, len(totalPath)-1; i < j; i, j = i+1, j-1 {
		totalPath[i], totalPath[j] = totalPath[j], totalPath[i]
	}

	return totalPath
}
