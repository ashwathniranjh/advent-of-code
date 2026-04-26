package main

import (
	"container/heap"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type dist struct {
	start int
	end   int
	dist  float64
}

type MinHeap []dist

func (h MinHeap) Len() int { return len(h) }

func (h MinHeap) Less(i, j int) bool {
	return h[i].dist < h[j].dist // min-heap based on dist
}

func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MinHeap) Push(x interface{}) {
	*h = append(*h, x.(dist))
}

func (h *MinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// ------

type Set map[int]struct{}

func contains(s Set, v int) bool {
	_, ok := s[v]
	return ok
}

func addPair(groups []Set, a, b int) []Set {
	merged := Set{
		a: struct{}{},
		b: struct{}{},
	}

	changed := true
	for changed {
		changed = false
		out := make([]Set, 0, len(groups))

		for _, s := range groups {
			overlap := false
			for v := range s {
				if contains(merged, v) {
					overlap = true
					break
				}
			}

			if overlap {
				for v := range s {
					merged[v] = struct{}{}
				}
				changed = true
			} else {
				out = append(out, s)
			}
		}

		groups = out
	}

	return append(groups, merged)
}

// ----

func productTop3(sets []Set) int {
	a, b, c := 0, 0, 0 // top 3 sizes

	for _, s := range sets {
		size := len(s)

		if size > a {
			a, b, c = size, a, b
		} else if size > b {
			b, c = size, b
		} else if size > c {
			c = size
		}
	}

	return a * b * c
}

func calcDist(a []int, b []int) float64 {
	dx := float64(b[0] - a[0])
	dy := float64(b[1] - a[1])
	dz := float64(b[2] - a[2])
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func day8() {
	fmt.Println("aoc2025-day8")
	lines, err := fileparser("./day8.txt")
	if err != nil {
		fmt.Print(err)
	}
	var coords [][]int
	for _, line := range lines {
		nums := strings.SplitSeq(line, ",")
		var coord []int
		for n := range nums {
			c, err1 := strconv.ParseInt(n, 10, 32)
			if err1 != nil {
				fmt.Print(fmt.Errorf("error: %w", err1))
			}
			coord = append(coord, int(c))
		}
		coords = append(coords, coord)
	}
	m := len(coords)
	dists := &MinHeap{}
	heap.Init(dists)
	for i := 0; i < m; i++ {
		for j := (i + 1); j < m; j++ {
			var t dist
			t.start = i
			t.end = j
			t.dist = calcDist(coords[i], coords[j])
			heap.Push(dists, t)
		}
	}

	copyHeap := make(MinHeap, len(*dists))
	copy(copyHeap, *dists)
	heap.Init(&copyHeap)

	groups := []Set{}
	for i := 0; i < 1000; i++ {
		item := heap.Pop(dists).(dist)
		groups = addPair(groups, item.start, item.end)
	}
	fmt.Println(productTop3(groups))

	groups2 := []Set{}

	for copyHeap.Len() >= 0 {
		item := heap.Pop(&copyHeap).(dist)
		groups2 = addPair(groups2, item.start, item.end)
		if len(groups2) == 1 && len(groups2[0]) == len(coords) {
			fmt.Println(coords[item.start][0] * coords[item.end][0])
			break
		}
	}
}
