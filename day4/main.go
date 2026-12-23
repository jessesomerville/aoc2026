package main

import (
	"strings"

	_ "embed"
)

//go:embed input
var input string

func main() {
	part1()
	part2()
}

func part1() {
	total := 0
	for line := range strings.SplitSeq(input, "\n") {
		if line == "" {
			continue
		}
		if len(line) == 2 {
			if line[0] == line[1] || line[0] == '?' || line[1] == '?' {
				total++
			} else {
				total += 2
			}
			continue
		}

	}
}

func part2() {
}
