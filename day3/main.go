package main

import (
	"fmt"
	"slices"
	"strings"

	_ "embed"
)

//go:embed input
var input string

func main() {
	part1()
	part2()
}

const test = `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`

func part1() {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	total := 0
	for ra := 0; ra < len(lines)-1; ra++ {
		row := lines[ra]
		for col := 0; col < len(row)-1; col++ {
			root := row[col]
			if root != '#' {
				continue
			}
			for side := 1; col+side < len(row) && ra+side < len(lines); side++ {
				if row[col+side] != '#' {
					continue
				}
				row2 := lines[ra+side]
				if row2[col] == '#' && row2[col+side] == '#' {
					total++
				}
			}
		}
	}
	fmt.Println(total)
}

type point struct {
	X, Y int
}

func (p point) distance(a point) int {
	xd := p.X - a.X
	yd := p.Y - a.Y
	return (xd * xd) + (yd * yd)
}

func part2() {
	var ps []point
	lines := strings.Split(strings.TrimSpace(input), "\n")
	for y, row := range lines {
		for x, col := range row {
			if col == '#' {
				ps = append(ps, point{x, y})
			}
		}
	}

	total := 0
	n := len(ps)
	for i := 0; i < n-3; i++ {
		for j := i + 1; j < n-2; j++ {
			ij := ps[i].distance(ps[j])
			for k := j + 1; k < n-1; k++ {
				ik := ps[i].distance(ps[k])
				jk := ps[j].distance(ps[k])
				if ij != ik && ij != jk && jk != ik {
					continue
				}
				for l := k + 1; l < n; l++ {
					il := ps[i].distance(ps[l])
					jl := ps[j].distance(ps[l])
					kl := ps[k].distance(ps[l])
					dists := []int{ij, ik, jk, il, jl, kl}
					slices.Sort(dists)
					if dists[5] != dists[4] {
						continue
					}
					if dists[0] != dists[1] || dists[0] != dists[2] || dists[0] != dists[3] {
						continue
					}
					total++
				}
			}
		}
	}
	fmt.Println(total)
}
