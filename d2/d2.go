package main

import (
	"fmt"
	"os"
	"strings"
)

func parse() string {
	c, err := os.ReadFile("inputs/d2.txt")
	// c, err := os.ReadFile("inputs/d2test.txt")
	if err != nil {
		panic(err)
	}
	return strings.Trim(string(c), "\n\r ")
}

func main() {
	index := 0
	field := "roygbv"
	path := parse()
	amounts := make(map[rune]int)
	for _, char := range path {
		amounts[char]++
		index++
		for field[index%6] != byte(char) {
			index++
		}
	}
	fmt.Println(index)
	index = 0
	for range len(path) {
		cur := index % 6
		for i := 0; i < 6; i++ {
			check := field[(cur+6-i+6)%6]
			if amounts[rune(check)] > 0 {
				index += 6 - i
				amounts[rune(check)]--
				break
			}
		}
	}
	fmt.Println(index, amounts)
}
