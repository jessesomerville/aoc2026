package main

import (
	_ "embed"
	"fmt"
)

//go:embed input
var input string

func main() {
	part1()
	part2()
}

func part1() {
	track := "roygbv"
	total := 0
	for _, ins := range input {
		if ins < 'a' || ins > 'z' {
			continue
		}
		total++
		for rune(track[total%6]) != ins {
			total++
		}
	}
	fmt.Println(total)
}

func part2() {
	counts := make(map[rune]int)
	for _, ins := range input {
		if ins < 'a' || ins > 'z' {
			continue
		}
		counts[ins]++
	}

	total := 0
	prev := 'r'
	for _, r := range "rvbgyo" {
		n, ok := counts[r]
		if !ok {
			continue
		}
		total += (n - 1) * 6
		total += distFrom(prev, r)
		prev = r
	}
	fmt.Println(total)
}

var idx = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func distFrom(a, b rune) int {
	if a == b {
		return 6
	}
	start, end := idx[a], idx[b]
	if start < end {
		return end - start
	}
	return (6 - start) + end
}
