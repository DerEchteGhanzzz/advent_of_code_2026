package utils

import (
	"strings"
)

func ToCharMap(input []string) [][]string {
	charMap := make([][]string, len(input))
	for j, line := range input {
		charMap[j] = make([]string, len(line))
		for i, ch := range strings.Split(line, "") {
			charMap[j][i] = ch
		}
	}
	return charMap
}

func CharMapToString(charMap [][]string) string {
	var result strings.Builder
	for _, row := range charMap {
		for _, ch := range row {
			result.WriteString(ch)
		}
		result.WriteString("\n")
	}
	return result.String()
}

type Point struct {
	X int
	Y int
}

func Add(p1 Point, p2 Point) Point {
	return Point{X: p1.X + p2.X, Y: p1.Y + p2.Y}
}

func Sub(p1 Point, p2 Point) Point {
	return Point{X: p1.X - p2.X, Y: p1.Y - p2.Y}
}

func GetDirs() []Point {
	return []Point{{1, 0}, {0, 1}, {0, -1}, {-1, 0}}
}

func OutOfBounds(charMap [][]string, p Point) bool {
	return p.X < 0 || p.X >= len(charMap[0]) || p.Y >= len(charMap) || p.Y < 0
}

func CheckBlocked(charMap [][]string, point Point, direction Point, blockers string) bool {
	neigh := Add(point, direction)
	if OutOfBounds(charMap, neigh) || strings.Contains(blockers, charMap[neigh.Y][neigh.X]) {
		return true
	}
	return false
}
