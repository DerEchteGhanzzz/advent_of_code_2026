package day8

import (
	"aoc2026/utils"
	"fmt"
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
	prevLen := 0
	curLen := int64(len(pwd.seed))
	i := int64(0)
	for curLen < pwd.start+pwd.len {
		chars := []byte(prev[:i+1])
		slices.Reverse(chars)
		prev += string(chars)
		fmt.Println(string(chars), prev)
		i++
		fmt.Println(curLen, curLen-int64(prevLen))
		prevLen = int(curLen)
		curLen += i
		prev = prev[1:]
	}
	return prev[pwd.start-i-1 : pwd.start-i-1+pwd.len]
}

func calcPwd(pwd Pwd) string {
	end := pwd.start + pwd.len - int64(len(pwd.seed))
	// 2 * end - 2 * start := n^2 + n
	// n ^ 2 + n(-2*end) = 0
	a := 1.0
	b := 1.0
	c := float64(-2 * end)
	D := math.Pow(b, 2) - 4*a*c
	n := math.Ceil((-b + math.Sqrt(D)) / (2 * a))

	

	fmt.Println(int64(n))

	return ""
}

func solveA(input []string) string {
	pwd := parse(input)
	calcPwd(pwd)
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
