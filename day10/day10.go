package day10

import (
	"aoc2026/utils"
	"fmt"
	"math"
	"strconv"
)

type Point struct {
	x int
	y int
}

func getDirs() []Point {
	return []Point{{1, 0}, {0, 1}, {0, -1}, {-1, 0}}
}

func outOfBounds(charMap [][]string, p Point) bool {
	return p.x < 0 || p.x >= len(charMap[0]) || p.y >= len(charMap) || p.y < 0
}

func add(p1 Point, p2 Point) Point {
	return Point{x: p1.x + p2.x, y: p1.y + p2.y}
}

func sub(p1 Point, p2 Point) Point {
	return Point{x: p1.x - p2.x, y: p1.y - p2.y}
}

func checkBlocked(charMap [][]string, point Point, direction Point) bool {
	neigh := add(point, direction)
	if outOfBounds(charMap, neigh) || charMap[neigh.y][neigh.x] == "#" {
		return true
	}
	return false
}

func parseMaps(input []string) [][][]string {
	charMapLines := [][]string{{}}
	for _, line := range input {
		if line == "" {
			charMapLines = append(charMapLines, []string{})
			continue
		}
		charMapLines[len(charMapLines)-1] = append(charMapLines[len(charMapLines)-1], line)
	}
	charMapMap := [][][]string{}
	for _, lines := range charMapLines {
		charMapMap = append(charMapMap, utils.ToCharMap(lines))
	}
	return charMapMap
}

func mul(p Point, i int) Point {
	return Point{p.x * i, p.y * i}
}

func countNeighs(charMap [][]string, point Point) int {
	neighs := 0
	for _, dir := range getDirs() {
		if checkBlocked(charMap, point, dir) {
			continue
		}
		neighs += 1
	}
	return neighs
}

func singleBotBfs(charMap [][]string, start Point, end Point) map[Point]string {
	q := utils.MakeQ[utils.Pair[Point, string]]()
	q.Push(utils.Pair[Point, string]{A: start, B: ""})
	visited := make(map[Point]string, 0)
	for q.Len() > 0 {
		p := q.Pop()
		current := p.A
		path := p.B
		visited[current] = path
		if current == end {
			break
		}
		for _, dir := range getDirs() {
			newChar := ""
			if dir == (Point{1, 0}) {
				newChar = "R"
			}
			if dir == (Point{-1, 0}) {
				newChar = "L"
			}
			if dir == (Point{0, 1}) {
				newChar = "D"
			}
			if dir == (Point{0, -1}) {
				newChar = "U"
			}
			if checkBlocked(charMap, current, dir) {
				continue
			}
			neigh := add(current, dir)
			if _, ok := visited[neigh]; ok {
				continue
			}
			q.Push(utils.Pair[Point, string]{A: neigh, B: newChar + path})
		}
	}
	return visited
}

func sequentialBotBfs(charmap [][]string) int {
	botStarts := []Point{}
	botEnds := []Point{}
	for r := range charmap {
		for c := range charmap[r] {
			if charmap[r][c] == "@" {
				botStarts = append(botStarts, Point{x: c, y: r})
			}
			if charmap[r][c] == "S" {
				botEnds = append(botEnds, Point{x: c, y: r})
			}
		}
	}
	total := 0
	for idx, start := range botStarts {
		end := botEnds[idx]
		total += len(singleBotBfs(charmap, start, end)[end])
	}
	return total
}

func getChoice(charMap [][]string, points []Point, dir Point) ([]Point, bool) {
	allBlocked := true
	neighs := make([]Point, len(points))
	for idx, point := range points {
		if checkBlocked(charMap, point, dir) {
			neighs[idx] = point
			continue
		}
		neighs[idx] = add(point, dir)
		allBlocked = false
	}
	if allBlocked {
		return []Point{}, false
	}
	return neighs, true
}

type QVal struct {
	score     int
	locations []Point
}

func calcMinSteps(points []Point, endPaths []map[Point]string) int {
	maxU := 0
	maxR := 0
	maxD := 0
	maxL := 0
	for idx := range len(points) {
		if pathFromEnd, ok := endPaths[idx][points[idx]]; ok {
			freqs := utils.Freqs([]byte(pathFromEnd))
			maxU = max(maxU, int(freqs['D']))
			maxR = max(maxR, int(freqs['L']))
			maxD = max(maxD, int(freqs['U']))
			maxL = max(maxL, int(freqs['R']))
		}
	}
	return maxU + maxR + maxD + maxL
}

func calcMinSteps0(points []Point, endPaths []map[Point]string) int {
	m := 0
	for idx := range len(points) {
		pathFromEnd, ok := endPaths[idx][points[idx]]
		if !ok {
			panic("problems")
		}
		m += len(pathFromEnd)
	}
	return m
}

func popDict(q map[string]QVal, hDist map[string]int) (map[string]QVal, string, QVal) {
	if len(q) == 0 {
		panic("empty q")
	}
	minElem := ""
	minScore := math.MaxInt
	for elem := range q {
		if hDist[elem] < minScore {
			minElem = elem
			minScore = hDist[elem]
		}
	}
	minVal := q[minElem]
	delete(q, minElem)
	return q, minElem, minVal
}

func multiBotAStar(charMap [][]string, starts []Point, ends []Point, heuristic []map[Point]string) int {
	q := utils.MakeFibHeap[string, int]()
	serializedStarts := fmt.Sprint(starts)
	q.Push(fmt.Sprint(starts), calcMinSteps(starts, heuristic))
	serializationMap := map[string][]Point{}
	serializationMap[serializedStarts] = starts
	dist := map[string]int{serializedStarts: 0}
	endsSerialized := fmt.Sprint(ends)
	for !q.IsEmpty() {
		serialized, _ := q.Pop()
		steps := dist[serialized]
		currents := serializationMap[serialized]
		if serialized == endsSerialized {
			return steps
		}
		allChoices := [][]Point{}
		for _, dir := range getDirs() {
			if neighs, ok := getChoice(charMap, currents, dir); ok {
				allChoices = append(allChoices, neighs)
			}
		}
		for _, neighs := range allChoices {
			neighsSerialized := fmt.Sprint(neighs)
			if neighsSerialized == serialized {
				continue
			}
			serializationMap[neighsSerialized] = neighs
			neigh_steps := steps + 1
			if oldDist, ok := dist[neighsSerialized]; ok && oldDist <= neigh_steps {
				continue
			}
			dist[neighsSerialized] = neigh_steps
			neighScore := calcMinSteps(neighs, heuristic)
			q.Push(neighsSerialized, neigh_steps+neighScore)
		}
	}
	return -1
}

func parallelBotBfs(charmap [][]string) int {
	botStarts := []Point{}
	botEnds := []Point{}

	for r := range charmap {
		for c := range charmap[r] {
			if charmap[r][c] == "@" {
				botStarts = append(botStarts, Point{x: c, y: r})
			}
			if charmap[r][c] == "S" {
				botEnds = append(botEnds, Point{x: c, y: r})
			}
		}
	}
	precompute := make([]map[Point]string, len(botStarts))
	for idx, end := range botEnds {
		precompute[idx] = singleBotBfs(charmap, end, Point{-1, -1})

	}
	return multiBotAStar(charmap, botStarts, botEnds, precompute)
}

func solveA(input []string) string {
	total := 1
	for _, charMap := range parseMaps(input) {
		total *= sequentialBotBfs(charMap)
	}
	return strconv.Itoa(total)
}

func solveB(input []string) string {
	total := 1
	for _, charMap := range parseMaps(input) {
		subTotal := parallelBotBfs(charMap)
		total *= subTotal
	}
	return strconv.Itoa(total)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "10", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
