package main

import (
	"fmt"
)

func day7pt1(m int, n int, i int, j int, runes [][]rune, seen [][]bool, ans *int) {
	if i < 0 || i >= m || j < 0 || j >= n {
		return
	}
	if seen[i][j] {
		return
	}
	seen[i][j] = true

	if runes[i][j] == '^' {
		*ans++
		day7pt1(m, n, i+1, j-1, runes, seen, ans)
		day7pt1(m, n, i+1, j+1, runes, seen, ans)
		return
	}

	day7pt1(m, n, i+1, j, runes, seen, ans)
}

func day7pt2(runes [][]rune) uint64 {
	m := len(runes)
	n := len(runes[0])

	ways := make([][]uint64, m)
	for i := range ways {
		ways[i] = make([]uint64, n)
	}

	start := n / 2
	ways[0][start] = 1

	ans := uint64(1)

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			c := ways[i][j]
			if c == 0 {
				continue
			}

			switch runes[i][j] {
			case '^':
				ans += c
				if i+1 < m {
					if j-1 >= 0 {
						ways[i+1][j-1] += c
					}
					if j+1 < n {
						ways[i+1][j+1] += c
					}
				}
			default:
				if i+1 < m {
					ways[i+1][j] += c
				}
			}
		}
	}

	return ans
}

func day7() {
	fmt.Println("aoc2025-day7")
	lines, err := fileparser("./day7.txt")
	if err != nil {
		fmt.Print(err)
	}
	m := len(lines)
	n := len(lines[0])
	start := (len(lines[0]) / 2)
	runes := make([][]rune, m)
	ans1 := 0
	for i, s := range lines {
		runes[i] = []rune(s)
	}
	seen := make([][]bool, m)
	for i := range seen {
		seen[i] = make([]bool, n)
	}
	tls := make([][]uint64, m)
	for i := range seen {
		tls[i] = make([]uint64, n)
	}
	day7pt1(m, n, 0, start, runes, seen, &ans1)

	fmt.Print("first pt ans:", ans1, "\n")
	fmt.Print("second pt ans:", day7pt2(runes), "\n")
}
