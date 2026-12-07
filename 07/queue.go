package main

type Queue[T any] struct {
	buf  []T
	head int
	size int
}

func NewQueue[T any]() *Queue[T] {
	return &Queue[T]{
		size: 0,
		head: 0,
	}
}

func (q *Queue[T]) grow() {
	newCap := max(len(q.buf)*2, 8)
	nb := make([]T, newCap)

	for i := 0; i < q.size; i++ {
		nb[i] = q.buf[(q.head+i)%len(q.buf)]
	}

	q.buf = nb
	q.head = 0
}

// Enqueue
func (q *Queue[T]) Enqueue(v T) {
	if q.size == len(q.buf) {
		q.grow()
	}

	q.buf[(q.head+q.size)%len(q.buf)] = v
	q.size++
}

// Dequeue
func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T

	if q.size == 0 {
		return zero, false
	}

	v := q.buf[q.head]
	q.buf[q.head] = zero
	q.head = (q.head + 1) % len(q.buf)
	q.size--

	return v, true
}

// IsEmpty
func (q *Queue[T]) IsEmpty() bool {
	return q.size == 0
}

// Size
func (q *Queue[T]) Size() int {
	return q.size
}
