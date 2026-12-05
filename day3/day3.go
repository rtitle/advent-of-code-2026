package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	filename := "./day3/input.txt"
	lines, err := readLines(filename)
	if err != nil {
		log.Fatal(err)
	}
	grid := parseGrid(lines)
	part1 := countSquares(grid)
	fmt.Println("part 1:", part1)

	part2 := countSquaresWithRotation(grid)
	fmt.Println("part 2:", part2)
}

func countSquares(grid [][]bool) int {
	squares := 0
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			if !grid[y][x] {
				continue
			}
			for i := x + 1; i < len(grid[y]); i++ {
				if !grid[y][i] {
					continue
				}
				l := i - x
				if y+l >= len(grid) {
					break
				}
				if grid[y+l][x] && grid[y+l][i] {
					squares++
				}
			}
		}
	}
	return squares
}

func countSquaresWithRotation(grid [][]bool) int {
	squares := 0
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			if !grid[y][x] {
				continue
			}
			for j := y; j < len(grid); j++ {
				for i := x + 1; i < len(grid[y]); i++ {
					if !grid[j][i] {
						continue
					}
					xdist := i - x
					ydist := j - y
					if j+xdist >= len(grid) || x-ydist < 0 {
						break
					}
					if grid[y+xdist][x-ydist] && grid[j+xdist][i-ydist] {
						squares++
					}
				}

			}
		}
	}
	return squares
}

func parseGrid(lines []string) [][]bool {
	grid := make([][]bool, len(lines))
	for y, line := range lines {
		grid[y] = make([]bool, len(line))
		for x, ch := range line {
			grid[y][x] = ch == '#'
		}
	}
	return grid
}

func readLines(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}
