package main

import "fmt"

func day2() {
	program := import_file("day2.txt")
	// program := []string{"vvvvvv"}
	d2part1(program)
	d2part2(program)
}

var path = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func d2part1(program []string) {
	totalDistance := 0
	currentChar := "r"
	for _, char := range program[0] {
		curr := path[currentChar]
		next := path[string(char)]
		if next <= curr {
			next += 6
		}
		distance := next - curr
		totalDistance += distance
		currentChar = string(char)
	}
	fmt.Printf("Day2 Part1: %v\n", totalDistance)
}

var counts = map[string]int{
	"r": 0,
	"o": 0,
	"y": 0,
	"g": 0,
	"b": 0,
	"v": 0,
}

func d2part2(program []string) {
	for _, char := range program[0] {
		counts[string(char)] += 1
	}
	maxDist := 0

}
