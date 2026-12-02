package main

import (
	"fmt"
	"github.com/SlaterL/aoc2026/internal"
)

func main() {
	lines, err := internal.ReadLines("day2/data.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("part1: ", part1(lines[0]))
	fmt.Println("part1: ", part2(lines[0]))
}

var colors = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func getDist(cur, tar rune) int {
	dist := colors[tar] - colors[cur]
	if dist <= 0 {
		dist += len(colors)
	}
	return dist
}

func part1(data string) int {
	sum := 0

	cur := 'r'
	for i, r := range data {
		if i == 0 {
			cur = 'r'
		}
		sum += getDist(cur, r)
		cur = r
	}
	return sum
}

const opt = "rvbgyo"

func part2(data string) int {
	counts := map[rune]int{}
	for _, r := range data {
		counts[r]++
	}
	sum := 0
	cur := 'r'
	for _, r := range opt {
		for range counts[r] {
			sum += getDist(cur, r)
			cur = r
		}
	}
	return sum
}
