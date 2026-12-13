package day7

import (
	"aoc2026/utils"
	"fmt"
	"math"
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

func inv(p Point) Point {
	return Point{-p.x, -p.y}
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
func resolveSame(functionMap map[string][]Triple, l1 string, l2 string) map[string][]Triple {
	if l2 == "X" {
		l3 := l1
		l1 = "X"
		l2 = l3
	}
	if l1 == "BB" || l2 == "BB" {
		fmt.Println("same", l1, l2, functionMap[l1], functionMap[l2])
	}
	functionMap[l1] = append(functionMap[l1], functionMap[l2]...)
	delete(functionMap, l2)
	for location := range functionMap {
		for fIdx := range functionMap[location] {
			for argIdx := range functionMap[location][fIdx].input {
				if functionMap[location][fIdx].input[argIdx] == l2 {
					functionMap[location][fIdx].input[argIdx] = l1
				}
			}
		}
	}
	return functionMap
}

func remove(ss []Triple, target int) []Triple {
	i := 0
	for idx := range ss {
		if idx != target {
			ss[i] = ss[idx]
			i++
		}
	}
	return ss[:i]
}

func extendWithFromFuncs(functionMap map[string][]Triple) map[string][]Triple {
	had := make(map[string]bool, 0)
	done := false
	for !done {
		done = true
		for l1 := range functionMap {
			for _, f := range functionMap[l1] {
				if len(f.input) != 1 {
					continue
				}
				for _, arg := range f.input {
					key := l1 + " " + arg
					if _, ok := had[key]; ok {
						continue
					}
					for _, fArg := range functionMap[arg] {
						if len(fArg.input) == 1 && f.operation(fArg.operation(Point{0, 0})) != (Point{0, 0}) {
							functionMap[l1] = append(functionMap[l1], Triple{input: fArg.input[:], operation: func(points ...Point) Point { return f.operation(fArg.operation(points...)) }, d: fmt.Sprint("diff ", f.operation(fArg.operation(Point{0, 0})))})
							// if len(functionMap[arg]) == 1 {
							// 	delete(functionMap, arg)
							// }
							done = false
							had[key] = true
							// break FLoop
						}
					}
				}
			}
		}
	}
	return functionMap
}

func removeDuplicates(functionMap map[string][]Triple) map[string][]Triple {
	done := false
	for !done {
		done = true
	FuncLoop:
		for l1 := range functionMap {
			for l2 := range functionMap {
				if l1 == l2 {
					continue
				}
				for i := range functionMap[l1] {
					for j := range functionMap[l2] {
						f1 := functionMap[l1][i]
						f2 := functionMap[l2][j]
						origin := Point{0, 0}
						if len(f1.input) == len(f2.input) && len(f1.input) == 1 && f1.input[0] == f2.input[0] && f1.operation(origin) == f2.operation(origin) {
							functionMap[l2] = remove(functionMap[l2], j)
							functionMap = resolveSame(functionMap, l1, l2)
							done = false
							break FuncLoop
						}
						if len(f1.input) == len(f2.input) && len(f1.input) == 2 {
							f1IsBetween := f1.operation(Point{10, 0}, Point{0, 0}) == Point{5, 0}
							f2IsBetween := f2.operation(Point{10, 0}, Point{0, 0}) == Point{5, 0}
							if f1IsBetween != f2IsBetween {
								continue
							}
							if f1IsBetween && !(slices.Contains(f1.input, f2.input[0]) && slices.Contains(f1.input, f2.input[1])) {
								continue
							}
							if !f1IsBetween && !(f1.input[0] == f2.input[0] && f1.input[1] == f2.input[1]) {
								continue
							}
							functionMap[l2] = remove(functionMap[l2], j)
							functionMap = resolveSame(functionMap, l1, l2)
							done = false
							break FuncLoop
						}
					}
				}
			}
		}
	}
	done = true
	for !done {
		done = true
	FLoop:
		for l := range functionMap {
			for i := range functionMap[l] {
				f1 := functionMap[l][i]
				if len(f1.input) == 0 {
					functionMap[l] = []Triple{f1}
					break
				}
				if len(f1.input) == 1 {
					for j := i + 1; j < len(functionMap[l]); j++ {
						f2 := functionMap[l][j]
						if len(f2.input) == 1 && f2.operation(Point{0, 0}) == f1.operation(Point{0, 0}) {
							done = false
							functionMap[l] = remove(functionMap[l], j)
							break FLoop
						}
					}
				}

				if len(f1.input) == 2 && f1.input[0] == f1.input[1] && f1.input[0] == l {
					functionMap[l] = remove(functionMap[l], i)
					done = false
					break FLoop
				}
			}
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

func buildMatrix(input []string, coordinateIdx int) ([][]float64, []float64, map[string]int) {
	matrix := [][]float64{}
	rhs := []float64{}
	variablesCount := 0
	variables := map[string]int{}

	for _, line := range input {
		equation := make([]float64, variablesCount)
		if strings.Contains(line, " is at ") {
			split := strings.Split(line, " is at ")
			v := split[0]
			coords := split[1]
			coord, err := strconv.Atoi(strings.Split(coords, ",")[coordinateIdx])
			if err != nil {
				panic(err)
			}
			idx, ok := variables[v]
			if !ok {
				idx = variablesCount
				variables[v] = idx
				variablesCount += 1
				equation = append(equation, 0)
			}
			equation[idx] = 1
			rhs = append(rhs, float64(coord))
		}
		if strings.Contains(line, " from ") {
			split := strings.Split(line, " from ")
			split1 := strings.Split(split[0], " is ")
			place := split1[0]
			coords := split1[1]
			other := split[1]
			coord, err := strconv.Atoi(strings.Split(coords, ",")[coordinateIdx])
			if err != nil {
				panic(err)
			}
			idx1, ok1 := variables[place]
			idx2, ok2 := variables[other]
			if !ok1 {
				idx1 = variablesCount
				variables[place] = idx1
				variablesCount += 1
				equation = append(equation, 0)
			}
			if !ok2 {
				idx2 = variablesCount
				variables[other] = idx2
				variablesCount += 1
				equation = append(equation, 0)
			}
			equation[idx1] = 1
			equation[idx2] = -1
			rhs = append(rhs, float64(coord))
		}
		if strings.Contains(line, " is between ") {
			split := strings.Split(line, " is between ")
			place := split[0]
			others := strings.Split(split[1], " and ")
			slices.Sort(others)
			idx1, ok1 := variables[place]
			idx2, ok2 := variables[others[0]]
			idx3, ok3 := variables[others[1]]
			if !ok1 {
				idx1 = variablesCount
				variables[place] = idx1
				variablesCount += 1
				equation = append(equation, 0)
			}
			if !ok2 {
				idx2 = variablesCount
				variables[others[0]] = idx2
				variablesCount += 1
				equation = append(equation, 0)
			}
			if !ok3 {
				idx3 = variablesCount
				variables[others[1]] = idx3
				variablesCount += 1
				equation = append(equation, 0)
			}
			equation[idx1] = -2
			equation[idx2] = 1
			equation[idx3] = 1
			rhs = append(rhs, 0)
		}
		matrix = append(matrix, equation)
	}
	for idx := range matrix {
		for len(matrix[idx]) < len(variables) {
			matrix[idx] = append(matrix[idx], 0)
		}
	}
	return matrix, rhs, variables
}

func gcd(a int, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return int(math.Abs(float64(a)))
}

func lcm(a int, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	return (int(math.Abs(float64(a))) / gcd(a, b)) * int(math.Abs(float64(b)))
}

func sweep_down(matrix [][]float64, rhs []float64) ([][]float64, []float64) {
	width := len(matrix[0])
	height := len(matrix)
	for pivot := range width {
		fmt.Println(pivot)
		highestRow := -1
		for r := pivot; r < height; r++ {
			other := matrix[r][pivot]
			if other == 0 {
				continue
			}
			if highestRow == -1 {
				highestRow = r
				factor := matrix[r][pivot]
				for c := pivot; c < width; c++ {
					matrix[r][c] /= factor
				}
				tmp := matrix[pivot]
				matrix[pivot] = matrix[highestRow]
				matrix[highestRow] = tmp
				highestRow = pivot
				continue
			}
			top := matrix[highestRow][pivot]
			factor := other / top
			fmt.Println(other, top, factor)
			for c := pivot; c < width; c++ {
				matrix[r][c] -= matrix[highestRow][c] * factor
			}
			rhs[r] -= rhs[highestRow] * factor
		}
		for i := range matrix {
			fmt.Println(matrix[i], rhs[i])
		}
	}
	return matrix, rhs
}

func removeRows(matrix [][]float64, rhs []float64, rowsToRemove []int) ([][]float64, []float64) {
	newMatrix := make([][]float64, 0)
	newRhs := make([]float64, 0)
	slices.Sort(rowsToRemove)
	removeIdx := 0
	for r := range matrix {
		if r == rowsToRemove[removeIdx] {
			removeIdx += 1
			continue
		}
		newMatrix = append(newMatrix, matrix[r])
		newRhs = append(newRhs, rhs[r])
	}
	return newMatrix, newRhs
}

func removeCols(matrix [][]float64, colsToRemove []int) [][]float64 {
	newMatrix := make([][]float64, 0)
	slices.Sort(colsToRemove)
	removeIdx := 0
	for r := range matrix {
		row := matrix[r]
		newRow := []float64{}
		for c := range row {
			if c == colsToRemove[removeIdx] {
				removeIdx += 1
				continue
			}
			newRow = append(newRow, row[r])
		}

		newMatrix = append(newMatrix, matrix[r])
	}
	return newMatrix
}

func splitMatrices(matrix [][]float64, rhs []float64) ([][]float64, []float64) {
	dependencies := map[utils.Point]float64{}
	q := utils.MakeQ[utils.Point]()
	q.Push(utils.Point{X: 0, Y: 0})
	for q.Len() > 0 {
		current := q.Pop()
		r := current.X
		c := current.Y
		if _, ok := dependencies[current]; ok {
			continue
		}
		for col := range matrix[r] {
			if matrix[r][col] == 0 {
				continue
			}
			dependencies[utils.Point{X: current.X, Y: col}] = matrix[r][col]
		}
		for row := range matrix {
			if matrix[r][row] == 0 {
				continue
			}
			dependencies[utils.Point{X: row, Y: current.Y}] = matrix[row][c]
		}
	}
	subMatrix := [][]float64{}
	subRhs := []float64{}
	for p := range dependencies {
		row := p.X
		col := p.Y
		for len(subMatrix) < row {
			subRhs = append(subRhs, 0)
			subMatrix = append(subMatrix, []float64{})
		}
		for r := range subMatrix {
			c := subMatrix[r]
			for len(c) < col {
				c = append(c, 0)
			}
			subMatrix[r] = c
		}
		subRhs[p.X] = rhs[p.X]
		subMatrix[row][col] = dependencies[p]
	}
	return subMatrix, subRhs
}

func solveA(input []string) string {
	pointsMap := parseInstructions(input)
	location := traverse(pointsMap, "SHOVEL", make(map[string]utils.Pair[bool, Point], 0)).B
	return strconv.FormatInt(location.x, 10) + "," + strconv.FormatInt(location.y, 10)
}

func solveB(input []string) string {
	matrix, rhs, variables := buildMatrix(input, 0)
	for i := range matrix {
		fmt.Println(matrix[i], rhs[i])
	}
	matrix, rhs = sweep_down(matrix, rhs)
	fmt.Println(variables)
	for i := range matrix {
		fmt.Println(matrix[i], rhs[i])
	}
	return "none"
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "7", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
