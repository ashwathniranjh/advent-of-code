package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Augmented matrix: rows=counters, cols=buttons+1 (last col = target)
func buildMatrix(buttons [][]int, targets []int) [][]int {
	n := len(targets)
	m := len(buttons)
	mat := make([][]int, n)
	for i := range mat {
		mat[i] = make([]int, m+1)
		mat[i][m] = targets[i]
	}
	for j, btn := range buttons {
		for _, counter := range btn {
			mat[counter][j] = 1
		}
	}
	return mat
}

// Integer gaussian elimination (no fractions)
// Uses: row[i] = row[i]*pivot - row[pivot]*row[i][col]
func gaussianElim(mat [][]int) ([][]int, []int) {
	n := len(mat)
	m := len(mat[0]) - 1       // num buttons
	pivotCol := make([]int, n) // pivotCol[row] = which col is pivot for that row
	for i := range pivotCol {
		pivotCol[i] = -1
	}

	row := 0
	for col := 0; col < m && row < n; col++ {
		// find pivot
		found := -1
		for r := row; r < n; r++ {
			if mat[r][col] != 0 {
				found = r
				break
			}
		}
		if found == -1 {
			continue // free variable
		}
		mat[row], mat[found] = mat[found], mat[row]
		pivotCol[row] = col

		// eliminate all other rows
		for r := 0; r < n; r++ {
			if r == row || mat[r][col] == 0 {
				continue
			}
			// mat[r] = mat[r]*mat[row][col] - mat[row]*mat[r][col]
			factor := mat[r][col]
			pivot := mat[row][col]
			for c := 0; c <= m; c++ {
				mat[r][c] = mat[r][c]*pivot - mat[row][c]*factor
			}
		}
		row++
	}
	return mat, pivotCol
}

// Returns which button indices are free variables
func getFreeVars(pivotCols []int, m int) []int {
	pivotSet := make(map[int]bool)
	for _, c := range pivotCols {
		if c != -1 {
			pivotSet[c] = true
		}
	}
	free := []int{}
	for j := 0; j < m; j++ {
		if !pivotSet[j] {
			free = append(free, j)
		}
	}
	return free
}

// Given free variable values, solve for pivot variables
// Returns x[] or nil if infeasible
func solveForPivots(mat [][]int, pivotCols []int, freeVars []int, freeVals []int, m int) []int {
	// map free var index -> value
	freeMap := make(map[int]int)
	for i, j := range freeVars {
		freeMap[j] = freeVals[i]
	}

	x := make([]int, m)
	for i, j := range freeVars {
		x[j] = freeVals[i]
	}

	n := len(mat)
	for r := n - 1; r >= 0; r-- {
		pc := pivotCols[r]
		if pc == -1 {
			continue
		}
		// mat[r][pc] * x[pc] + sum(mat[r][j]*x[j] for j!=pc) = mat[r][m]
		rhs := mat[r][m]
		for j := 0; j < m; j++ {
			if j == pc {
				continue
			}
			rhs -= mat[r][j] * x[j]
		}
		// rhs must be divisible by mat[r][pc]
		if mat[r][pc] == 0 {
			if rhs != 0 {
				return nil // infeasible
			}
			continue
		}
		if rhs%mat[r][pc] != 0 {
			return nil // not integer solution
		}
		x[pc] = rhs / mat[r][pc]
		if x[pc] < 0 {
			return nil // invalid
		}
	}
	return x
}

func solveMinPresses(buttons [][]int, targets []int) int {
	m := len(buttons)
	mat := buildMatrix(buttons, targets)
	mat, pivotCols := gaussianElim(mat)
	freeVars := getFreeVars(pivotCols, m)

	// Find upper bounds for free variables from targets
	maxVal := 0
	for _, t := range targets {
		if t > maxVal {
			maxVal = t
		}
	}

	best := math.MaxInt

	// Enumerate free variable combinations
	var enumerate func(idx int, vals []int)
	enumerate = func(idx int, vals []int) {
		if idx == len(freeVars) {
			x := solveForPivots(mat, pivotCols, freeVars, vals, m)
			if x == nil {
				return
			}
			sum := 0
			for _, v := range x {
				sum += v
			}
			if sum < best {
				best = sum
			}
			return
		}
		for v := 0; v <= maxVal; v++ {
			enumerate(idx+1, append(vals, v))
		}
	}

	enumerate(0, []int{})
	return best
}

func parseCSVInts(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))

	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func recurse(startStr string, endStr string, paren2D [][]int, i int, currbuttonpresses int, minbuttonpresses *int) {
	if i >= len(paren2D) {
		return
	}
	if currbuttonpresses+1 >= *minbuttonpresses {
		return
	}
	recurse(startStr, endStr, paren2D, i+1, currbuttonpresses, minbuttonpresses)
	for _, idx := range paren2D[i] {
		s := []rune(startStr)
		if s[idx] == '#' {
			s[idx] = '.'
		} else {
			s[idx] = '#'
		}
		startStr = string(s)
	}
	currbuttonpresses += 1
	if startStr == endStr {
		*minbuttonpresses = currbuttonpresses
		return
	}
	recurse(startStr, endStr, paren2D, i+1, currbuttonpresses, minbuttonpresses)
}

func day10() {
	fmt.Println("aoc2025-day10")
	lines, err := fileparser("./day10.txt")
	if err != nil {
		fmt.Print(err)
	}
	ans1 := 0
	ans2 := 0
	for _, s := range lines {
		// 1) Square brackets
		reSquare := regexp.MustCompile(`\[(.*?)\]`)
		squareMatch := reSquare.FindStringSubmatch(s)

		var squareVal string
		if len(squareMatch) > 1 {
			squareVal = squareMatch[1]
		}

		// 2) Parentheses -> [][]int
		reParen := regexp.MustCompile(`\((.*?)\)`)
		parenMatches := reParen.FindAllStringSubmatch(s, -1)

		paren2D := make([][]int, 0, len(parenMatches))
		for _, m := range parenMatches {
			if len(m) < 2 {
				continue
			}
			row, err := parseCSVInts(m[1])
			if err != nil {
				panic(err)
			}
			paren2D = append(paren2D, row)
		}

		// 3) Curly braces -> [][]int
		reCurly := regexp.MustCompile(`\{(.*?)\}`)
		curlyMatches := reCurly.FindAllStringSubmatch(s, -1)

		curly1D := make([]int, 0, len(curlyMatches))
		for _, m := range curlyMatches {
			if len(m) < 2 {
				continue
			}
			row, err := parseCSVInts(m[1])
			if err != nil {
				panic(err)
			}
			curly1D = row
		}

		startStr := strings.Repeat(".", len(squareVal))
		minbuttonpresses := math.MaxInt
		recurse(startStr, squareVal, paren2D, 0, 0, &minbuttonpresses)
		ans1 += minbuttonpresses
		ans2 += solveMinPresses(paren2D, curly1D)
	}
	fmt.Println("ans1: ", ans1)
	fmt.Println("ans 2 depends on gaussian elimination -> try to learn it sometime. current ver gpt'ed")
	fmt.Println("ans2: ", ans2)

}
