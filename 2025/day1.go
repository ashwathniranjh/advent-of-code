package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func day1() {
	fmt.Println("aoc2025 - day 1")
	file, err := os.Open("./day1.txt")
	if err != nil {
		fmt.Print(err)
	}
	defer file.Close()
	line := bufio.NewScanner(file)
	var totalLines int
	var rotations []int
	for line.Scan() {
		if err := line.Err(); err != nil {
			fmt.Println(err)
		}
		runes := []rune(line.Text())
		num, err := strconv.Atoi(string(runes[1:]))
		if err != nil {
			fmt.Println(err)
		}
		if runes[0] == 'R' {
			rotations = append(rotations, num)
		} else {
			rotations = append(rotations, -1*num)
		}
		totalLines++
	}
	prev := 50
	curr := 50
	var ans1 int
	var ans2 int
	for _, len := range rotations {
		curr += len
		if curr%100 == 0 {
			ans1++
		}
		prevh := int(math.Floor(float64(prev) / float64(100)))
		currh := int(math.Floor(float64(curr) / float64(100)))
		abs := int(math.Abs(float64(prevh - currh)))
		if prevh != currh {
			ans2 += abs
		}
		if len < 0 {
			if curr%100 == 0 {
				ans2++
			}
			if prev%100 == 0 {
				ans2--
			}
		}
		prev = curr
	}
	fmt.Printf("\nans1: %d\n", ans1)
	fmt.Printf("\nans2: %d\n", ans2)
}
