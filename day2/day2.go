package day2

import (
	"aoc2026/utils"
	"strconv"
	"strings"
)

func parseChar(ch string) int {
	var chars = "roygbv"
	return strings.Index(chars, ch)
}

func runProgram(program []int, segLen int) int {
	var distance int = int(0)
	for _, b := range program {
		if distance%segLen == b {
			distance += segLen
			continue
		}
		if distance%segLen < b {
			distance += b - distance%segLen
			continue
		}
		if distance%segLen > b {
			distance += (segLen-distance%segLen)%segLen + b
			continue
		}
	}
	return distance
}

func rearrangeAndRun(program []int, segLen int) int {
	var programMap = utils.Freqs(program)
	return len(program)*segLen - len(programMap) + 1
}

func solveA(input []string) string {
	var program = utils.Map(strings.Split(input[0], ""), parseChar)
	var result = runProgram(program, int(6))
	return strconv.Itoa(result)
}

func solveB(input []string) string {
	var program = utils.Map(strings.Split(input[0], ""), parseChar)
	var result = rearrangeAndRun(program, 6)
	return strconv.Itoa(result)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "2", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
