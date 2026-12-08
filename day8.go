package main

import "fmt"

func day8() {
	applyAlgorithm(seed, pStart, pLength)
}

func applyAlgorithm(seed string, start, length int) {
	cipher := seed
	for i := 0; len(cipher) < start+length; i++ {
		letters := cipher[i:((2 * i) + 1)]
		for i := len(letters) - 1; i >= 0; i-- {
			cipher = cipher + string(letters[i])
		}
	}
	password := cipher[start-1 : start+length-1]
	fmt.Printf("Day 8 Part 1: password: %v\n", password)
}
