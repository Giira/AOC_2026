package main

import (
	"fmt"
	"strings"
)

func day4() {
	data := import_file("day4.txt")
	d4part1(data)
	d4part2(data)
}

func inelligbleCheck(chunks []string) bool {
	same := false
	pattern := chunks[0]
	for _, chunk := range chunks[1:] {
		for i := range len(chunk) {
			same = false
			if pattern[i] == '?' {
				pattern = pattern[:i] + string(chunk[i]) + pattern[i+1:]
				same = true
			} else if chunk[i] == '?' {
				same = true
			} else if pattern[i] == chunk[i] {
				same = true
			}
			if !same {
				return false
			}
		}
		if !same {
			return false
		}
	}
	return true
}

func splitBy(s string, i int) []string {
	var chunks []string
	start := 0
	for j := i; j < len(s); j += i {
		chunks = append(chunks, s[start:j])
		start = j
	}
	chunks = append(chunks, s[start:])
	return chunks
}

func d4part1(data []string) {
	total := 0
	for _, barcode := range data {
		for factor := range len(barcode) + 1 {
			if factor == 0 {
				continue
			}
			chunks := splitBy(barcode, factor)
			if inelligbleCheck(chunks) {
				total += factor
				break
			}
		}
	}
	fmt.Printf("Day 4 Answer: %v\n", total)
}

func d4part2(data []string) {
	datum := strings.Join(data, "")
	d4part1([]string{datum})
}
