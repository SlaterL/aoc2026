package main

import (
	"fmt"
	"github.com/SlaterL/aoc2026/internal"
	"slices"
)

func main() {
	lines, err := internal.ReadLinesInt("day1/data.txt")
	if err != nil {
		panic(err)
	}

	part1(lines)
	part2(lines)
}

func part1(data []int) {
	occur := map[int]int{}
	for _, i := range data {
		occur[i]++
	}
	vals := []int{}
	for _, v := range occur {
		vals = append(vals, v)
	}
	slices.Sort(vals)
	vals = vals[len(vals)-3:]
	i := 0
	sum := 1
	for k, v := range occur {
		if slices.Contains(vals, v) {
			sum *= k
			i++
		}
		if i == 3 {
			break
		}
	}
	fmt.Println(sum)

}

func part2(data []int) {
	occur := map[int]int{}
	for _, i := range data {
		occur[i]++
	}
	vals := []int{}
	for _, v := range occur {
		vals = append(vals, v)
	}
	slices.Sort(vals)
	vals = vals[0:3]
	i := 0
	sum := 1
	for k, v := range occur {
		if slices.Contains(vals, v) {
			sum *= k
			i++
		}
		if i == 3 {
			break
		}
	}
	fmt.Println(sum)
}
