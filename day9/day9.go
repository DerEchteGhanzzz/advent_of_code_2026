package day9

import (
	"aoc2026/utils"
	"fmt"
	"slices"
	"strconv"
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

func accessible(charMap [][]string, point Point, dir Point) bool {
	neigh := add(point, dir)
	if outOfBounds(charMap, neigh) {
		return false
	}
	if charMap[neigh.y][neigh.x] == "." {
		return true
	}
	if dir.x == 1 {
		return charMap[neigh.y][neigh.x] == "J" || charMap[neigh.y][neigh.x] == "7" || charMap[neigh.y][neigh.x] == "-"
	}
	if dir.x == -1 {
		return charMap[neigh.y][neigh.x] == "F" || charMap[neigh.y][neigh.x] == "L" || charMap[neigh.y][neigh.x] == "-"
	}
	if dir.y == 1 {
		return charMap[neigh.y][neigh.x] == "J" || charMap[neigh.y][neigh.x] == "L" || charMap[neigh.y][neigh.x] == "|"
	}
	if dir.y == -1 {
		return charMap[neigh.y][neigh.x] == "F" || charMap[neigh.y][neigh.x] == "7" || charMap[neigh.y][neigh.x] == "|"
	}
	fmt.Println(point, dir)
	panic("inaccessible")
}

func getNeighs(charMap [][]string, point Point) []Point {
	neighs := []Point{}
	for _, dir := range []Point{{0, 1}, {0, -1}, {-1, 0}, {1, 0}} {
		p := add(point, dir)

		if !accessible(charMap, p, dir) {
			continue
		}
		neighs = append(neighs, p)
	}
	return neighs
}

func getConnectedNeighs(charMap [][]string, neighbours []Point) []Point {
	conncetions := []Point{}
	for _, n := range neighbours {
		if charMap[n.y][n.x] != "." {
			conncetions = append(conncetions, n)
		}
	}
	return conncetions
}

func getDamages(charMap [][]string) map[Point]Damage {
	damages := make(map[Point]Damage, 0)
	for r := range charMap {
		for c := range charMap {
			tile := charMap[r][c]
			if tile != "." {
				continue
			}
			point := Point{x: r, y: c}
			neighbours := getNeighs(charMap, point)
			connections := getConnectedNeighs(charMap, neighbours)
			damages[point] = Damage{point, neighbours, connections}
		}
	}
	fmt.Println(damages)
	return damages
}

func determineRepair(damage Damage) Repair {
	directions := []Point{}
	if len(damage.neighbours) == 2 {
		for _, neigh := range damage.neighbours {
			directions = append(directions, sub(neigh, damage.point))
		}
	} else if len(damage.connections) == 2 {
		for _, neigh := range damage.connections {
			directions = append(directions, sub(neigh, damage.point))
		}
	} else {
		panic("no repair possible")
	}
	fmt.Println(directions, damage, damage.neighbours)
	if add(directions[0], directions[1]) == (Point{0, 0}) {
		if directions[0].x != 0 {
			return Repair{point: damage.point, tile: "-"}
		} else {
			return Repair{point: damage.point, tile: "|"}
		}
	}
	if add(directions[0], directions[1]) == (Point{1, 1}) {
		return Repair{point: damage.point, tile: "7"}
	}
	if add(directions[0], directions[1]) == (Point{-1, 1}) {
		return Repair{point: damage.point, tile: "F"}
	}
	if add(directions[0], directions[1]) == (Point{1, -1}) {
		return Repair{point: damage.point, tile: "L"}
	}
	if add(directions[0], directions[1]) == (Point{-1, -1}) {
		return Repair{point: damage.point, tile: "J"}
	}
	fmt.Println(damage)
	panic("repair not determinable")
}

func doRepair(charMap [][]string, damages map[Point]Damage, damage Damage) Repair {
	repair := determineRepair(damage)
	charMap[repair.point.y][repair.point.x] = repair.tile
	for _, neigh := range damage.neighbours {
		if charMap[neigh.y][neigh.x] != "." {
			continue
		}
		if _, ok := damages[neigh]; !ok {
			fmt.Println(neigh)
			panic("damage not in damage")
		}
		fmt.Println(damages[neigh], neigh)
		neighDamage := Damage{damages[neigh].point, damages[neigh].neighbours, damages[neigh].connections}
		if slices.Contains(neighDamage.connections, damage.point) {
			continue
		}
		neighDamage.connections = append(neighDamage.connections, damage.point)
		fmt.Println(neighDamage)
		damages[neigh] = neighDamage
	}
	return repair
}

func resolveDamages(charMap [][]string, damages map[Point]Damage) []Repair {
	repairs := []Repair{}
	done := false
	for !done {
		fmt.Println(utils.CharMapToString(charMap))
		fmt.Println(damages)
		done = true
		for point := range damages {
			damage := damages[point]
			if len(damage.connections) == 2 || len(damage.neighbours) == 2 {
				repair := doRepair(charMap, damages, damage)
				repairs = append(repairs, repair)
				delete(damages, point)
				done = false
				break
			}
		}
	}
	return repairs
}

func calcRepairTime(repairs []Repair) int {
	total := 0
	for _, repair := range repairs {
		total += repair.point.y
		total += repair.point.x * 1000
		if repair.tile == "|" {
			total += 2
		}
		if repair.tile == "-" {
			total += 3
		}
		if repair.tile == "F" {
			total += 5
		}
		if repair.tile == "7" {
			total += 7
		}
		if repair.tile == "L" {
			total += 11
		}
		if repair.tile == "J" {
			total += 13
		}
	}
	return total
}

func solveA(input []string) string {
	charMap := utils.ToCharMap(input)
	damages := getDamages(charMap)
	repairs := resolveDamages(charMap, damages)
	return strconv.Itoa(calcRepairTime(repairs))
}

func solveB(input []string) string {
	return "none"
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "9", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
