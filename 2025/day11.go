package main

import (
	"fmt"
	"strings"
)

func totalPaths(adjList map[string][]string, curr string, visited map[string]bool, ans *int) int {
	if curr == "out" {
		*ans++
	}
	if visited[curr] == true {
		return 0
	}
	visited[curr] = true
	for _, node := range adjList[curr] {
		totalPaths(adjList, node, visited, ans)
	}
	visited[curr] = false
	return *ans
}

func buildRevAdjList(adj map[string][]string) map[string][]string {
	rev := make(map[string][]string)
	for u, nbrs := range adj {
		if _, ok := rev[u]; !ok {
			rev[u] = []string{}
		}
		for _, v := range nbrs {
			rev[v] = append(rev[v], u)
		}
	}
	return rev
}

func canReachTarget(rev map[string][]string, target string) map[string]bool {
	reachable := map[string]bool{target: true}
	stack := []string{target}

	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		for _, prev := range rev[n] {
			if reachable[prev] {
				continue
			}
			reachable[prev] = true
			stack = append(stack, prev)
		}
	}
	return reachable
}

type stateKey struct {
	node    string
	seenDac bool
	seenFft bool
}

func totalPathsWDacandFft(adjList map[string][]string, curr string, visited map[string]bool, canReachOut map[string]bool, canReachDac map[string]bool, canReachFft map[string]bool, ans *int, memo map[stateKey]int64) int64 {
	if visited[curr] == true {
		return 0
	}

	visited[curr] = true
	defer func() { visited[curr] = false }()
	seenDac := visited["dac"]
	seenFft := visited["fft"]

	if curr == "out" {
		if visited["dac"] == true && visited["fft"] == true {
			return 1
		} else {
			return 0
		}
	}
	if !canReachOut[curr] {
		return 0
	}
	if !seenDac && !canReachDac[curr] {
		return 0
	}
	if !seenFft && !canReachFft[curr] {
		return 0
	}

	key := stateKey{node: curr, seenDac: seenDac, seenFft: seenFft}
	if v, ok := memo[key]; ok {
		return v
	}
	total := int64(0)
	for _, node := range adjList[curr] {
		total += totalPathsWDacandFft(adjList, node, visited, canReachOut, canReachDac, canReachFft, ans, memo)
	}
	memo[key] = total
	return total
}

func buildAdjList(lines []string) map[string][]string {
	adj := make(map[string][]string)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.Fields(parts[1])
		adj[key] = append(adj[key], value...)
	}
	return adj
}

func day11() {
	fmt.Println("aoc2025-day11")
	lines, err := fileparser("./day11.txt")
	if err != nil {
		fmt.Print(err)
	}
	// fmt.Println(lines)
	adjList := buildAdjList(lines)
	// ans1 := 0
	ans2 := 0
	visited := make(map[string]bool)
	rev := buildRevAdjList(adjList)
	// fmt.Println("total no of paths: %n", totalPaths(adjList, "you", visited, &ans1))
	canReachOut := canReachTarget(rev, "out")
	canReachDac := canReachTarget(rev, "dac")
	canReachFft := canReachTarget(rev, "fft")
	memo := make(map[stateKey]int64)

	fmt.Println("total no of paths with dac and fft: ", totalPathsWDacandFft(adjList, "svr", visited, canReachOut, canReachDac, canReachFft, &ans2, memo))

}
