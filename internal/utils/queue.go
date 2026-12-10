package utils

import "container/heap"

type Item[T any] struct {
	value T
	index int
}

type Queue[T any] []*Item[T]

func (pq Queue[T]) Len() int { return len(pq) }

func (pq Queue[T]) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *Queue[T]) Push(x T) {
	n := len(*pq)
	item := &Item[T]{value: x, index: n}
	*pq = append(*pq, item)
}

func (pq *Queue[T]) Pop() T {
	old := *pq
	n := len(old)
	item := old[n-1]
	item.index = -1
	*pq = old[0 : n-1]
	return item.value
}

// PopFirst removes and returns the first element (FIFO behavior)
func (pq *Queue[T]) PopFirst() T {
	old := *pq
	item := old[0]
	item.index = -1
	*pq = old[1:]
	// Update indices for remaining items
	for i := range *pq {
		(*pq)[i].index = i
	}
	return item.value
}

type PriorityQueue[T any] struct {
	items prioritized[T]
}

func (pq *PriorityQueue[T]) Len() int { return pq.items.Len() }

func (pq *PriorityQueue[T]) Push(value T, priority int) {
	heap.Push(&pq.items, prioritizedItem[T]{value: value, priority: priority})
}

func (pq *PriorityQueue[T]) Pop() (T, int) {
	item := heap.Pop(&pq.items).(prioritizedItem[T])
	return item.value, item.priority
}

type prioritizedItem[T any] struct {
	value    T
	priority int
}

type prioritized[T any] []prioritizedItem[T]

func (p prioritized[T]) Len() int           { return len(p) }
func (p prioritized[T]) Less(i, j int) bool { return p[i].priority < p[j].priority }
func (p prioritized[T]) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }

func (p *prioritized[T]) Push(x any) { *p = append(*p, x.(prioritizedItem[T])) }

func (p *prioritized[T]) Pop() any {
	old := *p
	n := len(old)
	item := old[n-1]
	*p = old[:n-1]
	return item
}
