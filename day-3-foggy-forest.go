package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func day3() {
	fmt.Println("Puzzle 1: " + day3part1())
	fmt.Println("Puzzle 2: " + day3part2())
}

func loadGrid() ([][]int, []map[int]struct{}) {
	f, _ := os.ReadFile("day-3-foggy-forest.txt")
	lines := strings.Split(string(f), "\n")
	set := make([]map[int]struct{}, len(lines))
	grid := make([][]int, len(lines))
	for i := 0; i < len(lines); i++ {
		row := make(map[int]struct{})
		for j := 0; j < len(lines[i]); j++ {
			if lines[i][j] == '#' {
				grid[i] = append(grid[i], j)
				row[j] = struct{}{}
			}
		}
		set[i] = row
	}
	fmt.Println(grid)
	for i := 0; i < len(set); i++ {
		fmt.Println(i, ":", set[i])
	}
	return grid, set

}

func day3part1() string {
	grid, set := loadGrid()
	squares := 0
	height := len(grid)
	for i := 0; i < height-1; i++ {
		for j := 0; j < len(grid[i])-1; j++ {
			for k := j + 1; k < len(grid[i]); k++ {
				size := grid[i][k] - grid[i][j]
				if height-i > size {
					if _, exists := set[i+size][grid[i][j]]; exists {
						if _, exists := set[i+size][grid[i][k]]; exists {
							squares++
						}
					}
				}
			}
		}
	}
	return strconv.Itoa(squares)
}
func day3part2() string {
	return ""
}
