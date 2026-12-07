package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	m := parse()
	corners := make([]int, 0)
	for _, v := range m {
		if len(v.neighbors) == 2 {
			corners = append(corners, v.value)
		}
	}
	for i := 1; i < 4; i++ {
		if len(path(m, corners[i], corners[0])) > 41 {
			corners[i], corners[2] = corners[2], corners[i]
			break
		}
	}
	for i, n := range corners {
		for j := i + 1; j < len(corners); j++ {
			fmt.Println(n, corners[j], len(path(m, n, corners[j])))
		}
	}
	ary := make([]int, 4)
	for _, v := range m {
		if len(v.neighbors) == 2 {
			continue
		}
		for i, c := range corners {
			ary[i] = len(path(m, v.value, c))
		}
		// if ary[0] == ary[1] && ary[1] == ary[2] && ary[2] == ary[3] {
		// 	fmt.Println(ary, v)
		// }
	}
	coords := part2(m, corners)
	// fmt.Println(len(coords), len(m))
	coords = (rotate90(coords))
	transformed := make(map[[2]int]int)
	for c, v := range coords {
		transformed[[2]int{c[0] + 20, c[1] + 26}] = v
	}
	for k, v := range transformed {
		if v == 1 || v == 2 || v == 3 || v == 2026 {
			fmt.Println(v, k)
		}
	}
	fmt.Println(corners)
}

func path(m map[int]*node, start, end int) []int {
	visited := make(map[int]bool)
	queue := make([]node, 0)
	// neighbors contains the path for the queue
	queue = append(queue, node{value: start, neighbors: []int{start}})
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if visited[cur.value] {
			continue
		}
		visited[cur.value] = true
		if cur.value == end {
			return cur.neighbors
		}
		if _, ok := m[cur.value]; !ok {
			continue
		}
		for _, n := range m[cur.value].neighbors {
			p := make([]int, len(cur.neighbors), len(cur.neighbors)+1)
			copy(p, cur.neighbors)
			queue = append(queue, node{value: n, neighbors: append(p, n)})
		}
	}
	return nil
}

// func part2triangulate(m map[int]*node, corners []int) [2]int {
// 	pathLengthsFrom2026 := make([]int, 7)
// 	for i, n := range corners {
// 		pathLengthsFrom2026[i] = len(path(m, 2026, n)) - 1
// 	}
// 	for i := 1; i < 4; i++ {
// 		pathLengthsFrom2026[3+i] = len(path(m, 2026, i))
// 	}
// }

func part2(m map[int]*node, corners []int) map[[2]int]int {
	coords := make(map[[2]int]int)
	// coords[[2]int{47, 30}] = 1
	// coords[[2]int{29, 59}] = 2
	// coords[[2]int{56, 35}] = 3
	// corners[0], corners[1], corners[2], corners[3] = corners[3], corners[2], corners[1], corners[0]
	coords[[2]int{0, 0}] = corners[0]
	coords[[2]int{0, 40}] = corners[1]
	coords[[2]int{40, 40}] = corners[2]
	coords[[2]int{40, 0}] = corners[3]
	p := path(m, corners[0], corners[1])
	curY := 1
	for _, n := range p[1:] {
		coords[[2]int{0, curY}] = n
		curY++
	}
	p = path(m, corners[1], corners[2])
	curX := 1
	for _, n := range p[1:] {
		coords[[2]int{curX, 40}] = n
		curX++
	}
	p = path(m, corners[2], corners[3])
	curY = 40
	for _, n := range p[1:] {
		coords[[2]int{40, curY}] = n
		curY--
	}
	p = path(m, corners[0], corners[3])
	curX = 1
	for _, n := range p[1:] {
		coords[[2]int{curX, 0}] = n
		curX++
	}

	fmt.Println(p)
	// we have the corners now, build grid then use original coords to determine orientation
	// edges have 3 neighbors, use this to build inner edge
	visited := make(map[int]bool)
	for c, v := range coords {
		// if v == 579 || v == 226 || v == 1217 {
		fmt.Println(c, v)
		// }
		visited[v] = true
	}
	for j := 1; j < 41; j++ {
		for i := 1; i < 41; i++ {
			edgeNeighbor := [2]int{j - 1, i}
			v := coords[edgeNeighbor]
			fmt.Println(edgeNeighbor, m[v], v)
			visited[v] = true
			node, ok := m[v]
			if !ok {
				fmt.Println(len(coords))
				panic(v)
			}
			broken := false
			for _, n := range node.neighbors {
				fmt.Println(n, visited[n])
				if n != coords[[2]int{j - 1, i - 1}] && n != coords[[2]int{j - 1, i + 1}] && !visited[n] {
					fmt.Println("setting", j, i)
					coords[[2]int{j, i}] = n
					broken = true
					break
				}
			}
			if !broken {
				fmt.Println(edgeNeighbor, node, len(coords))
				// panic("not broken")
			}
		}
	}
	return coords
}

func parse() map[int]*node {
	m := make(map[int]*node)
	c, err := os.ReadFile("inputs/d6.txt")
	if err != nil {
		panic(err)
	}
	ary := strings.Split(string(c), "\n")
	for _, str := range ary {
		if str == "" {
			continue
		}
		hostNeighbors := strings.Split(str, "-")
		n, err := strconv.Atoi(hostNeighbors[0])
		if err != nil {
			panic(err)
		}
		if _, ok := m[n]; !ok {
			m[n] = &node{
				value: n,
			}
		}
		for _, nString := range strings.Split(hostNeighbors[1], ",") {
			n2, err := strconv.Atoi(nString)
			if err != nil {
				panic(err)
			}
			if _, ok := m[n2]; !ok {
				m[n2] = &node{
					value: n2,
				}
			}
			m[n].neighbors = append(m[n].neighbors, n2)
			m[n2].neighbors = append(m[n2].neighbors, n)
		}
	}
	return m
}

type node struct {
	value     int
	neighbors []int
}

func rotate90(coords map[[2]int]int) map[[2]int]int {
	transformed := make(map[[2]int]int)
	for coord, value := range coords {
		transformed[[2]int{coord[0] - 20, coord[1] - 20}] = value
	}
	newCoords := make(map[[2]int]int)
	for coord, value := range transformed {
		newCoords[[2]int{coord[1] + 20, (-coord[0]) + 20}] = value
	}

	return newCoords
}
