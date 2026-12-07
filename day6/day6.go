package day6

import (
	"aoc2026/utils"
	"slices"
	"strconv"
	"strings"
)

func makeGraph(input []string) [][]int {
	graph := make([][]int, 0)
	for _, line := range input {
		vu := strings.Split(line, "-")
		v, _ := strconv.Atoi(vu[0])
		v -= 1
		for v >= len(graph) {
			graph = append(graph, make([]int, 0))
		}
		for _, uStr := range strings.Split(vu[1], ",") {
			u, _ := strconv.Atoi(uStr)
			u -= 1
			for u >= len(graph) {
				graph = append(graph, make([]int, 0))
			}
			if !slices.Contains(graph[v], u) {
				graph[v] = append(graph[v], u)
			}
			if !slices.Contains(graph[u], v) {
				graph[u] = append(graph[u], v)
			}
		}
	}
	return graph
}

func bfs(graph [][]int, start int) []int {
	q := utils.MakeQ[utils.Pair[int, int]]()
	q.Push(utils.Pair[int, int]{A: start, B: 0})
	dist := make([]int, len(graph))
	for i := range dist {
		dist[i] = -1
	}
	for q.Len() > 0 {
		current := q.Pop()
		if dist[current.A] != -1 {
			continue
		}
		dist[current.A] = current.B
		for _, n := range graph[current.A] {
			if dist[n] != -1 {
				continue
			}
			q.Push(utils.Pair[int, int]{A: n, B: current.B + 1})
		}
	}
	return dist
}

func findCorners(graph [][]int) []int {
	corners := make([]int, 0)
	// A--B
	// |  |
	// D--C
	abcdCorners := make([]int, 4)
	for idx, neighs := range graph {
		if len(neighs) != 2 {
			continue
		}
		corners = append(corners, idx)
	}
	a := corners[0]
	abcdCorners[0] = a
	corners = utils.Filter(corners, func(corner int) bool { return corner != a })
	d := -1
	m := -1
	ssbfsA := bfs(graph, a)
	for light, x := range ssbfsA {
		if x > m {
			m = x
			d = light
		}
	}
	abcdCorners[3] = d
	corners = utils.Filter(corners, func(corner int) bool { return corner != d })
	abcdCorners[1] = corners[0]
	abcdCorners[2] = corners[1]
	return abcdCorners
}

func getCoords(offsetX int, offsetY int, distA int, distB int, width int) utils.Pair[int, int] {
	y := (distA + distB - width + 1) / 2
	x := distA - y
	return utils.Pair[int, int]{A: x + offsetX, B: y + offsetY}
}

func findOffsets(corners []int, cornerDists [][]int, anchor1 utils.Pair[int, int], anchor2 utils.Pair[int, int], anchor3 utils.Pair[int, int], width int) []int {
	for idx1 := range corners {
		for idx2, corner2 := range corners {
			if idx2 == idx1 {
				continue
			}
			if cornerDists[idx1][corner2] > width {
				continue
			}
			distA := cornerDists[idx1][0]
			distB := cornerDists[idx2][0]

			// The light with ID 1 goes at coordinates 47,30.
			// The light with ID 2 goes at coordinates 29,59.
			// The light with ID 3 goes at coordinates 56,35.

			coords1 := getCoords(0, 0, distA, distB, width)
			offsetX := anchor1.A - coords1.A
			offsetY := anchor1.B - coords1.B

			coords2 := getCoords(offsetX, offsetY, cornerDists[idx1][1], cornerDists[idx2][1], width)
			coords3 := getCoords(offsetX, offsetY, cornerDists[idx1][2], cornerDists[idx2][2], width)
			if coords2.A != anchor2.A || coords2.B != anchor2.B || coords3.A != anchor3.A || coords3.B != anchor3.B {
				continue
			}
			return []int{offsetX, offsetY, idx1, idx2}
		}
	}
	panic("No offset found")
}

func findLight(distsA []int, distsB []int, distA int, distB int) int {

	possibleSquaresA := make([]int, 0)
	for idx, dist := range distsA {
		if dist == distA {
			possibleSquaresA = append(possibleSquaresA, idx)
		}
	}

	possibleSquaresB := make([]int, 0)
	for idx, dist := range distsB {
		if dist != distB {
			continue
		}
		possibleSquaresB = append(possibleSquaresB, idx)
	}
	finalLight := -1
	counter := 0
	for _, light := range possibleSquaresA {
		if slices.Contains(possibleSquaresB, light) {
			counter += 1
			finalLight = light
		}
	}

	if finalLight != -1 && counter == 1 {
		return finalLight
	}
	panic("error with finding lights")
}

func solveA(input []string) string {
	graph := makeGraph(input)
	corners := findCorners(graph)

	cornerDists := make([][]int, 4)
	for i, corner := range corners {
		cornerDists[i] = bfs(graph, corner)
	}
	gridWidth := cornerDists[0][corners[1]] + 1
	middleX := (gridWidth - 1) / 2
	middleY := (gridWidth - 1) / 2
	return strconv.Itoa(findLight(cornerDists[0], cornerDists[1], middleX+middleY, gridWidth-1-middleX+middleY) + 1)
}

func solveB(input []string) string {
	graph := makeGraph(input)
	corners := findCorners(graph)
	cornerDists := make([][]int, 4)
	for i, corner := range corners {
		cornerDists[i] = bfs(graph, corner)
	}
	gridWidth := cornerDists[0][corners[1]] + 1

	anchor1 := utils.Pair[int, int]{A: 47, B: 30}
	anchor2 := utils.Pair[int, int]{A: 29, B: 59}
	anchor3 := utils.Pair[int, int]{A: 56, B: 35}
	offsets := findOffsets(corners, cornerDists, anchor1, anchor2, anchor3, gridWidth)

	offsetX := offsets[0]
	offsetY := offsets[1]

	cornerA := offsets[2]
	cornerB := offsets[3]

	target := 2025
	coords := getCoords(offsetX, offsetY, cornerDists[cornerA][target], cornerDists[cornerB][target], gridWidth)

	return strconv.Itoa(coords.A) + "," + strconv.Itoa(coords.B)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "6", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
