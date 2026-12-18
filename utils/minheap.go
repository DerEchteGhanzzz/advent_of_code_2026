package utils

import (
	"cmp"
	"fmt"
	"math/rand"
	"slices"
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
		heap.roots = make([]*FHElem[K, S], 0)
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
	current, ok := heap.elements[key]
	if !ok {
		panic(fmt.Sprint(key) + " is not present in heap")
	}
	if newScore > current.score {
		panic("cannot increase key")
	}
	current.score = newScore
	if current.score <= heap.minRoot.score {
		heap.minRoot = current
	}
	if current.parent == nil {
		return
	}
	if current.score > current.parent.score {
		return
	}
	current.marked = true
	for current.parent != nil {
		if !current.marked {
			current.marked = true
			break
		}
		parent := current.parent
		parent.children = RemoveElem(parent.children, current)
		current.parent = nil
		current.marked = false
		heap.roots = append(heap.roots, current)
		current = parent
	}
}

func heapInsert(heap *FibHeap[int, int], i int) {
	fmt.Println("insert")
	rootLen := len(heap.roots)
	heap.insert(i, rand.Intn(100))
	if rootLen+1 != len(heap.roots) {
		panic("insert failed")
	}
	checkHeap(*heap, false)
}

func checkHeap(heap FibHeap[int, int], afterDelete bool) {
	fmt.Println("checking")
	treeCount := 0
	degreeMap := map[int]bool{}
	for _, root := range heap.roots {
		if _, ok := degreeMap[len(root.children)]; afterDelete && ok {
			panic("Two roots have same degree")
		}
		degreeMap[len(root.children)] = true
		stack := []*FHElem[int, int]{root}
		scores := []int{heap.minRoot.score}
		if root.parent != nil {
			panic("Root cannot have parent")
		}
		for len(stack) > 0 {
			treeCount += 1
			prevScore := scores[len(scores)-1]
			scores = scores[:len(scores)-1]
			current := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, child := range current.children {
				if child.parent != current {
					fmt.Println("Childs parent is", child.parent)
					fmt.Println("But should be", current)
					fmt.Println("Child is root:", slices.Contains(heap.roots, child))
					panic("Parental issue")
				}
				stack = append(stack, child)
				scores = append(scores, current.score)
			}
			if current.score < prevScore {
				panic("Heap property issue")
			}
		}
	}
	if heap.Len() != treeCount {
		panic("Bureaucracy issue")
	}
}

func heapDeleteMin(heap *FibHeap[int, int]) {
	fmt.Println("delete")
	heapLen := heap.Len()
	heap.deleteMin()
	checkHeap(*heap, true)
	if heap.Len()+1 != heapLen {
		panic("Heap len issue")
	}
}

func heapDecreaseScore(heap *FibHeap[int, int], i int) {
	fmt.Println("decrease")
	e, ok := heap.elements[i]
	if !ok {
		return
	}
	heap.decreaseScore(i, e.score-rand.Intn(10))
	checkHeap(*heap, false)
}

func TestMinHeap() {
	maxCount := 1000
	chunkSize := maxCount / 100
	count := 0
	fmt.Println("Testing Heap")
	h := MakeFibHeap[int, int]()
	heapInsert(&h, count)
	for !h.IsEmpty() {
		heapDeleteMin(&h)
		if count < maxCount {
			for i := count; i < count+chunkSize; i++ {
				heapInsert(&h, i)
			}
			count += chunkSize
			for i := count / 2; i < count; i++ {
				heapDecreaseScore(&h, i)
			}
		}
	}
	stack := []int{}
	for i := range 1000 {
		heapInsert(&h, i)
	}
	for range 100 {
		heapDecreaseScore(&h, rand.Intn(1000))
	}
	score := h.minRoot.score
	for !h.IsEmpty() {
		_, s := h.findMin()
		if s < score {
			panic("Heap Issue")
		}
		score = s
		stack = append(stack, s)
		heapDeleteMin(&h)
	}
	fmt.Println(stack)
	fmt.Println("TestsComplete")
}
