package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/SlaterL/aoc2026/internal"
)

func main() {
	lines, err := internal.ReadSplitSpace("day5/data.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("part1: ", part1(lines))
	fmt.Println("part2: ", part2(lines))
}

type applier func(int) int

type button struct {
	s     string
	apply applier
}

func divButton(s string) applier {
	s = s[1:]
	val, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return func(i int) int {
		return i / val
	}
}

func mulButton(s string) applier {
	s = s[1:]
	val, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return func(i int) int {
		return i * val
	}
}

func bkspButton(_ string) applier {
	return func(i int) int {
		c := strconv.Itoa(i)
		c = c[0 : len(c)-1]
		if len(c) == 0 {
			return 0
		}
		out, err := strconv.Atoi(c)
		if err != nil {
			panic(err)
		}
		return out
	}
}

func octButton(_ string) applier {
	return func(i int) int {
		c := strconv.FormatInt(int64(i), 8)
		out, err := strconv.Atoi(c)
		if err != nil {
			panic(err)
		}
		return out
	}
}

func appendButton(s string) applier {
	return func(i int) int {
		c := strconv.Itoa(i)
		c += s
		out, err := strconv.Atoi(c)
		if err != nil {
			panic(err)
		}
		return out
	}
}

func replaceButton(s string) applier {
	return func(i int) int {
		rep := strings.Split(s, "->")
		c := strconv.Itoa(i)
		c = strings.ReplaceAll(c, rep[0], rep[1])
		out, err := strconv.Atoi(string(c))
		if err != nil {
			panic(err)
		}
		return out
	}
}

func getButtons(list []string) []button {
	buttons := []button{}
	for _, s := range list {
		s = strings.ReplaceAll(s, "[", "")
		s = strings.ReplaceAll(s, "]", "")
		s = strings.TrimSpace(s)
		if len(s) == 1 {
			buttons = append(buttons, button{
				s:     s,
				apply: appendButton(s),
			})
		} else if strings.Contains(s, "->") {
			buttons = append(buttons, button{
				s:     s,
				apply: replaceButton(s),
			})
		} else if strings.Contains(s, "*") {
			buttons = append(buttons, button{
				s:     s,
				apply: mulButton(s),
			})
		} else if strings.Contains(s, "/") {
			buttons = append(buttons, button{
				s:     s,
				apply: divButton(s),
			})
		} else if s == "oct" {
			buttons = append(buttons, button{
				s:     s,
				apply: octButton(s),
			})
		} else if s == "bksp" {
			buttons = append(buttons, button{
				s:     s,
				apply: bkspButton(s),
			})
		}
	}
	return buttons
}

func part1(lines []string) int {
	sum := 0
	buttons := getButtons(lines)
	base := 0
	seen := map[int]struct{}{}
	seen[base] = struct{}{}
	for _, button1 := range buttons {
		one := button1.apply(base)
		seen[one] = struct{}{}
		for _, button2 := range buttons {
			two := button2.apply(one)
			seen[two] = struct{}{}
			for _, button3 := range buttons {
				three := button3.apply(two)
				seen[three] = struct{}{}
			}
		}
	}

	for key := range seen {
		sum += key
	}
	return sum
}

var memo = map[int]struct{}{}

func part2(lines []string) int {
	sum := 0
	buttons := getButtons(lines)
	base := 0
	memo[base] = struct{}{}
	pressAllButtons(buttons, base)
	for key := range memo {
		sum += key
	}
	return sum
}

func pressAllButtons(buttons []button, cur int) {
	for _, b := range buttons {
		next := b.apply(cur)
		if next >= 10000 {
			continue
		}
		if _, ok := memo[next]; ok {
			continue
		}
		memo[next] = struct{}{}
		pressAllButtons(buttons, next)
	}
}
