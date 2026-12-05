package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
)

func day5() {
	data := import_file("day5.txt")
	buttons := strings.Fields(data[0])
	options := parseButtons(buttons)
	total1 := pressButtons(options)
	fmt.Printf("Day 5 Part 1: %v\n", total1)
}

func press(a, n int, options map[int][]string) int {
	button := options[a]
	switch button[0] {
	case "multiply":
		x, err := strconv.Atoi(button[1])
		if err != nil {
			log.Fatalf("error: failed to convert string to integer: %v", err)
		}
		return multiply(n, x)
	case "divide":
		x, err := strconv.Atoi(button[1])
		if err != nil {
			log.Fatalf("error: failed to convert string to integer: %v", err)
		}
		return divide(n, x)
	case "replace":
		x := string(button[1][0])
		y := string(button[1][1])
		return replace(n, x, y)
	case "number":
		x, err := strconv.Atoi(button[1])
		if err != nil {
			log.Fatalf("error: failed to convert string to integer: %v", err)
		}
		return number(n, x)
	case "oct":
		return oct(n)
	case "bksp":
		return bksp(n)
	default:
		return 0
	}
}

func pressButtons(options map[int][]string) int {
	var nums = make(map[int]int)
	length := len(options)
	for i := range length {
		for j := range length {
			for k := range length {
				n := 0
				n = press(i, n, options)
				n = press(j, n, options)
				n = press(k, n, options)
				nums[n] = n
			}
		}
	}
	out := 0
	for k, _ := range nums {
		out += k
	}
	return out
}

func parseButtons(buttons []string) map[int][]string {
	var options = make(map[int][]string)
	for i, button := range buttons {
		switch {
		case strings.Contains(button, "*"):
			options[i] = []string{"multiply", string(button[2])}
		case strings.Contains(button, "/"):
			options[i] = []string{"divide", string(button[2])}
		case strings.Contains(button, "->"):
			options[i] = []string{"replace", string(button[1:2] + button[4:5])}
		case strings.Contains(button, "oct"):
			options[i] = []string{"oct"}
		case strings.Contains(button, "bksp"):
			options[i] = []string{"bksp"}
		default:
			options[i] = []string{"number", string(button[1])}
		}
	}
	return options
}

func bksp(n int) int {
	str := strconv.Itoa(n)
	length := len(str)
	if length > 1 {
		str = str[:length-1]
	} else {
		return 0
	}
	out, err := strconv.Atoi(str)
	if err != nil {
		log.Fatalf("error: failed to convert string to integer: %v", err)
	}
	return out
}

func divide(n int, divisor int) int {
	tmp := n / divisor
	return tmp
}

func multiply(n int, reagant int) int {
	return n * reagant
}

func number(n int, num int) int {
	if n == 0 {
		return num
	}
	intWord := fmt.Sprintf("%v%v", n, num)
	out, err := strconv.Atoi(intWord)
	if err != nil {
		log.Fatalf("error: failed to convert string to integer: %v", err)
	}
	return out
}

func oct(n int) int {
	octWord := fmt.Sprintf("%o", n)
	out, err := strconv.Atoi(octWord)
	if err != nil {
		log.Fatalf("error: failed to convert string to integer: %v", err)
	}
	return out
}

func replace(n int, a, b string) int {
	nString := strconv.Itoa(n)
	outString := strings.Replace(nString, a, b, -1)
	out, err := strconv.Atoi(outString)
	if err != nil {
		log.Fatalf("error: failed to convert string to integer: %v", err)
	}
	return out
}
