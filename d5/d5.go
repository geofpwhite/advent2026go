package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parse() []string {
	c, err := os.ReadFile("inputs/d5.txt")
	if err != nil {
		panic(err)
	}
	ary := strings.Split(string(c), " ")
	for i := range ary {
		ary[i] = strings.Trim(ary[i], "\n\r []")
	}
	for _, s := range ary {
		fmt.Println(s)
	}
	return ary
}

type funcStruct struct {
	f      string
	values []int
}

func main() {
	buttons := parse()
	funcs := make([]funcStruct, len(buttons))
	for i, s := range buttons {
		if strings.Contains(s, "->") {
			funcs[i].f = "replace"
			ab := strings.Split(s, "->")
			for _, numString := range ab {
				n, err := strconv.Atoi(numString)
				if err != nil {
					panic(err)
				}
				funcs[i].values = append(funcs[i].values, n)
			}
			continue
		}
		if s[0] == '/' {
			funcs[i].f = "div"
			n, err := strconv.Atoi(s[1:])
			if err != nil {
				panic(err)
			}
			funcs[i].values = append(funcs[i].values, n)
			continue
		}
		if s[0] == '*' {
			funcs[i].f = "mul"
			n, err := strconv.Atoi(s[1:])
			if err != nil {
				panic(err)
			}
			funcs[i].values = append(funcs[i].values, n)
			continue
		}
		if s == "oct" {
			funcs[i].f = "oct"
			continue
		}
		if s == "bksp" {
			funcs[i].f = "bksp"
			continue
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		funcs[i].f = "A"
		funcs[i].values = append(funcs[i].values, n)
	}
	sum := 0

	queue := make([][2]int, 0)
	queue = append(queue, [2]int{0, 0})
	visited := make(map[int]bool)
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur[1] == 3 {
			if !visited[cur[0]] {
				sum += cur[0]
				visited[cur[0]] = true
			}
			continue
		}
		for _, btn := range funcs {
			switch btn.f {
			case "A":
				queue = append(queue, [2]int{A(cur[0], btn.values[0]), cur[1] + 1})
			case "mul":
				queue = append(queue, [2]int{mulA(cur[0], btn.values[0]), cur[1] + 1})
			case "div":
				queue = append(queue, [2]int{divA(cur[0], btn.values[0]), cur[1] + 1})
			case "oct":
				queue = append(queue, [2]int{oct(cur[0]), cur[1] + 1})
			case "replace":
				queue = append(queue, [2]int{replace(cur[0], btn.values[0], btn.values[1]), cur[1] + 1})
			case "bksp":
				queue = append(queue, [2]int{backspace(cur[0]), cur[1] + 1})
			}
		}
	}
	fmt.Println(sum)
	sum = 0
	visited = make(map[int]bool)
	queue = append(queue, [2]int{0})
	for len(queue) > 0 {
		cur := queue[0]
		fmt.Println(cur[0])
		queue = queue[1:]
		if visited[cur[0]] {
			// fmt.Println("visited")
			continue
		}
		sum += cur[0]
		visited[cur[0]] = true
		// fmt.Println("funcs")
	outer:
		for _, btn := range funcs {
			// fmt.Println(btn.f)
			switch btn.f {
			case "A":
				n := A(cur[0], btn.values[0])
				if n > 9999 {
					continue outer
				}
				queue = append(queue, [2]int{n})
			case "mul":
				n := mulA(cur[0], btn.values[0])
				if n > 9999 {
					continue outer
				}
				queue = append(queue, [2]int{n})
			case "div":
				n := divA(cur[0], btn.values[0])
				if n > 9999 {
					continue outer
				}
				queue = append(queue, [2]int{n})
			case "oct":
				n := oct(cur[0])
				if n > 9999 {
					continue outer
				}
				queue = append(queue, [2]int{n})
			case "replace":
				queue = append(queue, [2]int{replace(cur[0], btn.values[0], btn.values[1]), cur[1] + 1})
			case "bksp":
				queue = append(queue, [2]int{backspace(cur[0]), cur[1] + 1})
			}
		}
	}
	fmt.Println(sum)
}

func A(num, toAppend int) int {
	nString := strconv.Itoa(num) + strconv.Itoa(toAppend)
	n, err := strconv.Atoi(nString)
	if err != nil {
		panic(err)
	}
	return n
}

func mulA(num, toMul int) int {
	return num * toMul
}

func divA(num, toDiv int) int {
	return num / toDiv
}

func replace(num, from, to int) int {
	nString, fString, tString := strconv.Itoa(num), strconv.Itoa(from), strconv.Itoa(to)
	str := strings.Replace(nString, fString, tString, -1)
	n, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return n
}

func oct(num int) int {
	s := fmt.Sprintf("%o", num)
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func backspace(num int) int {
	s := strconv.Itoa(num)
	s = s[:len(s)-1]
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}
