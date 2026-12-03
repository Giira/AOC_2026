package main

import "fmt"

type Coord struct {
	x int
	y int
	t bool
}

func day3() {
	lines := import_file("day3.txt")
	grid := grid(lines)
	d3part1(grid)
}

func grid(lines []string) [][]Coord {
	var grid [][]Coord
	for i, line := range lines {
		var row []Coord
		for j, char := range line {
			row = append(row, Coord{
				x: i,
				y: j,
				t: string(char) == "#",
			})
		}
		grid = append(grid, row)
	}
	return grid
}

func countSquares(grid [][]Coord, i, j int) int {
	xlength := len(grid) - 1
	ylength := len(grid[0]) - 1
	total := 0
	for y := j + 1; y <= ylength; y++ {
		if grid[i][y].t {
			sideLength := y - j
			if (i + sideLength) <= xlength {
				if grid[i+sideLength][j].t && grid[i+sideLength][y].t {
					total += 1
				}
			}
		}
	}
	return total
}

func countAngledSquares(grid [][]Coord, i, j int) int {
	xlength := len(grid) - 1
	ylength := len(grid[0]) - 1
	total := 0
	for x := i + 1; x <= xlength; x++ {
		for y := j + 1; y <= ylength; y++ {
			if grid[x][y].t {
				dx := x - i
				dy := y - j
				b := y - dx
				a := x + dy
				if a <= xlength && b >= 0 {
					if grid[a][b].t {
						c := a - dx
						d := b - dy
						if d >= 0 {
							if grid[c][d].t {
								total += 1
							}
						}
					}
				}
			}
		}
	}
	return total
}

func d3part1(grid [][]Coord) {
	count := 0
	count2 := 0
	for i, line := range grid {
		for j, coord := range line {
			if coord.t {
				count += countSquares(grid, i, j)
				count2 += countAngledSquares(grid, i, j)
			}
		}
	}
	fmt.Printf("Day 3 Part 1: %v squares\n", count)
	count2 += count
	fmt.Printf("Day 3 Part 2: %v squares\n", count2)
}
