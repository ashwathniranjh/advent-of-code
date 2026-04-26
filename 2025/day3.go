package main

import (
	"fmt"
	"slices"
)

func solver(nums []int, digits int) uint64 {
	var bignum uint64
	for i := range digits {
		endsec := (digits - i - 1)
		maxdig := slices.Max(nums[:len(nums)-endsec])
		idx := slices.Index(nums[:len(nums)-endsec], maxdig)
		bignum = bignum*10 + uint64(maxdig)
		nums = nums[idx+1:]
	}
	return bignum
}

func day3() {
	fmt.Println("aoc2025-day3")
	var ans1 int
	var ans2 uint64
	lines, err := fileparser("./day3.txt")
	if err != nil {
		fmt.Print(err)
	}

	for _, line := range lines {
		nums := make([]int, len(line))
		for i, ch := range line {
			nums[i] = int(ch - '0')
		}

		ans1 += int(solver(nums, 2))
		ans2 += solver(nums, 12)
	}
	fmt.Printf("ans1 : %d\n", ans1)
	fmt.Printf("ans2 : %d", ans2)
}
