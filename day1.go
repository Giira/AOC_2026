package main

import (
	"fmt"
	"log"
	"sort"
	"strconv"
)

func day1() {
	data := import_file("day1.txt")
	part1(data)
	part2(data)
}

func part1(data []string) {
	type Count struct {
		value string
		count int
	}
	counts := make(map[string]int)
	for _, number := range data {
		_, ok := counts[number]
		if ok {
			counts[number] += 1
		} else {
			counts[number] = 1
		}
	}
	var sorted []Count
	for k, v := range counts {
		sorted = append(sorted, Count{
			value: k,
			count: v,
		})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].count > sorted[j].count
	})
	out := 1
	for i := range 3 {
		val, err := strconv.Atoi(sorted[i].value)
		if err != nil {
			log.Fatalf("error: failed to convert string to int: %v", err)
		}
		out *= val
	}
	fmt.Printf("Part 1: %v\n", out)
}

func part2(data []string) {
	return
}
