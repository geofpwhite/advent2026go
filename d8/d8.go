package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parse() (string, int, int) {
	c, err := os.ReadFile("inputs/d8.txt")
	// c, err := os.ReadFile("inputs/d8test.txt")
	if err != nil {
		panic(err)
	}
	ary := strings.Split(strings.ReplaceAll(string(c), "\r", ""), "\n")
	seed, start, length := "", 0, 0
	seedSplit := strings.Split(ary[0], " ")
	seed = seedSplit[1]
	startSplit := strings.Split(ary[1], " ")
	start, err = strconv.Atoi(startSplit[len(startSplit)-1])
	if err != nil {
		panic(err)
	}
	lenSplit := strings.Split(ary[2], " ")
	length, err = strconv.Atoi(lenSplit[len(lenSplit)-1])
	if err != nil {
		panic(err)
	}
	return seed, start, length
}

func main() {
	seed, start, length := parse()
	prevSubstring := ""

	n := 0
	var seedBuilder strings.Builder
	seedBuilder.WriteString(seed)
	for seedBuilder.Len() < length+start {
		subString := seedBuilder.String()[n : (n*2)+1]
		var prevBuilder strings.Builder
		prevBuilder.WriteString(prevSubstring[min(1, len(prevSubstring)):])
		prevBuilder.WriteString(seedBuilder.String()[max((n*2)-1, 0) : (n*2)+1])
		prevSubstring = prevBuilder.String()
		fmt.Println("adding reversed", prevSubstring)
		for i := len(subString) - 1; i > -1; i-- {
			seedBuilder.WriteString(subString[i : i+1])
		}
		fmt.Println(seedBuilder.String())
		n++
	}
	seed = seedBuilder.String()
	fmt.Println(seed[start-1 : start+length-1])
	s := ""
	seed, start, length = parse()
	start += 100000000000000
	for i := start - 1; i < start+length-1; i++ {
		s += (getAt(i, seed))
	}
	fmt.Println(s, getAt(0, seed))
}

func getAt(index int, seed string) string {
	for {
		if index < len(seed) {
			return seed[index : index+1]
		}
		seedSize := len(seed)
		n := 0
		for seedSize+n+1 <= index {
			seedSize += n + 1
			n++
		}
		j := index - blockStartIndexForStepN(seed, n)
		index = 2*n - j
	}
}

func blockStartIndexForStepN(seed string, n int) int {
	return len(seed) + ((n * (n + 1)) / 2)
}

type p2node struct {
	curSubstring  string
	sizeOfCurSeed int
	startIndex    int
	needsIndex    int
	curN          int
}
