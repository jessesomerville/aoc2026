package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"log"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed input
var input string

type number struct {
	val   string
	count int
}

func main() {
	part1()
	part2()
}

func part1() {
	nums := make(map[string]*number)
	for row := range strings.SplitSeq(input, "\n") {
		if _, ok := nums[row]; !ok {
			nums[row] = &number{val: row}
		}
		v := nums[row]
		v.count++
	}
	all := slices.Collect(maps.Values(nums))
	slices.SortFunc(all, func(a, b *number) int {
		return cmp.Compare(a.count, b.count)
	})
	result := 1
	for _, n := range all[len(all)-3:] {
		v, _ := strconv.Atoi(n.val)
		result *= v
	}
	fmt.Println(result)
}

func part2() {
	nums := make(map[string]*number)
	for row := range strings.SplitSeq(input, "\n") {
		if row == "" {
			continue
		}
		if _, ok := nums[row]; !ok {
			nums[row] = &number{val: row}
		}
		v := nums[row]
		v.count++
	}
	all := slices.Collect(maps.Values(nums))
	slices.SortFunc(all, func(a, b *number) int {
		return cmp.Compare(a.count, b.count)
	})
	result := 1
	for _, n := range all[:3] {
		v, err := strconv.Atoi(n.val)
		if err != nil {
			log.Fatal(err)
		}
		result *= v
	}
	fmt.Println(result)
}
