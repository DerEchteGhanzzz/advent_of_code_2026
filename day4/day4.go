package day4

import (
	"aoc2026/utils"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func makePattern(barcode string) utils.Pair[string, int] {
	wholeCode := strings.Split(barcode, "")
	validLetters := utils.Filter(wholeCode, func(l string) bool { return l != "?" })
	minInstructions := int(math.Max(float64(len(utils.Freqs(validLetters))), 1))
	for instructions := minInstructions; instructions <= len(wholeCode); instructions++ {
		pattern := make([]string, instructions)
		valid := true
		for idx, l := range wholeCode {
			if l == "?" {
				continue
			}
			place := idx % instructions
			if pattern[place] != "" && pattern[place] != l {
				valid = false
				break
			}
			pattern[place] = l
		}
		if !valid {
			continue
		}
		return utils.Pair[string, int]{A: strings.Join(pattern, ""), B: len(pattern)}
	}
	panic(fmt.Sprintf("No barcode found for %s", barcode))
}

func solveA(input []string) string {
	total := 0
	for _, barcode := range input {
		total += makePattern(barcode).B
	}
	return strconv.Itoa(total)
}

func solveB(input []string) string {
	return strconv.Itoa(makePattern(strings.Join(input, "")).B)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "4", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
