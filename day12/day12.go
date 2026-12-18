package day12

import (
	"aoc2026/utils"
	"strconv"
	"strings"
)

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

type Room struct {
	key       string
	mundane   [][]string
	recursive [][]string
	edges     map[Doorway]map[Doorway]int
}

type QElem struct {
	door  Doorway
	steps int
}

func getGroups(charMap [][]string) map[Doorway]map[Doorway]int {
	beginPoints := map[Doorway]bool{{utils.Point{X: 0, Y: len(charMap) / 2}, "L"}: true, {utils.Point{X: len(charMap) - 1, Y: len(charMap) / 2}, "R"}: true, {utils.Point{X: len(charMap) / 2, Y: 0}, "T"}: true, {utils.Point{X: len(charMap) / 2, Y: len(charMap) - 1}, "B"}: true}
	edges := map[Doorway]map[Doorway]int{}
	for begin := range beginPoints {
		q := utils.MakeQ[QElem]()
		q.Push(QElem{begin, 0})
		visited := map[utils.Point]bool{}
		for q.Len() > 0 {
			c := q.Pop()
			if _, ok := visited[c.door.label]; ok {
				continue
			}
			visited[c.door.label] = true
			if _, ok := beginPoints[c.door]; ok && c.door.label != begin.label {

				if _, ok := edges[begin]; !ok {
					edges[begin] = map[Doorway]int{}
				}
				if _, ok := edges[c.door]; !ok {
					edges[c.door] = map[Doorway]int{}
				}
				edges[begin][c.door] = c.steps
				edges[c.door][begin] = c.steps
				continue
			}
			for _, dir := range utils.GetDirs() {
				if utils.CheckBlocked(charMap, c.door.label, dir, "#") {
					continue
				}
				directionSide := dirToSide(dir)
				neigh := utils.Add(c.door.label, dir)
				q.Push(QElem{Doorway{neigh, directionSide}, c.steps + 1})
			}
		}
	}
	return edges
}

func buildRoom(input string) Room {
	perType := strings.Split(input, "\n\n")
	key := perType[0][6:7]
	recursive := utils.ToCharMap(strings.Split(perType[1], "\n"))
	mundane := utils.ToCharMap(strings.Split(perType[2], "\n"))

	edges := getGroups(mundane)
	return Room{key, mundane, recursive, edges}
}

func buildLabels(input string) map[string]Room {
	perLabel := strings.Split(input, "\n\n\n")
	rooms := map[string]Room{}
	for _, roomString := range perLabel {
		room := buildRoom(roomString)
		rooms[room.key] = room
	}
	return rooms
}

type Doorway struct {
	label utils.Point
	side  string
}

type RecQElem struct {
	door     Doorway
	location utils.Point
	steps    int
}

func sideToDir(side string) utils.Point {
	if side == "T" {
		return utils.Point{X: 0, Y: -1}
	}
	if side == "B" {
		return utils.Point{X: 0, Y: 1}
	}
	if side == "L" {
		return utils.Point{X: -1, Y: 0}
	}
	if side == "R" {
		return utils.Point{X: 1, Y: 0}
	}
	panic("not a side")
}

func dirToSide(dir utils.Point) string {
	if dir == (utils.Point{X: 0, Y: -1}) {
		return "T"
	}
	if dir == (utils.Point{X: 0, Y: 1}) {
		return "B"
	}
	if dir == (utils.Point{X: -1, Y: 0}) {
		return "L"
	}
	if dir == (utils.Point{X: 1, Y: 0}) {
		return "R"
	}
	panic("not a side")
}

func invSide(side string) string {
	if side == "T" {
		return "B"
	}
	if side == "B" {
		return "T"
	}
	if side == "L" {
		return "R"
	}
	if side == "R" {
		return "L"
	}
	panic("not a side")
}

func getGroupsRecursiveMode(charmap [][]string, rooms map[string]Room) map[Doorway]map[Doorway]int {
	beginPoints := map[Doorway]bool{}

	for idx := range len(charmap) {
		beginPoints[Doorway{utils.Point{X: 0, Y: idx}, "L"}] = true
		beginPoints[Doorway{utils.Point{X: idx, Y: 0}, "T"}] = true
		beginPoints[Doorway{utils.Point{X: len(charmap) - 1, Y: idx}, "R"}] = true
		beginPoints[Doorway{utils.Point{X: idx, Y: len(charmap) - 1}, "B"}] = true
	}

	edges := map[Doorway]map[Doorway]int{}
	for begin := range beginPoints {
		q := utils.MakeQ[RecQElem]()
		q.Push(RecQElem{begin, begin.label, 0})
		visited := map[Doorway]Doorway{}
		for q.Len() > 0 {
			c := q.Pop()
			if _, ok := visited[c.door]; ok {
				continue
			}
			visited[c.door] = begin
			if _, ok := beginPoints[c.door]; ok && c.door != begin {

				if _, ok := edges[begin]; !ok {
					edges[begin] = map[Doorway]int{}
				}
				if _, ok := edges[c.door]; !ok {
					edges[c.door] = map[Doorway]int{}
				}
				edges[begin][c.door] = c.steps
				edges[c.door][begin] = c.steps
				continue
			}
			roomLabel := charmap[c.door.label.Y][c.door.label.X]
			subRoom := rooms[roomLabel]

			dir := sideToDir(c.door.side)
			newX := len(charmap) / 2
			newY := len(charmap) / 2

			if dir.X == 1 {
				newX = len(charmap) - 1
			}
			if dir.X == -1 {
				newX = 0
			}
			if dir.Y == 1 {
				newY = len(charmap) - 1
			}
			if dir.Y == -1 {
				newY = 0
			}

			
			subRoomLocation := utils.Point{X: newX, Y: newY}
			subRoomDoor := Doorway{subRoomLocation, c.door.side}
			for otherSide := range subRoom.edges[subRoomDoor] {
				pathLength := subRoom.edges[subRoomDoor][otherSide]
				newDoor := Doorway{c.door.label, otherSide.side}
				q.Push(RecQElem{newDoor, c.location, c.steps + pathLength})
			}
			neigh := utils.Add(c.location, dir)
			if utils.OutOfBounds(charmap, neigh) {
				continue
			}
			nextRoomEntrySide := invSide(c.door.side)
			nextRoomLabel := utils.Add(c.door.label, dir)
			nextRoomLabel = utils.Point{X: (nextRoomLabel.X + len(charmap)) % len(charmap), Y: (nextRoomLabel.Y + len(charmap)) % len(charmap)}
			nextRoomDoor := Doorway{nextRoomLabel, nextRoomEntrySide}

			q.Push(RecQElem{nextRoomDoor, neigh, c.steps + 1})
		}
	}
	return edges
}

func recurseRooms(rooms map[string]Room) map[string]Room {
	edgesMap := map[string]map[Doorway]map[Doorway]int{}
	for roomName := range rooms {
		room := rooms[roomName]
		newEdges := getGroupsRecursiveMode(room.recursive, rooms)
		edgesMap[roomName] = newEdges
	}
	for roomName := range edgesMap {
		room := rooms[roomName]
		room.edges = edgesMap[roomName]
		rooms[roomName] = room
	}
	return rooms
}

func layerRooms(rooms map[string]Room) map[string]Room {
	for range 9 {
		rooms = recurseRooms(rooms)
	}
	return rooms
}

func solveA(input []string) string {
	concat := strings.Join(input[:], "\n")
	rooms := buildLabels(concat)

	rooms = layerRooms(rooms)
	room := rooms["T"]

	minLength := -1
	for door := range room.edges {
		if door.label.X != 0 {
			continue
		}
		edges := rooms["T"].edges[door]
		for otherSide := range edges {
			if otherSide.label.X != len(room.mundane)-1 {
				continue
			}
			if minLength == -1 {
				minLength = edges[otherSide]
			}
			minLength = min(minLength, edges[otherSide])
		}
	}
	return strconv.Itoa(minLength)
}

func solveB(_ []string) string {
	return "Merry Christmas!"
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "12", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
