package day3

import (
	"aoc2026/utils"
	"strconv"
	"strings"
)

func getSquarePoints(treeMap [][]bool) []utils.Pair[int, int] {
	startingPoints := make([]utils.Pair[int, int], 0)
	for j := range len(treeMap) {
		for i := range len(treeMap[0]) {
			if treeMap[j][i] {
				startingPoints = append(startingPoints, utils.Pair[int, int]{A: i, B: j})
			}
		}
	}
	return startingPoints
}

func findSquares(treeMap [][]bool, diasslowDiagonal bool) int {
	startingPoints := getSquarePoints(treeMap)
	squaresFound := 0
	for i := range startingPoints {
		for j := i + 1; j < len(startingPoints); j++ {
			p1 := startingPoints[i]
			p2 := startingPoints[j]

			if p1.B != p2.B && diasslowDiagonal {
				continue
			}

			if p2.A <= p1.A {
				continue
			}

			offsetDown := p1.B - p2.B
			offsetRight := p2.A - p1.A
			if p1.B+offsetRight >= len(treeMap) || p1.B+offsetRight < 0 {
				continue
			}
			if p1.A+offsetDown < 0 || p1.A+offsetDown >= len(treeMap[0]) {
				continue
			}
			if p2.A+offsetDown < 0 || p2.A+offsetDown >= len(treeMap[0]) {
				continue
			}
			if p2.B+offsetRight >= len(treeMap) || p2.B+offsetRight < 0 {
				continue
			}
			p3 := utils.Pair[int, int]{A: p1.A + offsetDown, B: p1.B + offsetRight}
			p4 := utils.Pair[int, int]{A: p2.A + offsetDown, B: p2.B + offsetRight}

			if treeMap[p3.B][p3.A] && treeMap[p4.B][p4.A] {
				squaresFound += 1
			}
		}
	}
	return squaresFound
}

func makeTreeMap(input []string) [][]bool {
	treeMap := make([][]bool, len(input))
	for j, line := range input {
		treeMap[j] = make([]bool, len(line))
		for i, ch := range strings.Split(line, "") {
			if ch == "#" {
				treeMap[j][i] = true
			} else {
				treeMap[j][i] = false
			}
		}
	}
	return treeMap
}

func solveA(input []string) string {
	treeMap := makeTreeMap(input)
	return strconv.Itoa(findSquares(treeMap, true))
}

func solveB(input []string) string {
	treeMap := makeTreeMap(input)
	return strconv.Itoa(findSquares(treeMap, false))
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "3", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
