package main

import (
	"fmt"
	"log"
	"sort"
	"strconv"
)

func day1() {
	data := import_file("day1.txt")
	d1part1(data)
}

type Count struct {
	value string
	count int
}

func d1part1(data []string) {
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
	out2 := d1part2(sorted)
	fmt.Printf("Day 1 Part 1: %v\n", out)
	fmt.Printf("Day 1 Part 2: %v\n", out2)
}

func d1part2(data []Count) int {
	out := 1
	length := len(data)
	for i := range 3 {
		val, err := strconv.Atoi(data[length-i-1].value)
		if err != nil {
			log.Fatalf("error: failed to convert string to int: %v", err)
		}
		out *= val
	}
	return out
}
