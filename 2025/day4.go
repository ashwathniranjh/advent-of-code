package main

import (
	"fmt"
)

type pair struct {
	row int
	col int
}

func solveDay4(mat [][]rune, flag bool) int {
	r := len(mat)
	c := len(mat[0])
	pairs := []pair{
		{row: -1, col: 0},
		{row: 1, col: 0},
		{row: 0, col: -1},
		{row: 0, col: 1},
		{row: -1, col: -1},
		{row: -1, col: 1},
		{row: 1, col: -1},
		{row: 1, col: 1},
	}
	var ans int
	x := 1
	for {
		temp := 0
		for i := 0; i < r; i++ {
			for j := 0; j < c; j++ {
				neighbours := 0
				if mat[i][j] == '@' {
					for k := 0; k < len(pairs); k++ {
						_i := i + pairs[k].row
						_j := j + pairs[k].col
						if (_i >= 0 && _i < r) && (_j >= 0 && _j < c) && (mat[_i][_j] == '@') {
							neighbours++
						}
					}
					if neighbours < 4 {
						//fmt.Print(i, j, "\n")
						if flag == true {
							mat[i][j] = '.'
						}
						temp++
					}
				}
			}
		}
		ans += temp
		x++
		if flag == false || temp == 0 {
			break
		}

	}
	return ans
}

func day4() {
	fmt.Println("aoc2025-day4")
	var ans1, ans2 int
	lines, err := fileparser("./day4.txt")
	if err != nil {
		fmt.Print(err)
	}
	mat := make([][]rune, len(lines))
	for i, line := range lines {
		mat[i] = []rune(line)
	}
	ans1 = solveDay4(mat, false)
	ans2 = solveDay4(mat, true)
	fmt.Printf("ans1 : %d\n", ans1)
	fmt.Printf("ans1 : %d\n", ans2)
}
