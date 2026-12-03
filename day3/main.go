package main

import (
	"fmt"

	"github.com/SlaterL/aoc2026/internal"
)

func main() {
	lines, err := internal.ReadLines("day3/data.txt")
	if err != nil {
		panic(err)
	}

	// fmt.Println("part1: ", part1(lines))
	fmt.Println("part2: ", part2(lines))
}

const (
	TREE   = '#'
	GROUND = '.'
)

func getDiagTrees(lines []string, row, col int) [][]int {
	trees := [][]int{}
	row++
	col++
	for row < len(lines) && col < len(lines[0]) {
		if lines[row][col] == TREE {
			trees = append(trees, []int{row, col})
		}
		row++
		col++
	}
	return trees
}

func part1(lines []string) int {
	squares := 0
	for row, line := range lines {
		for col, val := range line {
			if val == TREE {
				diagTrees := getDiagTrees(lines, row, col)
				for _, tree := range diagTrees {
					if lines[row][tree[1]] == TREE && lines[tree[0]][col] == TREE {
						squares++
					}
				}
			}
		}
	}
	return squares
}

// ONE
//
//.#... 0,1 (TL)
//....# 1,4 (-1,3 transform)
//.....
//#.... 3,0 (3,-1 transform)
//...#. 4,3 (4, 2 transform)

// right 3 (x) down 1 (y) (+x, +y)
// left 1 down 3 (-y, +x)
// left 3 up 1 (-x, -y)
// right 1 up 3 (+y, -x)

//  TWO
//
//...#. 1,4 (-1,3 transform)
//#.... 0,1 (TL)
//.....
//....# 4,3 (4, 2 transform)
//.#... 3,0 (3,-1 transform)

func part2(lines []string) int {
	trees := [][]int{}
	for row, line := range lines {
		for col, val := range line {
			if val == TREE {
				trees = append(trees, []int{row, col})
			}
		}
	}
	squares := 0
	for i, treeTL := range trees {
		for ii, treeTR := range trees {
			if i == ii {
				continue
			}
			if treeTL[1] >= treeTR[1] || treeTL[0] >= treeTR[0] {
				continue
			}
			difX := treeTL[0] - treeTR[0]
			difY := treeTL[1] - treeTR[1]
			fmt.Println("DIFFS", difX, difY)
			fmt.Println("GOT TL", treeTL)
			fmt.Println("GOT TR", treeTR)
			treeBR := []int{treeTR[0] - difY, treeTR[1] + difX}
			if !isInBounds(lines, treeBR) {
				continue
			}
			if lines[treeBR[0]][treeBR[1]] != TREE {
				continue
			}
			fmt.Println("GOT BR", treeBR)
			treeBL := []int{treeBR[0] + difX, treeBR[1] + difY}
			if !isInBounds(lines, treeBL) {
				fmt.Println(treeBR, treeBL)
				continue
			}
			if lines[treeBL[0]][treeBL[1]] != TREE {
				continue
			}
			fmt.Println("GOT BL", treeBL)
			fmt.Println("SQUARE!!!")
			squares++
		}
	}
	return squares + part1(lines)
}

func isInBounds(lines []string, loc []int) bool {
	if loc[0] < 0 || loc[0] >= len(lines) || loc[1] < 0 || loc[1] >= len(lines[0]) {
		return false
	}
	return true
}
