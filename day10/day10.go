package day10

import (
	"aoc2026/utils"
	"fmt"
	"math"
	"slices"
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

func transpose(p Point) Point {
	return Point{p.y, p.x}
}

func neg(p Point) Point {
	return Point{-p.x, -p.y}
}

func singleBotBfs(charMap [][]string, start Point, end Point) map[Point]int {
	q := utils.MakeQ[utils.Pair[Point, int]]()
	q.Push(utils.Pair[Point, int]{A: start, B: 0})
	visited := make(map[Point]int, 0)
	for q.Len() > 0 {
		p := q.Pop()
		current := p.A
		steps := p.B
		visited[current] = steps
		if current == end {
			break
		}
		for _, dir := range getDirs() {
			if checkBlocked(charMap, current, dir) {
				continue
			}
			neigh := add(current, dir)
			if _, ok := visited[neigh]; ok {
				continue
			}
			q.Push(utils.Pair[Point, int]{A: neigh, B: steps + 1})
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
		total += singleBotBfs(charmap, start, end)[end]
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

func popDict(q map[string]int, hDist map[string]int) (string, int) {
	if len(q) == 0 {
		panic("empty q")
	}
	minElem := ""
	minScore := -1
	for elem := range q {
		if minScore == -1 {
			minElem = elem
			minScore = q[elem] + hDist[elem]
			continue
		}
		if q[elem]+hDist[elem] < minScore {
			minElem = elem
			minScore = q[elem] + hDist[elem]
		}
	}
	if minScore == -1 {
		panic("q issues")
	}
	delete(q, minElem)
	return minElem, minScore
}

func multiBotDfs(charMap [][]string, currents []Point, steps int, ends []Point, precompute []map[Point]int, cache map[string]int) int {
	serialized := fmt.Sprint(currents)
	done := true
	if foundSteps, ok := cache[serialized]; ok && foundSteps <= steps {
		return foundSteps
	}
	cache[serialized] = steps
	for idx := range currents {
		// fmt.Println(serialized, steps)
		done = done && ends[idx] == currents[idx]
	}
	if done {
		fmt.Println("end:", steps)
		cache[serialized] = steps
		return steps
	}
	serializedEnd := fmt.Sprint(ends[:len(currents)])
	best, bestFound := cache[serializedEnd]
	maxDistFromEnd := 0
	for idx := range len(currents) {
		// if lb := cache[fmt.Sprint(ends[:idx+1])]; bestFound && lb+steps >= best {
		// 	// fmt.Println("cachehit", lb, steps, best)
		// 	return lb + steps
		// }
		if distanceFromEnd, ok := precompute[idx][currents[idx]]; ok {
			maxDistFromEnd = max(maxDistFromEnd, distanceFromEnd)
		}
	}
	if maxDistFromEnd+steps >= best && bestFound {
		// fmt.Println("maxdist", maxDistFromEnd, steps, best)
		return maxDistFromEnd + steps
	}
	allChoices := [][]Point{}
	for _, dir := range getDirs() {
		if neighs, ok := getChoice(charMap, currents, dir); ok {
			allChoices = append(allChoices, neighs)
		}
	}
	slices.SortFunc(allChoices, func(a []Point, b []Point) int {
		ser1 := 0
		ser2 := 0
		for idx := range currents {
			ser1 = max(ser1, precompute[idx][a[idx]])
			ser2 = max(ser1, precompute[idx][b[idx]])
		}
		return ser2 - ser1
	})
	localBest := math.MaxInt32
	for _, neighs := range allChoices {
		neighsSerialized := fmt.Sprint(neighs)
		if neighsSerialized == serialized {
			continue
		}
		if _, ok := visited[neighsSerialized]; ok {
			return math.MaxInt32
		}
		dist := multiBotDfs(charMap, neighs, steps+1, ends, precompute, cache)
		localBest = min(localBest, dist)
	}
	return localBest
}

// func multiBotBfs(charMap [][]string, starts []Point, ends []Point, precompute []map[Point]int) int {
// 	q := make(map[string]int, 0)
// 	q[fmt.Sprint(starts)] = 0
// 	pointLookup := make(map[string][]Point)
// 	pointLookup[fmt.Sprint(starts)] = starts
// 	hDist := make(map[string]int)
// 	visited := make(map[string]int, 0)
// 	for len(q) > 0 {
// 		serialized, steps := popDict(q, hDist)
// 		visited[serialized] = steps
// 		if _, ok := pointLookup[serialized]; !ok {
// 			panic("no values")
// 		}
// 		currents := pointLookup[serialized]
// 		done := true
// 		for idx := range currents {
// 			done = done && ends[idx] == currents[idx]
// 		}
// 		if done {
// 			return steps
// 		}
// 		for _, dir := range getDirs() {
// 			for _, pair := range getChoices(charMap, currents, dir) {
// 				neighs := pair.A
// 				nextSteps := pair.B
// 				neighsSerialized := fmt.Sprint(neighs)
// 				// fmt.Println(neighs, neighsSerialized)
// 				if neighsSerialized == serialized {
// 					continue
// 				}
// 				pointLookup[neighsSerialized] = neighs
// 				if dist, ok := visited[neighsSerialized]; ok && dist < steps+nextSteps {
// 					continue
// 				}
// 				maxDistToEnd := 0
// 				for idx := range currents {
// 					maxDistToEnd = max(precompute[idx][currents[idx]], maxDistToEnd)
// 				}
// 				hDist[neighsSerialized] = steps + nextSteps + maxDistToEnd
// 				visited[neighsSerialized] = steps + nextSteps
// 				q[neighsSerialized] = steps + nextSteps
// 			}
// 		}
// 	}
// 	panic("No shelter found!")
// }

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
	precompute := make([]map[Point]int, len(botStarts))
	for idx, end := range botEnds {
		precompute[idx] = singleBotBfs(charmap, end, Point{-1, -1})
	}
	cache := map[string]int{}
	total := 0
	for numBots := 2; numBots <= len(botEnds); numBots++ {
		fmt.Println("Round", numBots)
		total = multiBotDfs(charmap, botStarts[:numBots], 0, botEnds, precompute, map[string]bool{}, cache)
	}
	return total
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
		break
	}
	return strconv.Itoa(total)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "10", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
