package utils

import (
	"cmp"
	"fmt"
	"math/rand"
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

// returns and removes the lowest scoring element
func (heap *FibHeap[K, S]) Pop() (K, S) {
	k, v := heap.findMin()
	heap.deleteMin()
	return k, v
}

func (heap *FibHeap[K, S]) Push(key K, newScore S) {
	if _, ok := heap.elements[key]; ok {
		heap.decreaseScore(key, newScore)
		return
	}
	heap.insert(key, newScore)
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

func (heap *FibHeap[K, S]) FindScore(key K) S {
	return heap.elements[key].score
}

func (heap *FibHeap[K, S]) Len() int {
	return len(heap.elements)
}

// returns, but does not remove, the lowest scoring element
func (heap *FibHeap[K, S]) findMin() (K, S) {
	return heap.minRoot.key, heap.minRoot.score
}

func (heap *FibHeap[K, S]) IsEmpty() bool {
	return len(heap.elements) == 0
}

func (heap *FibHeap[K, S]) insert(key K, score S) {
	if _, ok := heap.elements[key]; ok {
		panic("element " + fmt.Sprint(key) + " already in heap")
	}
	newElem := &FHElem[K, S]{score: score, key: key, marked: false, children: make([]*FHElem[K, S], 0), parent: nil}
	heap.elements[key] = newElem
	heap.roots = append(heap.roots, newElem)
	fmt.Println("oldMinRoot", heap.minRoot)
	if heap.minRoot == nil {
		heap.minRoot = newElem
		return
	}
	if score <= heap.minRoot.score {
		heap.minRoot = newElem
	}
}

func combineRoots[K comparable, S cmp.Ordered](degreeMap map[int]*FHElem[K, S], root *FHElem[K, S]) {
	if _, ok := degreeMap[len(root.children)]; !ok {
		degreeMap[len(root.children)] = root
		return
	}
	other := degreeMap[len(root.children)]
	delete(degreeMap, len(root.children))
	if root.score < other.score {
		tmp := root
		root = other
		other = tmp
	}
	other.children = append(other.children, root)
	root.parent = other
	combineRoots(degreeMap, other)
}

// deletes the lowest scoring element
func (heap *FibHeap[K, S]) deleteMin() {
	// phase 1 - remove min
	current := *heap.minRoot
	heap.minRoot = nil
	delete(heap.elements, current.key)
	for _, child := range current.children {
		child.parent = nil
		heap.roots = append(heap.roots, child)
	}
	current.children = make([]*FHElem[K, S], 0)
	if heap.IsEmpty() {
		return
	}
	// phase 2 - combine roots
	degreeMap := make(map[int]*FHElem[K, S])
	for _, root := range heap.roots {
		if root.key == current.key {
			continue
		}
		combineRoots(degreeMap, root)
	}
	heap.roots = make([]*FHElem[K, S], len(degreeMap))
	c := 0
	for idx := range degreeMap {
		heap.roots[c] = degreeMap[idx]
		c++
	}
	// phase 3 - find min
	heap.minRoot = heap.roots[0]
	for _, root := range heap.roots[1:] {
		if root.score < heap.minRoot.score {
			heap.minRoot = root
		}
	}
}

func (heap *FibHeap[K, S]) decreaseScore(key K, newScore S) {
	current := heap.elements[key]
	if newScore > current.score {
		panic("cannot increase key")
	}
	current.score = newScore
	if current.score < heap.minRoot.score {
		heap.minRoot = current
	}
	if current.parent == nil {
		return
	}
	if current.score > current.parent.score {
		return
	}
	for current.parent != nil {
		if !current.marked {
			current.marked = true
			break
		}
		parent := current.parent
		RemoveElem(parent.children, current)
		current.parent = nil
		current.marked = false
		heap.roots = append(heap.roots, current)
		current = parent
	}
}

func heapInsert(heap FibHeap[int, int], i int) {
	rootLen := len(heap.roots)
	heap.insert(i, rand.Int())
	if rootLen+1 != len(heap.roots) {
		panic("insert failed")
	}
	checkHeap(heap)
}

func checkHeap(heap FibHeap[int, int]) {
	treeCount := 0
	degreeMap := map[int]bool{}
	for _, root := range heap.roots {
		if _, ok := degreeMap[len(root.children)]; ok {
			panic("Two roots have same degree")
		}
		degreeMap[len(root.children)] = true
		stack := []*FHElem[int, int]{root}
		scores := []int{heap.minRoot.score}
		for len(stack) > 0 {
			treeCount += 1
			prevScore := scores[len(scores)-1]
			scores = scores[:len(scores)-1]
			current := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			if current.score < prevScore {
				panic("Heap property issue")
			}
			for _, child := range current.children {
				if child.parent != current {
					panic("Parental issue")
				}
				stack = append(stack, child)
				scores = append(scores, current.score)
			}
		}
	}
	if heap.Len() != treeCount {
		panic("Bureaucracy issue")
	}
}

func heapDeleteMin(heap FibHeap[int, int]) {
	heapLen := heap.Len()
	heap.deleteMin()
	checkHeap(heap)
	if heap.Len()+1 != heapLen {
		panic("Heap len issue")
	}
}

func heapDecreaseScore(heap FibHeap[int, int], i int) {
	heap.decreaseScore(i, i-rand.Int())
	checkHeap(heap)
}

func TestMinHeap() {
	maxCount := 10000000
	count := 0
	fmt.Println("Testing Heap")
	h := MakeFibHeap[int, int]()
	heapInsert(h, count)
	for !h.IsEmpty() {
		heapDeleteMin(h)
		if count < maxCount {
			for i := count; i < maxCount; i++ {
				heapInsert(h, i)
				count += 1
			}
			for i := count / 2; i < count; i++ {
				heapDecreaseScore(h, i)
			}
		}
	}
	fmt.Println("TestsComplete")
}
