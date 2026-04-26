package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

func day12() {
	fmt.Println("aoc2025-day12")
	lines, err := fileparser("./day12.txt")
	if err != nil {
		fmt.Print(err)
	}
	// fmt.Println(lines)
	sizes := make([]int, 0, 6)
	for start := 1; start < 27; start += 5 {
		count := 0
		for _, line := range lines[start : start+3] {
			count += strings.Count(line, "#")
		}
		sizes = append(sizes, count)
	}
	fmt.Println(sizes)
	ans1 := 0
	closestCall := math.MaxInt32
	var totalAreaOfCC int
	re := regexp.MustCompile(`x|: | `)

	for _, line := range lines[30:] {
		parts := re.Split(line, -1)

		arr := make([]int, 0, len(parts))

		for _, p := range parts {
			if p == "" {
				continue
			}
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil {
				continue // or handle error explicitly
			}
			arr = append(arr, n)
		}

		totalArea := arr[0] * arr[1]

		combinedShapesArea := 0
		for i := 0; i < 6; i++ {
			combinedShapesArea += arr[i+2] * sizes[i]
		}

		remainingArea := totalArea - combinedShapesArea
		if remainingArea >= 0 {
			ans1++
			if remainingArea < closestCall {
				closestCall = remainingArea
				totalAreaOfCC = totalArea
			}
		}
	}
	fmt.Println(ans1)
	fmt.Println(totalAreaOfCC)
}
