package day5

import (
	"aoc2026/utils"
	"regexp"
	"strconv"
	"strings"
)

func getButton(op string) func(string) string {
	// [A]
	if isMatch, _ := regexp.Match(`^\d+$`, []byte(op)); isMatch {
		return func(display string) string {
			if display == "0" {
				return op
			}
			return display + op
		}
	}
	// [*A]
	patternMul := regexp.MustCompile(`^\*(\d+)$`)
	if matches := patternMul.FindStringSubmatch(op); len(matches) > 0 {
		number := utils.ParseInt(matches[1])
		return func(display string) string {
			return strconv.FormatInt(utils.ParseInt(display)*number, 10)
		}
	}
	// [/A]
	patternDiv := regexp.MustCompile(`^\/(\d+)$`)
	if matches := patternDiv.FindStringSubmatch(op); len(matches) > 0 {
		number := utils.ParseInt(matches[1])
		return func(display string) string {
			return strconv.FormatInt(utils.ParseInt(display)/number, 10)
		}
	}
	// [A->B]
	patternReplace := regexp.MustCompile(`^(\d+)->(\d+)$`)
	if matches := patternReplace.FindStringSubmatch(op); len(matches) > 0 {
		a := matches[1]
		b := matches[2]
		return func(display string) string {
			return strings.ReplaceAll(display, a, b)
		}
	}
	// [oct]
	if isMatch, _ := regexp.Match(`^oct$`, []byte(op)); isMatch {
		return func(display string) string {
			return strconv.FormatInt(utils.ParseInt(display), 8)
		}
	}
	// bksp
	if isMatch, _ := regexp.Match(`^bksp$`, []byte(op)); isMatch {
		return func(display string) string {
			if len(display) == 1 {
				return "0"
			}
			return string([]byte(display)[0 : len(display)-1])
		}
	}
	return func(s string) string { panic("No function found for " + op) }
}

func makeButtonMap(buttons []string) map[string]func(string) string {
	buttonMap := make(map[string]func(string) string)
	for _, button := range buttons {
		op := strings.ReplaceAll(strings.ReplaceAll(button, "[", ""), "]", "")
		buttonMap[button] = getButton(op)
	}
	return buttonMap
}

func bfs(buttonMap map[string]func(string) string, distance int) map[string]int {
	qIn := make([]utils.Pair[string, int], 0)
	qOut := make([]utils.Pair[string, int], 0)
	qIn = append(qIn, utils.Pair[string, int]{A: "0", B: 0})
	visited := make(map[string]int)
	for len(qIn) > 0 || len(qOut) > 0 {
		if len(qOut) == 0 {
			for _, s := range qIn {
				qOut = append(qOut, s)
			}
			qIn = qIn[0:0]
		}
		p := qOut[len(qOut)-1]
		qOut = qOut[:len(qOut)-1]
		display := p.A
		steps := p.B
		if _, ok := visited[display]; ok {
			continue
		}
		visited[display] = steps
		if steps == distance {
			continue
		}
		for button := range buttonMap {
			newDisplay := buttonMap[button](display)
			if _, ok := visited[newDisplay]; ok {
				continue
			}
			qIn = append(qIn, utils.Pair[string, int]{A: newDisplay, B: steps + 1})
		}
	}
	return visited
}
func bfs2(buttonMap map[string]func(string) string) map[string]int {
	qIn := make([]utils.Pair[string, int], 0)
	qOut := make([]utils.Pair[string, int], 0)
	qIn = append(qIn, utils.Pair[string, int]{A: "0", B: 0})
	visited := make(map[string]int)
	for len(qIn) > 0 || len(qOut) > 0 {
		if len(qOut) == 0 {
			for _, s := range qIn {
				qOut = append(qOut, s)
			}
			qIn = qIn[0:0]
		}
		p := qOut[len(qOut)-1]
		qOut = qOut[:len(qOut)-1]
		display := p.A
		steps := p.B
		if _, ok := visited[display]; ok {
			continue
		}
		visited[display] = steps
		for button := range buttonMap {
			newDisplay := buttonMap[button](display)
			if _, ok := visited[newDisplay]; ok {
				continue
			}
			if len(newDisplay) > 4 {
				continue
			}
			qIn = append(qIn, utils.Pair[string, int]{A: newDisplay, B: steps + 1})
		}
	}
	return visited
}

func solveA(input []string) string {
	buttonMap := makeButtonMap(strings.Split(input[0], " "))
	visited := bfs(buttonMap, 3)
	total := 0
	x := make([]int, 0)
	for n := range visited {
		x = append(x, int(utils.ParseInt(n)))
		total += int(utils.ParseInt(n))
	}
	return strconv.Itoa(total)
}

func solveB(input []string) string {

	buttonMap := makeButtonMap(strings.Split(input[0], " "))
	visited := bfs2(buttonMap)
	total := 0
	x := make([]int, 0)
	for n := range visited {
		x = append(x, int(utils.ParseInt(n)))
		total += int(utils.ParseInt(n))
	}
	return strconv.Itoa(total)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "5", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
