package day1

import (
	"aoc2026/utils"
	"sort"
	"strconv"
)

func sortMap(intMap map[int64]int64, ascending bool) []utils.Pair[int64, int64] {
	var ss []utils.Pair[int64, int64]
	for k, v := range intMap {
		ss = append(ss, utils.Pair[int64, int64]{A: k, B: v})
	}

	sort.Slice(ss, func(i, j int) bool {
		if ascending {
			return ss[i].B > ss[j].B
		}
		return ss[i].B < ss[j].B
	})
	return ss
}

func multiplyKeys(a utils.Pair[int64, int64], acc int64) int64 {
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
