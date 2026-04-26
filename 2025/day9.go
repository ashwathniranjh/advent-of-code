package main

import (
	"fmt"
	"strconv"
	"strings"
)

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
func area(a [2]int64, b [2]int64) int64 {
	width := abs(a[0]-b[0]) + 1
	length := abs(a[1]-b[1]) + 1
	area := width * length
	return area
}

func day9pt1(coords [][2]int64, m int) int64 {
	ans1 := int64(0)
	for i := 0; i < m; i++ {
		for j := (i + 1); j < m; j++ {
			temp := area(coords[i], coords[j])
			if temp > ans1 {
				ans1 = temp
			}
		}
	}
	return ans1
}

func day9pt2(coords [][2]int64, m int) int64 {
	coordMap := make(map[[2]int64]bool)
	for i, coord := range coords {
		nextCoord := coords[((i + 1) % m)]
		coordMap[coord] = true
		coordMap[nextCoord] = true
		if coord[1] == nextCoord[1] {
			for j := min(coord[0], nextCoord[0]) + 1; j < max(coord[0], nextCoord[0]); j++ {
				coordMap[[2]int64{j, coord[1]}] = true
			}
		} else {
			for j := min(coord[1], nextCoord[1]) + 1; j < max(coord[1], nextCoord[1]); j++ {
				coordMap[[2]int64{coord[0], j}] = true
			}
		}
	}
	ans2 := int64(0)
	for i := 0; i < m; i++ {
		for j := (i + 1); j < m; j++ {
			temp := area(coords[i], coords[j])
			if temp <= ans2 {
				continue
			}
			minx := min(coords[i][0], coords[j][0])
			maxx := max(coords[i][0], coords[j][0])
			miny := min(coords[i][1], coords[j][1])
			maxy := max(coords[i][1], coords[j][1])
			conflict := false
			for k := range coordMap {
				if (minx < k[0] && k[0] < maxx) && (miny < k[1] && k[1] < maxy) {
					conflict = true
					break
				}
			}
			if !conflict {
				ans2 = temp
			}
		}
	}
	return ans2
}

func day9() {
	fmt.Println("aoc2025-day9")
	lines, err := fileparser("./day9.txt")
	if err != nil {
		fmt.Print(err)
	}
	m := len(lines)
	coords := make([][2]int64, m)
	for i, line := range lines {
		cds := strings.Split(line, ",")
		x, err1 := strconv.ParseInt(cds[1], 10, 64)
		if err1 != nil {
			fmt.Println(err1)
		}
		y, err2 := strconv.ParseInt(cds[0], 10, 64)
		if err2 != nil {
			fmt.Println(err2)
		}
		coords[i][0] = x
		coords[i][1] = y
	}
	fmt.Println(day9pt1(coords, m))
	fmt.Println(day9pt2(coords, m))
}
