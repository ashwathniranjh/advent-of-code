package main

import (
	"fmt"
	"strconv"
	"strings"
)

func day2() {
	fmt.Println("aoc2025-day2")
	var ans1, ans2 uint64
	lines, err := fileparser("./day2.txt")
	if err != nil {
		fmt.Print(err)
	}
	for _, line := range lines {
		ranges := strings.SplitSeq(line, ",")
		for r := range ranges {
			befores, afters, found := strings.Cut(r, "-")
			if !found {
				fmt.Println("no hyphen in input")
			}
			start, err := strconv.ParseUint(befores, 10, 64)
			if err != nil {
				fmt.Println(err)
			}
			end, err := strconv.ParseUint(afters, 10, 64)
			if err != nil {
				fmt.Println(err)
			}
			for i := start; i <= end; i++ {
				seen := make(map[string]bool)
				currnum := strconv.FormatUint(i, 10)
				for idx := (len(currnum) / 2); idx >= 1; idx-- {
					re := (len(currnum) / idx)
					rep := strings.Repeat(currnum[:idx], re)
					if rep == currnum && !seen[rep] {
						seen[rep] = true
						if re == 2 {
							ans1 += i
						}
						ans2 += i
					}
				}
			}
		}
	}

	fmt.Println(ans1)
	fmt.Println(ans2)
}
