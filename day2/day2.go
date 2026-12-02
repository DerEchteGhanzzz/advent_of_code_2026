package day2

import (
	"aoc2026/utils"
	"strconv"
	"strings"
)

func parseChar(ch string) int64 {
	var chars = "roygbv"
	return int64(strings.Index(chars, ch))
}

func trimProgram(program []int64) []int64 {
	var newProgram []int64 = make([]int64, 0)
	for i := range len(program) {
		if i+1 == len(program) || program[i+1] <= program[i] {
			newProgram = append(newProgram, program[i])
		}
	}
	return newProgram
}

func runProgram(program []int64, segLen int64) int64 {
	var distance int64 = int64(0)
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
			distance += (6-distance%segLen)%segLen + b
			continue
		}
	}
	return distance
}

func rearrangeAndRun(program []int64, segLen int64) int64 {
	var programMap = utils.Freqs(program)
	var distance int64 = 0
	for true {

		max := int64(-1)
		choice := int64(-1)
		done := true
		for b := range programMap {
			var amt = programMap[b]
			if amt == int64(0) {
				continue
			}
			done = false
			steps := int64(0)
			if distance%segLen == b {
				steps = segLen
			}
			if distance%segLen < b {
				steps = b - distance%segLen
			}
			if distance%segLen > b {
				steps = (6-distance%segLen)%segLen + b
			}
			if steps > max {
				max = steps
				choice = b
			}
		}
		if choice == -1 {
			break
		}
		if done {
			break
		}
		programMap[choice] -= 1
		if programMap[choice] == int64(0) {
			delete(programMap, choice)
		}
		distance += max
	}
	return distance
}

func solveA(input []string) string {
	var program = utils.Map(strings.Split(input[0], ""), parseChar)
	var result = runProgram(program, int64(6))
	return strconv.FormatInt(result, 10)
}

func solveB(input []string) string {
	var program = utils.Map(strings.Split(input[0], ""), parseChar)
	var result = rearrangeAndRun(program, int64(6))
	return strconv.FormatInt(result, 10)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "2", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
