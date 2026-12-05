package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const roygbv = "roygbv"

func parse() []string {
	// c, err := os.ReadFile("inputs/d4.txt")
	// c, err := os.ReadFile("inputs/d4test.txt")
	c, err := os.ReadFile("inputs/d4test2.txt")
	if err != nil {
		panic(err)
	}
	s := strings.Split(strings.Trim(string(c), " \r\n"), "\n")
	for i := range s {
		s[i] = strings.Trim(s[i], " \n\r")
	}
	return s
}

func main() {
	barCodes := parse()
	// fmt.Println(barCodes)
	count := 0
	for _, b := range barCodes {
		count += len(match(b))
	}
	fmt.Println(count)
	bigCode := strings.Join(barCodes, "")
	// fmt.Println(len(match(bigCode)))
	now := time.Now()
	fmt.Println(find(bigCode))
	// time.Sleep(1 * time.Millisecond)
	fmt.Println(time.Since(now))
}

// return 1 for equal, 0 for not equal, -1 for completely invalid
func eql(check, real string) int {
	repeated := check
	i := 0
	if len(check) > len(real) {
		return -1
	}
	for len(real) > len(repeated) {
		repeated += check[i : i+1]
		i = (i + 1) % len(check)
	}
	for i, char := range check {
		if real[i] != '?' && char != rune(real[i]) {
			return -1
		}
	}
	for i, char := range real {
		if real[i] != '?' && char != rune(repeated[i]) {
			if i < len(check) {
				return -1
			}
			return 0
		}
	}
	return 1
}

func match(toMatch string) string {
	queue := make([]string, 0)
	var cur string
	for _, char := range roygbv {
		queue = append(queue, string(char))
	}
outer:
	for len(queue) > 0 {
		cur, queue = queue[0], queue[1:]
		switch eql(cur, toMatch) {
		case 1:
			break outer
		case 0:
			for _, char := range roygbv {
				queue = append(queue, cur+string(char))
			}
		case -1:
			continue outer
		}
	}
	return cur
}

// biggest number such that if 2 indices in the string are a different character, they must be different mod this number

func find(toMatch string) int {
outer:
	for i := 1; i < len(toMatch); i++ {
		checking := make(map[string]map[int]bool)
		for j, char := range toMatch {
			if char == '?' {
				continue
			}
			_, ok := checking[string(char)]
			if !ok {
				checking[string(char)] = make(map[int]bool)
			}
			for char2, indices := range checking {
				if string(char) != char2 && indices != nil && indices[j%i] {
					continue outer
				}
			}
			checking[string(char)][j%i] = true
		}
		return i
	}
	return -1
}
