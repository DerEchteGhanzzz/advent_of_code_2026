package day1

import (
	"aoc2026/utils"
	"sort"
	"strconv"
)

type Pair[T, U any] struct {
	A T
	B U
}

func sortMap(intMap map[int64]int64, ascending bool) []Pair[int64, int64] {
	var ss []Pair[int64, int64]
	for k, v := range intMap {
		ss = append(ss, Pair[int64, int64]{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		if ascending {
			return ss[i].B > ss[j].B
		}
		return ss[i].B < ss[j].B
	})
	return ss
}

func multiplyKeys(a Pair[int64, int64], acc int64) int64 {
	return a.A * acc
}

func solveA(input []string) string {
	var ids = utils.Map(input, utils.ParseInt)
	var freqs = utils.Freqs(ids)
	var sorted = sortMap(freqs, false)
	var result = utils.Fold(utils.Take(sorted, 3), 1, multiplyKeys)
	return strconv.FormatInt(result, 10)
}

func solveB(input []string) string {
	var ids = utils.Map(input, utils.ParseInt)
	var freqs = utils.Freqs(ids)
	var sorted = sortMap(freqs, true)
	var result = utils.Fold(utils.Take(sorted, 3), 1, multiplyKeys)
	return strconv.FormatInt(result, 10)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "1", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
