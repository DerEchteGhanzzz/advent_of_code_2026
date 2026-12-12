package day11

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func opToMul(op string) int {
	if op == " + " || op == " < " {
		return 1
	}
	return -1
}

func makeFunctions(input []string) [](func(int) int) {
	program := [](func(int) int){}
	for _, line := range input {
		rhs := strings.Split(line, " = ")[1]
		parts := strings.Split(rhs, " if ")
		formula := parts[0]

		splitCondition := ""
		if strings.Contains(formula, " + ") {
			splitCondition = " + "
		} else if strings.Contains(formula, " - ") {
			splitCondition = " - "
		}
		f := func(acc int) int { panic("not set") }
		args := strings.Split(formula, splitCondition)

		op := opToMul(splitCondition)
		if args[0] == "acc" {
			a, _ := strconv.Atoi(args[1])
			f = func(acc int) int { return acc + op*a }
		} else {
			a, _ := strconv.Atoi(args[0])
			f = func(acc int) int { return a + op*acc }
		}

		if len(parts) == 1 {
			program = append(program, f)
			continue
		}
		condition := parts[1]
		if strings.Contains(condition, " < ") {
			splitCondition = " < "
		} else if strings.Contains(condition, " > ") {
			splitCondition = " > "
		}
		argsCond := strings.Split(condition, splitCondition)
		condOp := opToMul(splitCondition)
		c := func(int) int { panic("not set") }
		if argsCond[0] == "acc" {
			a, _ := strconv.Atoi(argsCond[1])
			c = func(acc int) int {
				if condOp*acc < condOp*a {
					return f(acc)
				}
				return acc
			}
		} else {
			a, _ := strconv.Atoi(argsCond[0])
			c = func(acc int) int {
				if condOp*a < condOp*acc {
					return f(acc)
				}
				return acc
			}
		}
		program = append(program, c)
	}
	return program
}

type Range struct {
	b int
	e int
}

func add(r Range, a int) Range {
	return Range{r.b + a, r.e + a}
}

func abs(n int) int {
	if n > 0 {
		return 1
	}
	if n == 0 {
		return 0
	}
	return -1
}

// -5 --- 8
// -8 --- 5
//  +1    +1
// -7 --- 6

// -5 --- -3
//  3 ---  5
//  + 1
//  4 ---  6

//  4 ---  6
// -5 --- -3

// -11 ---  9
//  -9 --- 11
//  +1     +1

func sign(a int) int {
	if a == 0 {
		return 0
	}
	if a < 0 {
		return -1
	}
	return 1
}

func mul(r Range, a int) Range {
	if a < 0 {
		return Range{r.e*a + 1, r.b*a + 1}
	}
	return Range{r.b * a, r.e * a}
}

func contains(r Range, a int) bool {
	return r.b <= a && a < r.e
}

func splitLeft(r Range, a int) []Range {
	newRange := Range{r.b, min(a, r.e)}
	if length(newRange) <= 0 {
		return []Range{}
	}
	return []Range{newRange}
}

func splitRight(r Range, a int) []Range {
	newRange := Range{max(r.b, a+1), r.e}
	if length(newRange) <= 0 {
		return []Range{}
	}
	return []Range{newRange}
}

func revMakeFunctions(input []string) ([](func(Range) []Range), []string) {
	program := [](func(Range) []Range){}
	lines := []string{}
	for _, line := range slices.Backward(input) {
		lines = append(lines, line)
		rhs := strings.Split(line, " = ")[1]
		parts := strings.Split(rhs, " if ")
		formula := parts[0]

		splitCondition := ""
		if strings.Contains(formula, " + ") {
			splitCondition = " + "
		} else if strings.Contains(formula, " - ") {
			splitCondition = " - "
		}
		f := func(acc Range) []Range { panic("not set") }
		args := strings.Split(formula, splitCondition)

		op := opToMul(splitCondition)
		// a1 = a - 1
		// a  = a1 + 1
		// a1 = 1 - a
		// a  = -1(a1 - 1)
		if args[0] == "acc" {
			a, _ := strconv.Atoi(args[1])
			f = func(ans Range) []Range {
				return []Range{add(ans, op*-1*a)}
			}
		} else {
			a, _ := strconv.Atoi(args[0])
			f = func(ans Range) []Range {
				return []Range{mul(add(ans, -1*a), op)}
			}
		}

		if len(parts) == 1 {
			program = append(program, f)
			continue
		}
		condition := parts[1]
		if strings.Contains(condition, " < ") {
			splitCondition = " < "
		} else if strings.Contains(condition, " > ") {
			splitCondition = " > "
		}
		argsCond := strings.Split(condition, splitCondition)
		condOp := opToMul(splitCondition)
		if condOp == -1 {
			slices.Reverse(argsCond)
		}

		c := func(Range) []Range { panic("not set") }
		if argsCond[0] == "acc" {
			n, err := strconv.Atoi(argsCond[1])
			if err != nil {
				panic(err)
			}
			c = func(output Range) []Range {
				inputApply := f(Range{output.b, output.e})
				inputApplySplit := splitLeft(inputApply[0], n)
				inputNotApplySplit := splitRight(output, n-1)
				ranges := []Range{}
				ranges = append(ranges, inputApplySplit...)
				ranges = append(ranges, inputNotApplySplit...)
				return ranges
			}
		} else {
			n, err := strconv.Atoi(argsCond[0])
			if err != nil {
				panic(err)
			}
			c = func(output Range) []Range {
				inputApply := f(Range{output.b, output.e})
				inputApplySplit := splitRight(inputApply[0], n)
				inputNotApplySplit := splitLeft(output, n+1)

				ranges := []Range{}
				ranges = append(ranges, inputApplySplit...)
				ranges = append(ranges, inputNotApplySplit...)
				return ranges
			}
		}
		program = append(program, c)
	}
	return program, lines
}

func length(r Range) int {
	return r.e - r.b
}

func combineRanges(ranges []Range) []Range {
	slices.SortFunc(ranges, func(a Range, b Range) int { return a.b - b.b })
	if len(ranges) == 0 {
		return []Range{}
	}
	combined := []Range{ranges[0]}
	for _, acc := range ranges[1:] {
		if contains(combined[len(combined)-1], acc.e-1) {
			continue
		}

		if contains(acc, combined[len(combined)-1].e) {
			combined[len(combined)-1] = Range{combined[len(combined)-1].b, acc.e}
			continue
		}
		combined = append(combined, acc)
	}
	return combined
}

func runRevProgram(input []string, revProgram [](func(Range) []Range), idx int, currents []Range) []Range {
	if idx == len(revProgram) {
		return currents
	}

	results := []Range{}
	for _, current := range currents {
		if length(current) == 0 {
			return []Range{}
		}
		if length(current) < 0 {
			panic("not a valid range")
		}
		results = append(results, revProgram[idx](current)...)
	}
	combined := combineRanges(results)
	return runRevProgram(input, revProgram, idx+1, combined)
}

func solveA(input []string) string {
	program := makeFunctions(input)
	acc := 0
	for _, f := range program {
		acc = f(acc)
	}
	return strconv.Itoa(acc)
}

func parseAndSolve(input []string, start Range) []Range {
	revProgram, lines := revMakeFunctions(input)
	return runRevProgram(lines, revProgram, 0, []Range{start})
}

func solveB(input []string) string {
	// testAdd()
	// testIf()
	results := parseAndSolve(input, Range{2026, 2027})
	total := 0
	for _, r := range results {
		total += length(r)
	}
	return strconv.Itoa(total)
}

func Solve() (string, func([]string) string, func([]string) string) {
	return "11", func(input []string) string { return solveA(input) }, func(input []string) string { return solveB(input) }
}

// testing

func testAdd() {
	programsList := [][]string{
		{"acc = acc + 2"},
		{"acc = acc + -2"},
		{"acc = acc - 2"},
		{"acc = 2 + acc"},
		{"acc = 2 - acc"},
	}
	inputsList := []Range{
		{-10, 10},
		{-10, 10},
		{-10, 10},
		{-10, 10},
		{-10, 10},
		{-10, 10},
	}
	for idx := range programsList {
		input := inputsList[idx]
		fmt.Println("Testing", idx, input, programsList[idx])
		result := parseAndSolve(programsList[idx], input)
		program := makeFunctions(programsList[idx])

		fmt.Println("Results", result)
		for rIdx, r := range result {
			accBegin1 := r.b
			accEnd1 := r.e - 1
			if strings.Contains(programsList[idx][0], " - acc") {
				accBegin1 = r.e - 1
				accEnd1 = r.b
			}
			accBegin := accBegin1
			accEnd := accEnd1
			for _, f := range program {
				accBegin = f(accBegin)
			}
			for _, f := range program {
				accEnd = f(accEnd)
			}
			if input.b != accBegin {
				panic(fmt.Sprint("begin: ", rIdx, " test ", idx, " failed: ", programsList[idx], inputsList[idx].b, " -> ", r.b, " but ", accBegin1, " -> ", accBegin))
			}
			if input.e-1 != accEnd {
				panic(fmt.Sprint("end: ", rIdx, " test ", idx, " failed: ", programsList[idx], inputsList[idx].e-1, " -> ", r.e-1, " but ", accEnd1, " -> ", accEnd))
			}
			fmt.Println(idx, "success")
		}

	}
}

func testIf() {
	fmt.Println("##########")
	fmt.Println("### if ###")
	fmt.Println("##########")
	programsList := [][]string{
		{"acc = acc + 50 if acc < 0"},
		{"acc = acc + 50 if 0 > acc"},
		{"acc = acc + 50 if acc > 0"},
		{"acc = acc + 50 if 0 < acc"},
	}
	inputsList := []Range{
		{-10, 10},
		{-10, 10},
		{-10, 10},
		{-10, 10},
	}
	for idx := range programsList {
		input := inputsList[idx]
		fmt.Println("Testing", idx, input, programsList[idx])
		result := parseAndSolve(programsList[idx], input)
		program := makeFunctions(programsList[idx])

		fmt.Println("Results", result)

		for _, r := range result {
			for i := r.b; i < r.e; i++ {
				if !contains(input, program[0](i)) {
					panic(fmt.Sprint("Input ", i, " was mapped incorrectly!"))
				}
			}
		}
		fmt.Println(idx, "success")

	}
}
