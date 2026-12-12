package utils

type Edge[T any] struct {
	To   T
	Cost int
}

type searchNode[T any] struct {
	state T
	cost  int
}

func AStar[T comparable](
	start T,
	next func(T) []Edge[T],
	goal func(T) bool,
	heuristic func(T) int,
) int {
	estimate := func(state T) int {
		if heuristic == nil {
			return 0
		}
		return heuristic(state)
	}

	costs := map[T]int{start: 0}
	visited := map[T]bool{}

	pq := &PriorityQueue[searchNode[T]]{}
	pq.Push(searchNode[T]{state: start}, estimate(start))

	for pq.Len() > 0 {
		curr, _ := pq.Pop()
		if visited[curr.state] {
			continue
		}
		visited[curr.state] = true

		if goal(curr.state) {
			return curr.cost
		}

		for _, edge := range next(curr.state) {
			cost := curr.cost + edge.Cost
			if known, ok := costs[edge.To]; ok && known <= cost {
				continue
			}
			costs[edge.To] = cost
			pq.Push(searchNode[T]{state: edge.To, cost: cost}, cost+estimate(edge.To))
		}
	}

	return -1
}
