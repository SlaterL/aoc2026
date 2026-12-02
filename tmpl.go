package main

import (
	"github.com/SlaterL/aoc2026/internal"
)

func main() {
	lines, err := internal.ReadLines("day1/data.txt")
	if err != nil {
		panic(err)
	}

	part1(lines)
	part2(lines)
}

func part1(data []string) {}

func part2(data []string) {}
