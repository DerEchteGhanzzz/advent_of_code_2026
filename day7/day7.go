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
			// fmt.Println("Loop", end)
		}
		return visited[end]
	}
	visited[end] = utils.Pair[bool, Point]{A: false, B: Point{0, 0}}
	for _, triple := range pointMap[end] {
		params := []Point{}
		// fmt.Println(end, "try", triple)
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

func solveA(input []string) string {
	pointsMap := parseInstructions(input)
	location := traverse(pointsMap, "SHOVEL", make(map[string]utils.Pair[bool, Point], 0)).B
	return strconv.FormatInt(location.x, 10) + "," + strconv.FormatInt(location.y, 10)
}

func sortFuncs(funcMap map[string][]Triple) {
	for l := range funcMap {
		fmt.Println(funcMap[l])
		slices.SortFunc(funcMap[l], func(t1 Triple, t2 Triple) int {
			if len(t1.input) == len(t2.input) {
				return -1
			}
			return len(t1.input) - len(t2.input)
		})
	}
}

func updateState(known map[string]Point, points map[Point][]string, added ...utils.Pair[Point, string]) {
	for _, pair := range added {
		point := pair.A
		location := pair.B
		points[point] = append(points[point], location)
		for _, synonym := range points[point] {
			known[synonym] = point
		}
	}
}

func resolveKnownFunc(function Triple, location string) utils.Pair[Point, string] {
	point := function.operation()
	return utils.Pair[Point, string]{A: point, B: location}
}

func resolveDistanceFunc(function Triple, location string, point Point) utils.Pair[Point, string] {
	return utils.Pair[Point, string]{A: function.operation(point), B: location}
}

func resolveBetweenWithRelation(unknownLocation1 string, betweenFunc Triple, unknownLocation2 string, unknownsRelation Triple, knownLocation string, knownPoint Point) []utils.Pair[Point, string] {

	nextPoint1 := Point{0, 0}
	nextPoint2 := Point{0, 0}
	// U2 ----> U1
	// U2 ----- U1 ----- K (x,y)
	//          =
	//          U1 <---- K (x,y)
	// U2 <------------- K (x,y)
	if betweenFunc.d == "between" {
		vec := unknownsRelation.operation(Point{0, 0})
		nextPoint1 = add(knownPoint, inv(vec))
		nextPoint2 = add(knownPoint, double(inv(vec)))
	}
	// U1 ----> U2
	// U1 ----- U2 ----- K (x,y)
	//          =
	// U1       U2 <---- K (x,y)
	// U1 <------------- K (x,y)
	if betweenFunc.d == "extends" && betweenFunc.input[1] == knownLocation {
		vec := unknownsRelation.operation(Point{0, 0})
		nextPoint2 = add(knownPoint, inv(vec))
		nextPoint1 = add(knownPoint, double(inv(vec)))
	}
	// U1 ----- K  ----- U2
	// U1 -------------> U2
	//          =
	// U1 <---- K
	//          K  ----> U2
	if betweenFunc.d == "extends" && betweenFunc.input[0] == knownLocation {
		vec := unknownsRelation.operation(Point{0, 0})
		nextPoint1 = add(knownPoint, half(inv(vec)))
		nextPoint2 = add(knownPoint, half(vec))
	}
	return []utils.Pair[Point, string]{{A: nextPoint1, B: unknownLocation1}, {A: nextPoint2, B: unknownLocation2}}
}

func resovleBetweenFunc(betweenFunc Triple, knownLocation1 string, knownPoint1 Point, knownLocation2 string, knownPoint2 Point, unknownLocation string) utils.Pair[Point, string] {
	nextPoint := Point{0, 0}
	// K1 ----- U ----- K2
	// K1 <------------ K2
	//          =
	//          U <---- K2
	if betweenFunc.d == "between" {
		vec := diff(knownPoint2, knownPoint1)
		nextPoint = add(knownPoint1, half(vec))
	}
	// U ----- K2 ----- K1
	// U ----- K2 <---- K1
	//         =
	// U <---- K2
	if betweenFunc.d == "extends" && betweenFunc.input[0] == knownLocation2 {
		vec := diff(knownPoint1, knownPoint2)
		nextPoint = add(knownPoint2, vec)
	}
	// U ----- K1 ----- K2
	// U ----- K1 <---- K2
	//         =
	// U <---- K1
	if betweenFunc.d == "extends" && betweenFunc.input[0] == knownLocation1 {
		vec := diff(knownPoint1, knownPoint2)
		nextPoint = add(knownPoint1, vec)
	}
	return utils.Pair[Point, string]{A: nextPoint, B: unknownLocation}
}

func findBetweenChain(funcMap map[string][]Triple, knownLocation string, betweenFunc Triple) {

	foundBetweens := make(map[string]Triple)
	foundBetweens[knownLocation] = betweenFunc
	q := utils.MakeQ[string]()
	q.Push(knownLocation)
	for q.Len() > 0 {
		current := q.Pop()
		for _, function := range funcMap[current] {

			if len(function.input) == 2 {
				vars := function.input[:]
				slices.Sort(vars)
			}
		}
	}
}

func search(funcMap map[string][]Triple) map[string]Point {
	points := make(map[Point][]string, 0)
	known := make(map[string]Point, 0)
	done := false
	for !done {
		done = true
		for location := range funcMap {
			_, ok := known[location]
			if ok {
				continue
			}
			for _, function := range funcMap[location] {
				args := function.input
				if len(args) == 0 {
					added := resolveKnownFunc(function, location)
					updateState(known, points, added)
					done = false
					continue
				}
				if len(args) == 1 {
					knownPoint, ok := known[args[0]]
					if !ok {
						continue
					}
					added := resolveDistanceFunc(function, location, knownPoint)
					updateState(known, points, added)
					done = false
				}
				if len(args) == 2 {
					knownPoint1, ok1 := known[args[0]]
					knownPoint2, ok2 := known[args[1]]
					if ok1 && ok2 {
						added := resovleBetweenFunc(function, args[0], knownPoint1, args[1], knownPoint2, location)
						updateState(known, points, added)
						done = false
						continue
					}
					if !(ok1 || ok2) {
						continue
					}
					knownLocation := ""
					unknownLocation := ""
					knownPoint := Point{0, 0}
					if ok1 {
						knownLocation = args[0]
						unknownLocation = args[1]
						knownPoint = knownPoint1
					} else {
						knownLocation = args[1]
						unknownLocation = args[0]
						knownPoint = knownPoint2
					}
					for _, unknownsRelation := range funcMap[location] {
						if len(unknownsRelation.input) == 1 && unknownsRelation.input[0] == unknownLocation {
							added := resolveBetweenWithRelation(location, function, unknownLocation, unknownsRelation, knownLocation, knownPoint)
							updateState(known, points, added...)
						}
					}
					for _, unknownsRelation := range funcMap[unknownLocation] {
						if len(unknownsRelation.input) == 2 && slices.Contains(unknownsRelation.input, location) && !slices.Contains(unknownsRelation.input, knownLocation) {
							// fmt.Println("FRST")
							if len(utils.Filter(unknownsRelation.input, func(l string) bool { _, ok := known[l]; return ok })) > 0 {
								// fmt.Println("HERE")

							}
							// added := resolveBetweenWithRelation(location, function, unknownsRelation, knownLocation, knownPoint)
							// updateState(known, points, added...)
						}
					}
				}
			}
		}
	}
	// for p := range points {
	// 	if len(points[p]) > 1 {
	// 		fmt.Println("\n", p, points[p])
	// 		for _, l := range points[p] {
	// 			fmt.Println(l, known[l])
	// 		}
	// 	}
	// }
	return known
}

func bfsTest(funcMap map[string][]Triple, start string) {
	prevMap := make(map[string]string)
	q := utils.MakeQ[string]()
	q.Push(start + ",+")
	for q.Len() > 0 {
		new := q.Pop()
		current := strings.Split(new, ",")[0]
		if _, ok := prevMap[current]; ok {
			continue
		}
		prev := strings.Split(new, ",")[1]
		prevMap[current] = prev
		for _, f := range funcMap[current] {
			for _, i := range f.input {
				q.Push(i + "," + current)
			}
		}
	}
}

func solveB(input []string) string {
	funcMap := parseInstructions(input)
	known := search(funcMap)
	a, ok := known["X"]
	if !ok {
		return "none"
	}
	return fmt.Sprint(a.x, ",", a.y)
	// toPoints(funcMap)
	// fmt.Println("DT", funcMap["DT"])
	// fmt.Println("PTSCQP", funcMap["PTSCQP"])
	// fmt.Println("BB", funcMap["BB"])
	// fmt.Println("SDGDFD", funcMap["SDGDFD"])
	// funcMap = removeDuplicates(funcMap)
	// fmt.Println("here")
	// funcMap = extendWithFromFuncs(funcMap)
	// fmt.Println("here 2")
	// funcMap = removeDuplicates(funcMap)
	// fmt.Println("DT", funcMap["DT"])
	// fmt.Println("PTSCQP", funcMap["PTSCQP"])
	// fmt.Println("BB", funcMap["BB"])
	// fmt.Println("SDGDFD", funcMap["SDGDFD"])
	// for i := range funcMap["X"] {
	// 	r := ""
	// 	if len(funcMap["X"][i].input) == 0 {
	// 		r = fmt.Sprint("X at ", funcMap["X"][i].operation())
	// 	}
	// 	if len(funcMap["X"][i].input) == 1 {
	// 		r = fmt.Sprint("X ", funcMap["X"][i].operation(Point{0, 0}), " from ", funcMap["X"][i].input[0])
	// 	}
	// 	if len(funcMap["X"][i].input) == 2 {
	// 		r = fmt.Sprint("X between ", funcMap["X"][i].input[0], " ", funcMap["X"][i].input[1])
	// 	}
	// 	fmt.Printf("%s\n", r)
	// }

	// res := traverse(funcMap, "X", make(map[string]utils.Pair[bool, Point], 0))
	// if !res.A {
	// 	return "none"
	// }
	// location := res.B
	// return strconv.FormatInt(location.x, 10) + "," + strconv.FormatInt(location.y, 10)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "7", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
