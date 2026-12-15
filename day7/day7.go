package day7

import (
	"aoc2026/utils"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Point struct {
	x int64
	y int64
}

// a + bi
type C struct {
	a float64
	b float64
}

type Triple struct {
	input     []string
	operation func(...Point) Point
	d         string
}

func between(p1 Point, p2 Point) Point {
	return Point{x: (p1.x + p2.x) / 2, y: (p1.y + p2.y) / 2}
}

func extends(p1 Point, p2 Point) Point {
	return Point{x: 2*p1.x - p2.x, y: 2*p1.y - p2.y}
}

func add(p1 Point, p2 Point) Point {
	return Point{x: p1.x + p2.x, y: p1.y + p2.y}
}

func sub(c1 C, c2 C) C {
	return C{c1.a - c2.a, c1.b - c2.b}
}

func scale(c C, scalar float64) C {
	return C{c.a * scalar, c.b * scalar}
}

func parseCoord(c string) Point {
	split := strings.Split(c, ",")
	x := utils.ParseInt(split[0])
	y := utils.ParseInt(split[1])
	return Point{x: x, y: y}
}

func parseInstructions(input []string) map[string][]Triple {
	functionMap := make(map[string][]Triple)

	for _, line := range input {
		if strings.Contains(line, " is at ") {
			split := strings.Split(line, " is at ")
			p := parseCoord(split[1])
			if _, ok := functionMap[split[0]]; !ok {
				functionMap[split[0]] = make([]Triple, 0)
			}
			functionMap[split[0]] = append(functionMap[split[0]], Triple{input: []string{}, operation: func(_ ...Point) Point { return p }, d: fmt.Sprint("at ", p.x, p.y)})
		}
		if strings.Contains(line, " is between ") {
			split := strings.Split(line, " is between ")
			place := split[0]
			if _, ok := functionMap[place]; !ok {
				functionMap[place] = make([]Triple, 0)
			}
			others := strings.Split(split[1], " and ")
			if _, ok := functionMap[others[0]]; !ok {
				functionMap[others[0]] = make([]Triple, 0)
			}
			if _, ok := functionMap[others[1]]; !ok {
				functionMap[others[1]] = make([]Triple, 0)
			}
			slices.Sort(others)
			functionMap[place] = append(functionMap[place], Triple{input: others, operation: func(points ...Point) Point { return between(points[0], points[1]) }, d: "between"})
			functionMap[others[0]] = append(functionMap[others[0]], Triple{input: []string{place, others[1]}, operation: func(points ...Point) Point { return extends(points[0], points[1]) }, d: "extends"})
			functionMap[others[1]] = append(functionMap[others[1]], Triple{input: []string{place, others[0]}, operation: func(points ...Point) Point { return extends(points[0], points[1]) }, d: "extends"})
		}
		if strings.Contains(line, " from ") {
			split := strings.Split(line, " from ")
			split1 := strings.Split(split[0], " is ")
			place := split1[0]
			coord := strings.ReplaceAll(split1[1], "+", "")
			p := parseCoord(coord)
			other := split[1]
			if _, ok := functionMap[place]; !ok {
				functionMap[place] = make([]Triple, 0)
			}
			if _, ok := functionMap[other]; !ok {
				functionMap[other] = make([]Triple, 0)
			}
			functionMap[other] = append(functionMap[other], Triple{input: []string{place}, operation: func(points ...Point) Point { return add(points[0], Point{x: -p.x, y: -p.y}) }, d: fmt.Sprint("diff ", Point{x: -p.x, y: -p.y})})
			functionMap[place] = append(functionMap[place], Triple{input: []string{other}, operation: func(points ...Point) Point { return add(points[0], p) }, d: fmt.Sprint(" diff ", p)})
		}
	}
	return functionMap
}

func traverse(pointMap map[string][]Triple, end string, visited map[string]utils.Pair[bool, Point]) utils.Pair[bool, Point] {
	if _, ok := visited[end]; ok {
		if !visited[end].A {
		}
		return visited[end]
	}
	visited[end] = utils.Pair[bool, Point]{A: false, B: Point{0, 0}}
	for _, triple := range pointMap[end] {
		params := []Point{}
		if len(triple.input) == 1 {
			p1 := traverse(pointMap, triple.input[0], visited)
			if !p1.A {
				continue
			}
			params = append(params, p1.B)
		}
		if len(triple.input) == 2 {
			p1 := traverse(pointMap, triple.input[0], visited)
			if !p1.A {
				continue
			}
			p2 := traverse(pointMap, triple.input[1], visited)
			if !p2.A {
				continue
			}
			params = append(params, p1.B, p2.B)
		}
		res := triple.operation(params...)
		visited[end] = utils.Pair[bool, Point]{A: true, B: res}
		return utils.Pair[bool, Point]{A: true, B: res}
	}
	return utils.Pair[bool, Point]{A: false, B: Point{0, 0}}
}

func getIdxOrAddVar(matrix [][]C, variables map[string]int, name string) int {
	if idx, ok := variables[name]; ok {
		return idx
	}
	newIdx := len(variables)
	variables[name] = newIdx
	for r := range matrix {
		row := matrix[r]
		row = append(row, C{0, 0})
		matrix[r] = row
	}
	return newIdx
}

func getVar(matrix [][]C, rhs []C, variables map[string]int, v string) C {
	varCol := variables[v]
	bestDefinedRow := len(matrix)
	bestVarCount := len(matrix)
	for r := range matrix {
		if matrix[r][varCol].a == 0 {
			continue
		}
		varCount := 0
		for c := range matrix[r] {
			if matrix[r][c].a == 0 {
				continue
			}
			varCount++
		}
		if varCount < bestVarCount {
			bestDefinedRow = r
			bestVarCount = varCount
		}
	}
	return rhs[bestDefinedRow]
}

func buildMatrix(input []string) ([][]C, []C, map[string]int) {
	matrix := [][]C{}
	rhs := []C{}
	variables := map[string]int{}

	betweenCoords := utils.Filter(input, func(s string) bool { return strings.Contains(s, "between") })
	relativeCoords := utils.Filter(input, func(s string) bool { return strings.Contains(s, "from") })
	definedCoords := utils.Filter(input, func(s string) bool { return strings.Contains(s, "is at") })

	for _, line := range betweenCoords {
		split := strings.Split(line, " is between ")
		place := split[0]
		others := strings.Split(split[1], " and ")
		slices.Sort(others)
		idx1 := getIdxOrAddVar(matrix, variables, place)
		idx2 := getIdxOrAddVar(matrix, variables, others[0])
		idx3 := getIdxOrAddVar(matrix, variables, others[1])
		for range 3 {
			equation := make([]C, len(variables))
			equation[idx1] = C{-2, -2}
			equation[idx2] = C{1, 1}
			equation[idx3] = C{1, 1}
			rhs = append(rhs, C{0, 0})
			matrix = append(matrix, equation)
		}
	}

	for _, line := range relativeCoords {
		split := strings.Split(line, " from ")
		split1 := strings.Split(split[0], " is ")
		place := split1[0]
		coords := split1[1]
		other := split[1]
		cX, err := strconv.Atoi(strings.Split(coords, ",")[0])
		if err != nil {
			panic(err)
		}
		cY, err := strconv.Atoi(strings.Split(coords, ",")[1])
		if err != nil {
			panic(err)
		}
		idx1 := getIdxOrAddVar(matrix, variables, place)
		idx2 := getIdxOrAddVar(matrix, variables, other)
		for range 2 {
			equation := make([]C, len(variables))
			equation[idx1] = C{1, 1}
			equation[idx2] = C{-1, -1}
			rhs = append(rhs, C{float64(cX), float64(cY)})
			matrix = append(matrix, equation)
		}
	}

	for _, line := range definedCoords {
		split := strings.Split(line, " is at ")
		v := split[0]
		coords := split[1]
		cX, err := strconv.Atoi(strings.Split(coords, ",")[0])
		if err != nil {
			panic(err)
		}
		cY, err := strconv.Atoi(strings.Split(coords, ",")[1])
		if err != nil {
			panic(err)
		}
		idx := getIdxOrAddVar(matrix, variables, v)
		equation := make([]C, len(variables))
		equation[idx] = C{1, 1}
		rhs = append(rhs, C{float64(cX), float64(cY)})
		matrix = append(matrix, equation)
	}

	return matrix, rhs, variables
}

// row1, row2 = row2, row1
func swapRows(matrix [][]C, rhs []C, row1 int, row2 int) {
	tmp := matrix[row1]
	matrix[row1] = matrix[row2]
	matrix[row2] = tmp

	tmpRhs := rhs[row1]
	rhs[row1] = rhs[row2]
	rhs[row2] = tmpRhs
}

// row1 * scalar
func multiplyRow(matrix [][]C, rhs []C, row int, scalar float64) {
	for c := range len(matrix[row]) {
		matrix[row][c] = scale(matrix[row][c], scalar)
	}
	rhs[row] = scale(rhs[row], scalar)
}

// row1 - scalar * row2
func subMulRows(matrix [][]C, rhs []C, row1 int, row2 int, scalar float64) {
	for c := range len(matrix[row1]) {
		matrix[row1][c] = sub(matrix[row1][c], scale(matrix[row2][c], scalar))
	}
	rhs[row1] = sub(rhs[row1], scale(rhs[row2], scalar))
}

func forwardSubstitution(matrix [][]C, rhs []C) {
	width := len(matrix[0])
	height := len(matrix)
	for pivot := range width {
		for row2 := pivot; row2 < height; row2++ {
			if matrix[row2][pivot].a == 0 {
				continue
			}
			multiplyRow(matrix, rhs, row2, 1/matrix[row2][pivot].a)
			for row1 := row2 + 1; row1 < height; row1++ {
				if matrix[row1][pivot].a == 0 {
					continue
				}
				factor := matrix[row1][pivot].a / matrix[row2][pivot].a
				subMulRows(matrix, rhs, row1, row2, factor)
			}
			swapRows(matrix, rhs, pivot, row2)
			break
		}
	}
}

func backElimination(matrix [][]C, rhs []C) {
	width := len(matrix[0])
	height := len(matrix)
	for pivot := width - 1; pivot >= 0; pivot-- {
		for row := height - 1; row >= 0; row-- {
			pivotVal := matrix[row][pivot]
			if pivotVal.a == 0 {
				continue
			}
			normalizationFactor := 1 / pivotVal.a
			multiplyRow(matrix, rhs, row, normalizationFactor)
			for otherRow := range row {
				if matrix[otherRow][pivot].a == 0 {
					continue
				}
				factor := matrix[otherRow][pivot].a / pivotVal.a
				subMulRows(matrix, rhs, otherRow, row, factor)
			}
			break
		}
	}
}

type MField struct {
	c string
	v float64
}

func solveA(input []string) string {
	pointsMap := parseInstructions(input)
	location := traverse(pointsMap, "SHOVEL", make(map[string]utils.Pair[bool, Point], 0)).B
	return strconv.FormatInt(location.x, 10) + "," + strconv.FormatInt(location.y, 10)
}

func solveB(input []string) string {
	// gaussian elimination
	matrix, rhs, variables := buildMatrix(input)
	// bring into row echelon form
	forwardSubstitution(matrix, rhs)
	// solve variables
	backElimination(matrix, rhs)
	target := getVar(matrix, rhs, variables, "X")
	return fmt.Sprint(target.a, ",", target.b)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "7", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
