package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	_ "embed"
)

//go:embed input
var input string

func main() {
	part1()
	part2()
}

type instruction struct {
	name      string
	op        func(int) int
	neighbors []*instruction
}

func inputInst(i int) *instruction {
	return &instruction{
		name: fmt.Sprintf("[%d]", i),
		op:   func(n int) int { return n*10 + i },
	}
}

func replaceInst(a, b int) *instruction {
	as, bs := strconv.Itoa(a), strconv.Itoa(b)
	return &instruction{
		name: fmt.Sprintf("[%d->%d]", a, b),
		op: func(n int) int {
			ns := strings.ReplaceAll(strconv.Itoa(n), as, bs)
			n, _ = strconv.Atoi(ns)
			return n
		},
	}
}

func multInst(i int) *instruction {
	return &instruction{
		name: fmt.Sprintf("[*%d]", i),
		op: func(n int) int {
			return n * i
		},
	}
}

var roots = []*instruction{
	inputInst(4),
	inputInst(9),
	replaceInst(0, 2),
}

var inst = []*instruction{
	roots[0],
	roots[1],
	roots[2],
	replaceInst(1, 9),
	multInst(7),
	multInst(8),
	{
		name: "[/2]",
		op: func(n int) int {
			return n / 2
		},
	},
	{
		name: "[bksp]",
		op: func(n int) int {
			if debug {
				fmt.Printf("[bksp] %d -> %d\n", n, n/10)
			}
			return n / 10
		},
	},
	{
		name: "[oct]",
		op: func(n int) int {
			i, _ := strconv.Atoi(strconv.FormatInt(int64(n), 8))
			return i
		},
	},
}

var testRoots = []*instruction{
	inputInst(9),
}

var test = []*instruction{
	testRoots[0],
	replaceInst(1, 9),
	multInst(9),
	{
		name: "[/2]",
		op: func(n int) int {
			return n / 2
		},
	},
	{
		name: "[bksp]",
		op: func(n int) int {
			if debug {
				fmt.Printf("[bksp] %d -> %d\n", n, n/10)
			}
			return n / 10
		},
	},
	{
		name: "[oct]",
		op: func(n int) int {
			i, _ := strconv.Atoi(strconv.FormatInt(int64(n), 8))
			return i
		},
	},
}

func init() {
	for _, is := range inst {
		is.neighbors = slices.Clone(inst)
	}
	for _, is := range test {
		is.neighbors = slices.Clone(test)
	}
}

var debug = false

type answer struct {
	keys   string
	output int
}

func part1() {
	var res []*answer
	for _, n := range roots {
		res = append(res, dfs(n, &answer{}, 0, map[[2]int]bool{})...)
	}
	slices.SortFunc(res, func(a, b *answer) int {
		return cmp.Or(
			cmp.Compare(a.output, b.output),
			cmp.Compare(a.keys, b.keys),
		)
	})
	res = slices.CompactFunc(res, func(a, b *answer) bool {
		return a.output == b.output
	})
	out := 0
	for _, n := range res {
		if debug {
			fmt.Printf("%s -> %d\n", n.keys, n.output)
		}
		out += n.output
	}
	fmt.Println(out)
}

func dfs(node *instruction, prev *answer, depth int, seen map[[2]int]bool) []*answer {
	n := node.op(prev.output)
	key := [2]int{n, depth}
	if seen[key] {
		return nil
	}
	seen[key] = true
	ans := &answer{
		keys:   prev.keys + " " + node.name,
		output: n,
	}
	res := []*answer{ans}
	if depth == 2 {
		return res
	}
	for _, child := range node.neighbors {
		res = append(res, dfs(child, ans, depth+1, seen)...)
	}
	return res
}

func part2() {
	seen := make(map[int]bool)
	for _, n := range testRoots {
		dfs2(n, 0, seen)
	}
	out := 0
	for n := range seen {
		out += n
	}
	fmt.Println(out)
}

func dfs2(node *instruction, prev int, seen map[int]bool) {
	n := node.op(prev)
	if seen[n] || math.Log10(float64(n)) > 4 {
		return
	}
	seen[n] = true
	for _, child := range node.neighbors {
		dfs2(child, n, seen)
	}
}
