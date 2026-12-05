package utils

import (
	"fmt"
	"slices"
)

type Queue[T any] struct {
	inStack  []T
	outStack []T
}

func MakeQ[T any]() Queue[T] {
	return Queue[T]{inStack: make([]T, 0), outStack: make([]T, 0)}
}

func (q *Queue[T]) Push(e T) {
	q.inStack = append(q.inStack, e)
}

func (q *Queue[T]) Len() int {
	return len(q.inStack) + len(q.outStack)
}

func (q *Queue[T]) Pop() T {
	if len(q.outStack) == 0 {
		for _, e := range q.inStack {
			q.outStack = append(q.outStack, e)
		}
		q.inStack = q.inStack[0:0]
	}
	e := q.outStack[len(q.outStack)-1]
	q.outStack = q.outStack[0 : len(q.outStack)-1]
	return e
}

func (q Queue[T]) ToString() string {
	slices.Reverse(q.outStack)
	return fmt.Sprintf("%v %v", q.outStack, q.inStack)
}
