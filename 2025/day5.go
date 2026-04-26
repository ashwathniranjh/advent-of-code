package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func mergeOverlappingRanges(ranges [][]int64) ([][]int64, int64) {
	n := len(ranges)
	var ans1 [][]int64
	var ans2 int64
	slices.SortFunc(ranges, func(i, j []int64) int {
		if i[0] < j[0] {
			return -1
		} else if i[0] == j[0] {
			return 0
		} else {
			return 1
		}
	})
	for i := 0; i < n; i++ {

		sl := ranges[i][0]
		gr := ranges[i][1]
		for i < n && gr >= ranges[i][0] {
			sl = min(sl, ranges[i][0])
			gr = max(gr, ranges[i][1])
			i++
		}
		ans1 = append(ans1, []int64{sl, gr})
		ans2 += (gr - sl + 1)
		i--
		// fmt.Printf("%d, %d\n", sl, gr)
	}
	return ans1, ans2
}

func day5() {
	fmt.Println("aoc2025-day5")
	var ans1, ans2 int64
	lines, err := fileparser("./day5.txt")
	if err != nil {
		fmt.Print(err)
	}
	var ranges [][]int64
	var ids []int64
	flag := false
	for _, line := range lines {
		if line == "" {
			flag = true
			continue
		}
		if flag == false {
			start, end, _ := strings.Cut(line, "-")
			num1, err1 := strconv.ParseInt(start, 10, 64)
			num2, err2 := strconv.ParseInt(end, 10, 64)
			if err1 != nil {
				fmt.Print(fmt.Errorf("error: %w", err1))
			}
			if err2 != nil {
				fmt.Print(fmt.Errorf("error: %w", err2))
			}
			ranges = append(ranges, []int64{num1, num2})
		} else {
			num, err := strconv.ParseInt(line, 10, 64)
			if err != nil {
				fmt.Print(fmt.Errorf("error: %w", err))
			}
			ids = append(ids, num)
		}
	}

	ranges, ans2 = mergeOverlappingRanges(ranges)

	for _, id := range ids {
		l := 0
		r := len(ranges) - 1
		for l <= r {
			m := (l + r) / 2
			if ranges[m][0] <= id && id <= ranges[m][1] {
				ans1++
				break
			} else if ranges[m][0] > id {
				r = m - 1
			} else {
				l = m + 1
			}
		}
	}

	fmt.Printf("ans1 : %d\n", ans1)
	fmt.Printf("ans2 : %d\n", ans2)
}
