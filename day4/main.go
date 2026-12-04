package main

import (
	"fmt"
	"strings"

	"github.com/SlaterL/aoc2026/internal"
)

func main() {
	lines, err := internal.ReadLines("day4/data.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("part1: ", part1(lines))
	fmt.Println("part2: ", part2(lines))
}

// 3 // rgbrgbrgbr -> repeating seq
// 2 // ?rv -> touching letters, user them (frontload based on leading '?')
// 5 // o??v???y
// 4 // ??bg?v??
// 1 // ??b????? -> single letter in use, use it
// 1 // ??? -> use single random letter

// REMEMBER:
// discard leading ? in all solutions
// 0 or 1 letter = 1
//

func clean(lines []string) []string {
	out := []string{}
	for _, line := range lines {
		outS := strings.TrimLeftFunc(line, func(r rune) bool {
			return r == '?'
		})
		outS = strings.TrimRightFunc(outS, func(r rune) bool {
			return r == '?'
		})
		out = append(out, outS)
	}
	return out
}

func countUnique(line string) int {
	seen := map[rune]struct{}{}
	for _, r := range line {
		if r != '?' {
			seen[r] = struct{}{}
		}
	}
	return len(seen)
}

func window(line string) int {
	cur := string(line[0])
	offset := 0
	for cur != line {
		match := true
		for i, v := range cur {
			if i+offset >= len(line) {
				return len(cur)
			}
			r := rune(line[offset+i])
			if r != v && r != '?' {
				if v == '?' && r != '?' {
					runes := []rune(cur)
					runes[i] = r
					cur = string(runes)
				} else {
					match = false
					break
				}
			}
		}
		if !match {
			cur = line[0 : len(cur)+1]
			offset = 0
		} else {
			offset += len(cur)
		}
	}
	return len(cur)
}

func part1(lines []string) int {
	lines = clean(lines)
	sum := 0
	for _, line := range lines {
		unique := countUnique(line)
		if unique < 2 {
			sum++
			continue
		}
		if len(line) == unique {
			sum += unique
			continue
		}
		length := window(line)
		sum += length
	}
	return sum
}

func part2(lines []string) int {
	bigLine := ""
	for _, line := range lines {
		bigLine += line
	}
	bigLine = clean([]string{bigLine})[0]
	return window(bigLine)
}
