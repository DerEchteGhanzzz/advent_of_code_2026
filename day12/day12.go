package day12

import (
	"aoc2026/utils"
	"fmt"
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
}

func buildRoom(input string) Room {
	perType := strings.Split(input, "\n\n")
	key := perType[0][6:7]
	recursive := utils.ToCharMap(strings.Split(perType[1], "\n"))
	mundane := utils.ToCharMap(strings.Split(perType[2], "\n"))
	return Room{key, mundane, recursive}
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

func solveA(input []string) string {
	concat := strings.Join(input[:], "\n")
	fmt.Println(buildLabels(concat))
	return "none"
}

func solveB(input []string) string {
	return "none"
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "12", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
