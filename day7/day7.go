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

func diff(p1 Point, p2 Point) Point {
	return Point{x: p1.x - p2.x, y: p1.y - p2.y}
}

func double(p1 Point) Point {
	return Point{x: p1.x * int64(2), y: p1.y * int64(2)}
}

func half(p1 Point) Point {
	return Point{x: p1.x / int64(2), y: p1.y / 2}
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

func getIdxOrAddVar(matrix [][]float64, variables map[string]int, columns map[int]string, name string) int {
	if idx, ok := variables[name]; ok {
		return idx
	}
	newIdx := len(variables)
	variables[name] = newIdx
	columns[variables[name]] = name
	for r := range matrix {
		row := matrix[r]
		row = append(row, 0)
		matrix[r] = row
	}
	return newIdx
}

func getVar(matrix [][]float64, rhs []float64, variables map[string]int, columns map[int]string, v string) ([]MField, float64) {
	varCol := variables[v]
	bestDefinedRow := len(matrix)
	bestVarCount := len(matrix)
	for r := range matrix {
		if matrix[r][varCol] == 0 {
			continue
		}
		varCount := 0
		for c := range matrix[r] {
			if matrix[r][c] == 0 {
				continue
			}
			varCount++
		}
		if varCount < bestVarCount {
			bestDefinedRow = r
			bestVarCount = varCount
		}
	}
	others := []MField{}
	for c, f := range matrix[bestDefinedRow] {
		if f == 0 {
			continue
		}
		if f != 0 {
			others = append(others, MField{columns[c], f})
		}
	}
	return others, rhs[bestDefinedRow]
}

func buildMatrix(input []string, coordinateIdx int) ([][]float64, []float64, map[string]int, map[int]string) {
	matrix := [][]float64{}
	rhs := []float64{}
	variables := map[string]int{}
	columns := map[int]string{}

	betweenCoords := utils.Filter(input, func(s string) bool { return strings.Contains(s, "between") })
	relativeCoords := utils.Filter(input, func(s string) bool { return strings.Contains(s, "from") })
	definedCoords := utils.Filter(input, func(s string) bool { return strings.Contains(s, "is at") })

	for _, line := range betweenCoords {
		split := strings.Split(line, " is between ")
		place := split[0]
		others := strings.Split(split[1], " and ")
		slices.Sort(others)
		idx1 := getIdxOrAddVar(matrix, variables, columns, place)
		idx2 := getIdxOrAddVar(matrix, variables, columns, others[0])
		idx3 := getIdxOrAddVar(matrix, variables, columns, others[1])
		for range 3 {
			equation := make([]float64, len(variables))
			equation[idx1] = -2
			equation[idx2] = 1
			equation[idx3] = 1
			rhs = append(rhs, 0)
			matrix = append(matrix, equation)
		}
	}

	for _, line := range relativeCoords {
		split := strings.Split(line, " from ")
		split1 := strings.Split(split[0], " is ")
		place := split1[0]
		coords := split1[1]
		other := split[1]
		coord, err := strconv.Atoi(strings.Split(coords, ",")[coordinateIdx])
		if err != nil {
			panic(err)
		}
		idx1 := getIdxOrAddVar(matrix, variables, columns, place)
		idx2 := getIdxOrAddVar(matrix, variables, columns, other)
		for range 2 {
			equation := make([]float64, len(variables))
			equation[idx1] = 1
			equation[idx2] = -1
			rhs = append(rhs, float64(coord))
			matrix = append(matrix, equation)
		}
	}

	for _, line := range definedCoords {
		split := strings.Split(line, " is at ")
		v := split[0]
		coords := split[1]
		coord, err := strconv.Atoi(strings.Split(coords, ",")[coordinateIdx])
		if err != nil {
			panic(err)
		}
		idx := getIdxOrAddVar(matrix, variables, columns, v)
		equation := make([]float64, len(variables))
		equation[idx] = 1
		rhs = append(rhs, float64(coord))
		matrix = append(matrix, equation)
	}

	return matrix, rhs, variables, columns
}

// row1, row2 = row2, row1
func swapRows(matrix [][]float64, rhs []float64, row1 int, row2 int) {
	tmp := matrix[row1]
	matrix[row1] = matrix[row2]
	matrix[row2] = tmp

	tmpRhs := rhs[row1]
	rhs[row1] = rhs[row2]
	rhs[row2] = tmpRhs
}

// row1 * scalar
func multiplyRow(matrix [][]float64, rhs []float64, row int, scalar float64) {
	for c := range len(matrix[row]) {
		matrix[row][c] *= scalar
	}
	rhs[row] *= scalar
}

// row1 - scalar * row2
func subMulRows(matrix [][]float64, rhs []float64, row1 int, row2 int, scalar float64) {
	for c := range len(matrix[row1]) {
		matrix[row1][c] -= scalar * matrix[row2][c]
	}
	rhs[row1] -= scalar * rhs[row2]
}

func forwardSubstitution(matrix [][]float64, rhs []float64) ([][]float64, []float64) {
	width := len(matrix[0])
	height := len(matrix)
	for pivot := range width {
		// fmt.Println(pivot)
		for row2 := pivot; row2 < height; row2++ {
			if matrix[row2][pivot] == 0 {
				continue
			}
			multiplyRow(matrix, rhs, row2, 1/matrix[row2][pivot])
			for row1 := row2 + 1; row1 < height; row1++ {
				if matrix[row1][pivot] == 0 {
					continue
				}
				factor := matrix[row1][pivot] / matrix[row2][pivot]
				subMulRows(matrix, rhs, row1, row2, factor)
			}
			swapRows(matrix, rhs, pivot, row2)
			break
		}
	}
	return matrix, rhs
}

func backsubstitution(matrix [][]float64, rhs []float64) ([][]float64, []float64) {
	width := len(matrix[0])
	height := len(matrix)
	for pivot := width - 1; pivot >= 0; pivot-- {
		for row := height - 1; row >= 0; row-- {
			leftMostVal := matrix[row][pivot]
			if leftMostVal == 0 {
				continue
			}
			normalizationFactor := 1 / leftMostVal
			multiplyRow(matrix, rhs, row, normalizationFactor)
			for otherRow := range row {
				if matrix[otherRow][pivot] == 0 {
					continue
				}
				factor := matrix[otherRow][pivot] / leftMostVal
				subMulRows(matrix, rhs, otherRow, row, factor)
			}
			break
		}
	}
	return matrix, rhs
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
	coords := []string{}
	for idx := range 2 {
		// build matrix
		matrix, rhs, variables, columns := buildMatrix(input, idx)
		// bring matrix into row echelon form
		matrix, rhs = forwardSubstitution(matrix, rhs)
		// solve variables
		matrix, rhs = backsubstitution(matrix, rhs)
		_, v := getVar(matrix, rhs, variables, columns, "X")
		coords = append(coords, fmt.Sprint(v))
	}
	return strings.Join(coords, ",")
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "7", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
