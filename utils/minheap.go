package utils

import (
	"cmp"
	"fmt"
)

type FHElem[K comparable, S cmp.Ordered] struct {
	score    S
	key      K
	children []*FHElem[K, S]
	parent   *FHElem[K, S]
	marked   bool
}

type FibHeap[K comparable, S cmp.Ordered] struct {
	minRoot  *FHElem[K, S]
	roots    []*FHElem[K, S]
	elements map[K]*FHElem[K, S]
}

func MakeFibHeap[K comparable, S cmp.Ordered]() FibHeap[K, S] {
	return FibHeap[K, S]{minRoot: nil, roots: []*FHElem[K, S]{}, elements: map[K]*FHElem[K, S]{}}
}

func (heap *FibHeap[K, S]) FindMin() (K, S) {
	return heap.minRoot.key, heap.minRoot.score
}

func (heap *FibHeap[K, S]) Merge(otherQ FibHeap[K, S]) {
	minHead := heap.minRoot

	if otherQ.minRoot.score < minHead.score {
		minHead = otherQ.minRoot
	}
	for _, head := range otherQ.roots {
		heap.roots = append(heap.roots, head)
	}
	heap.minRoot = minHead
}

func (heap *FibHeap[K, S]) InsertOrChangeScore(key K, newScore S) {
	if _, ok := heap.elements[key]; ok {
		heap.ChangeScore(key, newScore)
		return
	}
	heap.Insert(key, newScore)
}

func (heap *FibHeap[K, S]) Insert(key K, score S) {
	if _, ok := heap.elements[key]; ok {
		panic("element " + fmt.Sprint(key) + " already in heap")
	}
	newElem := FHElem[K, S]{score: score, key: key, marked: false, children: make([]*FHElem[K, S], 0), parent: nil}
	heap.elements[key] = &newElem
	heap.roots = append(heap.roots, &newElem)
	if heap.minRoot == nil {
		heap.minRoot = &newElem
		return
	}
	if score <= heap.minRoot.score {
		heap.minRoot = &newElem
	}
}

func (heap *FibHeap[K, S]) IsEmpty() bool {
	return len(heap.elements) == 0
}

func combineRoots[K comparable, S cmp.Ordered](degreeMap map[int]*FHElem[K, S], root *FHElem[K, S], other *FHElem[K, S]) {
	if other.score < root.score {
		tmp := root
		root = other
		other = tmp
	}
	other.children = append(other.children, root)
	root.parent = other
	if other2, ok := degreeMap[len(root.children)]; ok {
		delete(degreeMap, len(other2.children))
		combineRoots(degreeMap, other, other2)
		return
	}
	degreeMap[len(other.children)] = other
}

func (heap *FibHeap[K, S]) DeleteMin() {
	// phase 1 - remove min
	current := heap.minRoot
	heap.minRoot = nil
	delete(heap.elements, current.key)
	for _, child := range current.children {
		heap.roots = append(heap.roots, child)
	}
	if heap.IsEmpty() {
		return
	}
	// phase 2 - combine roots
	degreeMap := make(map[int]*FHElem[K, S])
	for _, root := range heap.roots {
		if root == current {
			continue
		}
		if _, ok := degreeMap[len(root.children)]; !ok {
			degreeMap[len(root.children)] = root
			continue
		}
		other := degreeMap[len(root.children)]
		delete(degreeMap, len(root.children))
		combineRoots(degreeMap, root, other)
	}
	fmt.Println(degreeMap, len(heap.elements), len(heap.roots))
	heap.roots = make([]*FHElem[K, S], len(degreeMap))
	c := 0
	for idx := range degreeMap {
		heap.roots[c] = degreeMap[idx]
		c++
	}
	fmt.Println(heap.roots)
	// phase 3 - find min
	heap.minRoot = heap.roots[0]
	for _, root := range heap.roots[1:] {
		if root.score < heap.minRoot.score {
			heap.minRoot = root
		}
	}
}

func (heap *FibHeap[K, S]) ChangeScore(key K, newScore S) {
	element := heap.elements[key]
	element.score = newScore
	if element.score <= heap.minRoot.score {
		heap.minRoot = element
	}
	if element.parent == nil {
		return
	}
	if element.score >= element.parent.score {
		return
	}
	current := element
	for current.parent != nil {
		if !current.marked {
			current.marked = true
			break
		}
		parent := element.parent
		RemoveElem(element.parent.children, element)
		element.parent = nil
		element.marked = false
		heap.roots = append(heap.roots, element)
		current = parent
	}
}
