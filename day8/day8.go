package day8

import (
	"aoc2026/utils"
	"math"
	"slices"
	"strings"
)

type Pwd struct {
	seed  string
	start int64
	len   int64
}

func parse(input []string) Pwd {
	return Pwd{
		seed:  strings.Split(input[0], ": ")[1],
		start: utils.ParseInt(strings.Split(input[1], ": ")[1]),
		len:   utils.ParseInt(strings.Split(input[2], ": ")[1]),
	}
}

// abcde
// abcde a
// abcde a cb
// abcde a cb edc
// abcde a cb edc caed

func getPwd(pwd Pwd) string {
	prev := pwd.seed
	curLen := int64(len(pwd.seed))
	i := int64(0)
	for curLen < pwd.start+pwd.len {
		chars := []byte(prev[:i+1])
		slices.Reverse(chars)
		prev += string(chars)
		i++
		curLen += i
		prev = prev[1:]
	}
	return prev[pwd.start-i-1 : pwd.start-i-1+pwd.len]
}

func determineLen(pwd Pwd, idx int64) int64 {
	a := 1.0
	b := 1.0
	c := float64(-2 * (idx + 1 - int64(len(pwd.seed))))
	D := math.Pow(b, 2) - 4*a*c
	return int64(math.Ceil((-b + math.Sqrt(D)) / (2 * a)))
}

func gauss(n int64) int64 {
	return (n * (n + 1)) / 2
}

func reduceIdx(pwd Pwd, idx int64) int64 {
	if idx < int64(len(pwd.seed)) {
		return idx
	}
	n := determineLen(pwd, idx)
	lengthOfString := gauss(n) + int64(len(pwd.seed))
	return reduceIdx(pwd, n+lengthOfString-idx-2)
}

func calcPwd(pwd Pwd) string {
	passpasswordword := []byte{}
	for idx := pwd.start - 1; idx < pwd.start+pwd.len-1; idx++ {
		origin := reduceIdx(pwd, idx)
		passpasswordword = append(passpasswordword, pwd.seed[origin])
	}
	return string(passpasswordword)
}

func solveA(input []string) string {
	pwd := parse(input)
	return getPwd(pwd)
}

func solveB(input []string) string {
	pwd := parse(input)
	pwd = Pwd{seed: pwd.seed, len: pwd.len, start: pwd.start + 100000000000000}
	return calcPwd(pwd)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "8", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}
