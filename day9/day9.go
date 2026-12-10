package day9

import (
	"aoc2026/utils"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type Point struct {
	x int
	y int
}

type Damage struct {
	point       Point
	neighbours  []Point
	connections []Point
}

type Repair struct {
	point Point
	tile  string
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

func getDamages(charMap [][]string) []Point {
	damages := []Point{}
	for r := range charMap {
		for c := range charMap {
			tile := charMap[r][c]
			if tile != "." {
				continue
			}
			point := Point{x: c, y: r}
			damages = append(damages, point)
		}
	}
	return damages
}

func getWalls(dir Point) string {
	if dir == (Point{0, -1}) {
		return "#-LJ"
	}
	if dir == (Point{1, 0}) {
		return "#|LF"
	}
	if dir == (Point{0, 1}) {
		return "#-7F"
	}
	if dir == (Point{-1, 0}) {
		return "#|J7"
	}
	panic("not a direction")
}

func getConnection(dir Point) string {
	if dir == (Point{0, -1}) {
		return "|7F"
	}
	if dir == (Point{1, 0}) {
		return "-J7"
	}
	if dir == (Point{0, 1}) {
		return "|JL"
	}
	if dir == (Point{-1, 0}) {
		return "-FL"
	}
	panic("not a direction")
}

func checkBlocked(charMap [][]string, point Point, direction Point) bool {
	neigh := add(point, direction)
	if outOfBounds(charMap, neigh) || strings.Contains(getWalls(direction), charMap[neigh.y][neigh.x]) {
		return true
	}
	return false
}

func checkConnection(charMap [][]string, point Point, direction Point) bool {
	neigh := add(point, direction)
	if outOfBounds(charMap, neigh) {
		return false
	}
	if strings.Contains(getConnection(direction), charMap[neigh.y][neigh.x]) {
		return true
	}
	return false
}

func determineRepair(charMap [][]string, damage Point) string {
	above := Point{0, -1}
	right := Point{1, 0}
	below := Point{0, 1}
	left := Point{-1, 0}
	aboveBlocked := checkBlocked(charMap, damage, above)
	rightBlocked := checkBlocked(charMap, damage, right)
	belowBlocked := checkBlocked(charMap, damage, below)
	leftBlocked := checkBlocked(charMap, damage, left)
	if aboveBlocked && belowBlocked {
		return "-"
	}
	if aboveBlocked && rightBlocked {
		return "7"
	}
	if aboveBlocked && leftBlocked {
		return "F"
	}
	if belowBlocked && rightBlocked {
		return "J"
	}
	if belowBlocked && leftBlocked {
		return "L"
	}
	if rightBlocked && leftBlocked {
		return "|"
	}

	aboveConnected := checkConnection(charMap, damage, above)
	rightConnected := checkConnection(charMap, damage, right)
	belowConnected := checkConnection(charMap, damage, below)
	leftConnected := checkConnection(charMap, damage, left)
	if aboveConnected && belowConnected {
		return "|"
	}
	if aboveConnected && rightConnected {
		return "L"
	}
	if aboveConnected && leftConnected {
		return "J"
	}
	if belowConnected && rightConnected {
		return "F"
	}
	if belowConnected && leftConnected {
		return "7"
	}
	if leftConnected && rightConnected {
		return "-"
	}

	return ""
}

func getBasePrintTime(tile string) int {
	if tile == "|" {
		return 2
	}
	if tile == "-" {
		return 3
	}
	if tile == "F" {
		return 5
	}
	if tile == "7" {
		return 7
	}
	if tile == "L" {
		return 11
	}
	if tile == "J" {
		return 13
	}
	panic(tile + " is not a tile!")
}

func placeTile(charMap [][]string, damage Point, tile string) int {
	charMap[damage.y][damage.x] = tile
	return (1 + damage.y + 1000*damage.x) * getBasePrintTime(tile)
}

func removeTile(charMap [][]string, component Point, tile string) int {
	charMap[component.y][component.x] = "."
	return -(1 + component.y + 1000*component.x) * getBasePrintTime(tile)
}

func calcPrintTime(charMap [][]string) int {
	total := 0
	for r := range charMap {
		for c := range charMap[r] {
			tile := charMap[r][c]
			if tile == "." || tile == "#" {
				continue
			}
			positionCost := 1 + r + c*1000
			total += getBasePrintTime(tile) * positionCost
		}
	}
	return total
}

func tileFromDirs(dir1 Point, dir2 Point) string {
	aboveConnected := dir1 == Point{0, -1} || dir2 == Point{0, -1}
	belowConnected := dir1 == Point{0, 1} || dir2 == Point{0, 1}
	leftConnected := dir1 == Point{-1, 0} || dir2 == Point{-1, 0}
	rightConnected := dir1 == Point{1, 0} || dir2 == Point{1, 0}
	if aboveConnected && belowConnected {
		return "|"
	}
	if aboveConnected && rightConnected {
		return "L"
	}
	if aboveConnected && leftConnected {
		return "J"
	}
	if belowConnected && rightConnected {
		return "F"
	}
	if belowConnected && leftConnected {
		return "7"
	}
	if leftConnected && rightConnected {
		return "-"
	}
	fmt.Println(dir1, dir2)
	panic("not a connection")
}

func calcPrintTimePoints(points []Point, charMap [][]string) int {
	total := 0
	for idx := 1; idx < len(points)-1; idx++ {
		current := points[idx]
		dir1 := sub(points[idx+1], current)
		dir2 := sub(points[idx-1], current)
		tile := tileFromDirs(dir1, dir2)
		positionCost := 1 + current.y + current.x*1000
		placeTile(charMap, current, tile)
		total += getBasePrintTime(tile) * positionCost
	}
	return total
}

func resolveDamages(charMap [][]string, damages []Point, printTimeStart int) int {
	printTime := 0
	for true {
		repairsDone := 0
		for idx := 0; idx < len(damages)-repairsDone; idx++ {
			damage := damages[idx]
			replacement := determineRepair(charMap, damage)
			if replacement == "" {
				continue
			}
			time := placeTile(charMap, damage, replacement)
			printTime += time
			repairsDone += 1
			damages[idx] = damages[len(damages)-repairsDone]
		}
		if repairsDone == 0 {
			break
		}
		damages = damages[:len(damages)-repairsDone]
	}
	return printTime + printTimeStart
}

type Connection struct {
	location Point
	tile     string
	entry    Point
}

type Region struct {
	points      []Point
	connections []Connection
}

func getDirs() []Point {
	return []Point{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}
}

func floodFill(charMap [][]string) []Region {
	regions := []Region{}
	had := make(map[Point]bool)
	for r := range charMap {
		for c := range charMap[r] {
			tile := charMap[r][c]
			if tile != "." {
				continue
			}
			start := Point{c, r}
			if _, ok := had[start]; ok {
				continue
			}
			q := utils.MakeQ[Point]()
			q.Push(start)
			points := []Point{}
			connections := []Connection{}

			for q.Len() > 0 {
				current := q.Pop()
				if _, ok := had[current]; ok {
					continue
				}
				points = append(points, current)
				had[current] = true
				for _, dir := range getDirs() {
					if checkBlocked(charMap, current, dir) {
						continue
					}
					neigh := add(current, dir)
					if checkConnection(charMap, current, dir) {
						connections = append(connections, Connection{location: neigh, tile: charMap[neigh.y][neigh.x], entry: current})
						continue
					}
					q.Push(neigh)
				}
			}
			regions = append(regions, Region{points: points, connections: connections})
		}
	}
	return regions
}

func getNeighs(points map[Point]bool, end Connection, current Point) []Point {
	neighs := []Point{}
	for _, dir := range getDirs() {
		neigh := add(current, dir)
		if neigh == end.location && current == end.entry {
			neighs = append(neighs, neigh)
			continue
		}
		if _, ok := points[neigh]; !ok {
			continue
		}
		neighs = append(neighs, neigh)
	}
	return neighs
}

func serializedDfsInput(current Point, end Connection, visited map[Point]bool) string {
	total := []string{}
	for p := range visited {
		total = append(total, fmt.Sprint(p))
	}
	slices.Sort(total)
	total = append(total, fmt.Sprint(current))
	total = append(total, fmt.Sprint(end))
	return fmt.Sprint(total)
}

func dist(p1 Point, p2 Point) int {
	return int(math.Abs(float64(p1.x-p2.x)) + math.Abs(float64(p1.y-p2.y)))
}

func miniFloodFill(points map[Point]bool, current Point, end Connection, visited map[Point]bool) map[Point]bool {
	q := utils.MakeQ[Point]()
	q.Push(current)
	localVisited := make(map[Point]bool, 0)
	for q.Len() > 0 {
		current := q.Pop()
		if _, ok := localVisited[current]; ok {
			continue
		}
		localVisited[current] = true
		for _, neigh := range getNeighs(points, end, current) {
			if _, ok := visited[neigh]; ok {
				continue
			}
			q.Push(neigh)
		}
	}
	return localVisited
}

func dfs(points map[Point]bool, current Point, end Connection, visited map[Point]bool, cache map[string][][]Point, start Connection, forbidden map[Point]bool) [][]Point {
	reachables := miniFloodFill(points, current, end, visited)
	serializedInput := serializedDfsInput(current, end, visited)
	// check if endpoint is at all reachable
	if _, ok := reachables[end.location]; !ok {
		cache[serializedInput] = [][]Point{}
		return [][]Point{}
	}
	// cache
	if res, ok := cache[serializedInput]; ok {
		return res
	}
	// bug
	if len(points)-len(visited) < 0 {
		fmt.Println(points, visited)
		panic("visited contains too much")
	}
	// check if we can still make it
	if dist(current, end.entry) > len(points)-len(visited) {
		cache[serializedInput] = [][]Point{}
		return [][]Point{}
	}
	// if at entry, must enter
	if current == end.entry {
		cache[serializedInput] = [][]Point{{end.location, current}}
		return [][]Point{{end.location, current}}
	}
	// do not step on other endpoints
	if _, ok := forbidden[current]; ok && current != start.entry {
		cache[serializedInput] = [][]Point{}
		return [][]Point{}
	}
	currentPaths := [][]Point{}
	newVisited := make(map[Point]bool, 0)
	for v := range visited {
		newVisited[v] = true
	}
	newVisited[current] = true
	for _, neigh := range getNeighs(points, end, current) {
		if _, ok := visited[neigh]; ok {
			continue
		}
		results := dfs(points, neigh, end, newVisited, cache, start, forbidden)
		for _, path := range results {
			path = append(path, current)
			currentPaths = append(currentPaths, path)
		}
	}
	cache[serializedInput] = currentPaths
	return currentPaths
}

func serialize(endPoints []Connection, visited map[Point]bool, loopingEndpoints map[Point]Point) string {
	total := []string{}
	for _, p := range endPoints {
		total = append(total, fmt.Sprint(p.location, loopingEndpoints[p.location]))
	}
	for p := range visited {
		total = append(total, fmt.Sprint(p))
	}
	slices.Sort(total)
	return fmt.Sprint(total)
}

func makeLoopingEndpoints(charMap [][]string, regions []Region) map[Point]Point {
	allConnections := make([]Connection, 0)
	for _, region := range regions {
		for _, connection := range region.connections {
			allConnections = append(allConnections, connection)
		}
	}
	connectedEndpoints := make(map[Point]Point, 0)
	for _, endPoint := range allConnections {
		q := utils.MakeQ[Point]()
		q.Push(endPoint.location)
		visited := make(map[Point]bool)
		for q.Len() > 0 {
			current := q.Pop()
			visited[current] = true
			connectedEndpoints[endPoint.location] = current
			for _, dir := range getDirs() {
				if !checkConnection(charMap, current, dir) {
					continue
				}
				neigh := add(current, dir)
				if _, ok := visited[neigh]; ok {
					continue
				}
				q.Push(neigh)
			}
		}
	}
	return connectedEndpoints
}

type RegionFill struct {
	paths [][]Point
}

func matchEndPoints(endPoints []Connection, points map[Point]bool, visited map[Point]bool, pathsCache map[string]utils.Pair[[]RegionFill, bool], dfsCache map[string][][]Point, loopingEndpoints map[Point]Point, endPointEntries map[Point]bool) ([]RegionFill, bool) {
	serializedInput := serialize(endPoints, visited, loopingEndpoints)
	if result, ok := pathsCache[serializedInput]; ok {
		return result.A, result.B
	}
	if len(endPoints) == 0 && len(visited) == len(points) {
		return []RegionFill{{}}, true
	}

	minEndpointDistances := 0
	for idx1 := range endPoints {
		endPoint1 := endPoints[idx1]
		minDist := -1
		for idx2 := range endPoints {
			endPoint2 := endPoints[idx2]
			d := dist(endPoint1.entry, endPoint2.entry) + 1
			if d < minDist || minDist == -1 {
				minDist = d
			}
		}
		minEndpointDistances += minDist
	}

	if len(points)-len(visited) < minEndpointDistances {
		pathsCache[serializedInput] = utils.Pair[[]RegionFill, bool]{A: []RegionFill{}, B: false}
		return []RegionFill{}, false
	}
	allFills := []RegionFill{}
	if len(endPoints) == 0 {
		return []RegionFill{}, false
	}
	endPoint1 := endPoints[0]
	for idx2 := 1; idx2 < len(endPoints); idx2++ {
		endPoint2 := endPoints[idx2]
		if len(loopingEndpoints) != 2 && (loopingEndpoints[endPoint1.location] == endPoint2.location) {
			continue
		}
		allPaths := dfs(points, endPoint1.entry, endPoint2, visited, dfsCache, endPoint1, endPointEntries)
		newEndPoints := []Connection{}
		for _, endPoint := range endPoints {
			if endPoint == endPoint1 || endPoint == endPoint2 {
				continue
			}
			newEndPoints = append(newEndPoints, endPoint)
		}
		for _, path := range allPaths {
			path = append(path, endPoint1.location)
			newVisited := make(map[Point]bool)
			for point := range visited {
				newVisited[point] = true
			}
			for _, point := range path {
				if point == endPoint1.location || point == endPoint2.location {
					continue
				}
				newVisited[point] = true
			}

			newLoopingEndpoints := make(map[Point]Point, 0)
			for begin := range loopingEndpoints {
				end := loopingEndpoints[begin]
				newLoopingEndpoints[begin] = end
			}
			connectPath(path, newLoopingEndpoints)
			fills, _ := matchEndPoints(newEndPoints, points, newVisited, pathsCache, dfsCache, newLoopingEndpoints, endPointEntries)
			for _, fill := range fills {
				fill.paths = append(fill.paths, path)
				allFills = append(allFills, fill)
			}
		}
	}
	pathsCache[serializedInput] = utils.Pair[[]RegionFill, bool]{A: allFills, B: true}
	return allFills, true
}

func findPaths(region Region, loopingEndpoints map[Point]Point, pathsCache map[string]utils.Pair[[]RegionFill, bool], dfsCache map[string][][]Point) []RegionFill {
	points := make(map[Point]bool, 0)
	for _, point := range region.points {
		points[point] = true
	}
	endPointEntries := make(map[Point]bool, 0)
	for _, endpoint := range region.connections {
		endPointEntries[endpoint.entry] = true
	}
	fills, ok := matchEndPoints(region.connections, points, make(map[Point]bool, 0), pathsCache, dfsCache, loopingEndpoints, endPointEntries)
	if !ok {
		panic("invalid fills!")
	}
	for _, fill := range fills {
		if len(fill.paths) != len(region.connections)/2 {
			panic("invalid paths")
		}
	}

	return fills
}

func solveA(input []string) string {
	charMap := utils.ToCharMap(input)
	damages := getDamages(charMap)
	printTimeStart := calcPrintTime(charMap)
	printTimeEnd := resolveDamages(charMap, damages, printTimeStart)
	return strconv.Itoa(printTimeEnd)
}

func connectPath(path []Point, connectedEndPoints map[Point]Point) {
	begin := path[0]
	end := path[len(path)-1]

	beginConnection := connectedEndPoints[begin]
	endConnection := connectedEndPoints[end]

	delete(connectedEndPoints, begin)
	delete(connectedEndPoints, end)
	connectedEndPoints[beginConnection] = endConnection
	connectedEndPoints[endConnection] = beginConnection
}

func applyFill(charMap [][]string, connectedEndPoints map[Point]Point, fill RegionFill) int {
	total := 0
	for _, path := range fill.paths {
		connectPath(path, connectedEndPoints)
		total += calcPrintTimePoints(path, charMap)
	}
	return total
}

func fillsDfs(charMap [][]string, regions []Region, idx int, duration int, loopingEndpoints map[Point]Point, cache map[string]int, pathsCache map[string]utils.Pair[[]RegionFill, bool], dfsCache map[string][][]Point) (int, bool) {
	if idx == len(regions) {
		return duration, true
	} else if idx == len(regions) {
		return 0, false
	}
	serializedInput := strconv.Itoa(duration)
	if _, ok := cache[serializedInput]; ok {
		return 0, false
	}
	region := regions[idx]
	fills := findPaths(region, loopingEndpoints, pathsCache, dfsCache)

	for _, fill := range fills {
		newLoopingEndpoints := make(map[Point]Point, 0)
		for begin := range loopingEndpoints {
			end := loopingEndpoints[begin]
			newLoopingEndpoints[begin] = end
		}
		fillDuration := applyFill(charMap, newLoopingEndpoints, fill)
		result, ok := fillsDfs(charMap, regions, idx+1, duration+fillDuration, newLoopingEndpoints, cache, pathsCache, dfsCache)
		if ok {
			return result, true
		}
	}
	cache[serializedInput] = 0
	return 0, false
}

func solveB(input []string) string {
	charMap := utils.ToCharMap(input)
	damages := getDamages(charMap)
	printTimeStart := calcPrintTime(charMap)
	printTimeEnd := resolveDamages(charMap, damages, printTimeStart)
	regions := floodFill(charMap)
	slices.SortFunc(regions, func(r1 Region, r2 Region) int { return len(r1.connections) - len(r2.connections) })
	loopingEndpoints := makeLoopingEndpoints(charMap, regions)
	result, _ := fillsDfs(charMap, regions, 0, printTimeEnd, loopingEndpoints, make(map[string]int, 0), make(map[string]utils.Pair[[]RegionFill, bool], 0), make(map[string][][]Point, 0))
	return strconv.Itoa(result)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "9", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
