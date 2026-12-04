package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func parse() map[int]int {
	content, err := os.ReadFile("inputs/d1.txt")
	if err != nil {
		panic(err)
	}
	m := make(map[int]int)
	for _, idString := range strings.Split(string(content), "\n") {
		n, err := strconv.Atoi(idString)
		if err != nil {
			continue
		}
		m[n]++
	}
	return m
}

func main() {
	abc := make([]int, 3)
	m := parse()
	for i := range 3 {
		larg := 0
		lId := 0
		for id, freq := range m {
			if freq > larg {
				larg = freq
				lId = id
			}
		}
		abc[i] = lId
		delete(m, lId)
	}

	fmt.Println(abc[0], abc[1], abc[2], abc[0]*abc[1]*abc[2])
	for i := range 3 {
		small := math.MaxInt
		lId := 0
		for id, freq := range m {
			if freq < small {
				small = freq
				lId = id
			}
		}
		abc[i] = lId
		delete(m, lId)
	}
	fmt.Println(abc[0], abc[1], abc[2], abc[0]*abc[1]*abc[2])
}
