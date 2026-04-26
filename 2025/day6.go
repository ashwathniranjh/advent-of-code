package main

import (
	"fmt"
	"strconv"
	"strings"
)

func day6pt1(lines []string) int64 {
	var ans1 int64
	var nums [][]int
	var ops []string
	for a, line := range lines {
		snums := strings.Fields(line)
		if a == len(lines)-1 {
			ops = snums
			break
		}
		vec := make([]int, len(snums))
		for i, s := range snums {
			n, err := strconv.ParseInt(s, 10, 32)
			if err != nil {
				fmt.Print(fmt.Errorf("error: %w", err))
			}
			vec[i] = int(n)
		}
		nums = append(nums, vec)
	}

	m := len(nums)
	n := len(nums[0])
	// fmt.Print(m, n)
	for j := 0; j < n; j++ {
		var temp int64
		if ops[j] == "+" {
			temp = 0
		} else {
			temp = 1
		}
		for i := m - 1; i >= 0; i-- {
			switch ops[j] {
			case "+":
				temp += int64(nums[i][j])
			case "*":
				temp *= int64(nums[i][j])
			}
		}
		fmt.Print(temp, "\n")
		ans1 += int64(temp)
	}
	return ans1
}
func day6pt2(lines []string) int64 {
	var ans2 int64
	var problems [][][]rune
	mat := make([][]rune, len(lines)-1)
	ops := strings.Fields(lines[len(lines)-1])
	for a, line := range lines {
		if a == len(lines)-1 {
			break
		}
		mat[a] = []rune(line)
	}
	var start int
	for j := 0; j < len(mat[0]); j++ {
		temps := 0
		for i := 0; i < len(mat); i++ {
			if mat[i][j] == ' ' {
				temps++
			}
		}
		if temps == len(mat) {
			var temp [][]rune
			for _, k := range mat {
				temp = append(temp, k[start:j])
			}
			problems = append(problems, temp)
			start = j + 1
		}
	}

	for a := range problems {
		var acttemp int64
		if ops[a] == "*" {
			acttemp = 1
		}
		fmt.Println(problems[a][0])
		for j := 0; j < len(problems[a][0]); j++ {
			var temp int64
			for i := 0; i < len(problems[i]); i++ {
				if problems[a][i][j] == ' ' {
					continue
				}
				temp = int64(temp*10) + int64(problems[a][i][j]-'0')
			}
			switch ops[a] {
			case "*":
				acttemp *= temp
			case "+":
				acttemp += temp
			}
		}
		ans2 += acttemp
	}
	return ans2
}
func day6() {
	fmt.Println("aoc2025-day6")
	lines, err := fileparser("./day6.txt")
	if err != nil {
		fmt.Print(err)
	}

	// fmt.Printf("ans1 : %d\n", day6pt1(lines))
	fmt.Printf("ans2 : %d\n", day6pt2(lines))
}
