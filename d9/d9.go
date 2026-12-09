package main

import (
	"bufio"
	"fmt"
	"os"
)

func parse() [][]byte {
	f, err := os.Open("inputs/d9.txt")
	// f, err := os.Open("inputs/d9test.txt")
	// f, err := os.Open("inputs/d9test2.txt")
	if err != nil {
		panic(err)
	}
	scanner := bufio.NewScanner(f)
	buf := make([][]byte, 0)
	i := 0
	for scanner.Scan() {
		if i == 0 {
			fmt.Println(scanner.Text())
			fmt.Println(string(scanner.Bytes()))
		}
		i++
		p := make([]byte, len(scanner.Bytes()))
		copy(p, scanner.Bytes())
		buf = append(buf, p)
	}
	f.Close()
	return buf
}

func main() {
	field := parse()
	fmt.Println(string(field[0]))
	field[0][0] = 'F'
	field[0][len(field[0])-1] = '7'
	field[len(field)-1][0] = 'L'
	field[len(field)-1][len(field[0])-1] = 'J'
	i := 0

	for deduce(field) {
		fmt.Println(i)
		i++
	}
	fmt.Println(score(field), "field")
	pt2(field)
}

func deduceSquare(field [][]byte, x, y int) bool {
	edited := false
	for i := max(0, x-1); i < min(x+2, len(field)); i++ {
		for j := max(0, y-1); j < min(y+2, len(field[0])); j++ {
			char := field[i][j]
			switch char {
			case '.':
				// check if it should be an F
				if j == 0 && notGoingLeft(field, i, 1) {
					field[i][j] = '|'
				} else if ((i == 0 || field[i-1][j] == '#' || field[i-1][j] == 'L' || field[i-1][j] == 'J') && (j == 0 || field[i][j-1] == '#' || field[i][j-1] == '|' || field[i][j-1] == 'J' || field[i][j-1] == '7')) ||
					(goingLeft(field, i, j+1) && goingUp(field, i+1, j) ||
						// (notGoingRight(field, i, j-1) && goingUp(field, i+1, j))) {
						(notGoingRight(field, i, j-1) && notGoingDown(field, i-1, j))) {
					// (goingLeft(field, i, j+1) && notGoingDown(field, i-1, j))) {
					field[i][j] = 'F'
					edited = true
				} else if (i == len(field)-1 || field[i+1][j] == '#' || field[i+1][j] == '7' || field[i+1][j] == 'F') && (j == 0 || field[i][j-1] == '#' || field[i][j-1] == '|' || field[i][j-1] == 'J' || field[i][j-1] == '7') ||
					((goingDown(field, i-1, j) && goingLeft(field, i, j+1)) || (notGoingUp(field, i+1, j) && notGoingRight(field, i, j-1))) {
					field[i][j] = 'L'
					edited = true
				} else if (i == 0 || field[i-1][j] == '#' || field[i-1][j] == 'L' || field[i-1][j] == 'J') && (j == len(field[i])-1 || field[i][j+1] == '#' || field[i][j+1] == 'L' || field[i][j+1] == 'F') ||
					((goingRight(field, i, j-1) && goingUp(field, i+1, j)) || (notGoingDown(field, i-1, j) && notGoingLeft(field, i, j+1))) {

					field[i][j] = '7'
					edited = true
				} else if (i == len(field)-1 || field[i+1][j] == '#' || field[i+1][j] == '7' || field[i+1][j] == 'F') && (j == len(field[i])-1 || field[i][j+1] == '#' || field[i][j+1] == 'L' || field[i][j+1] == 'F') ||
					((goingRight(field, i, j-1) && goingDown(field, i-1, j)) || (notGoingLeft(field, i, j+1) && notGoingUp(field, i+1, j))) {
					field[i][j] = 'J'
					edited = true
				} else if (goingUp(field, i+1, j) && goingDown(field, i-1, j)) || (notGoingLeft(field, i, j+1) && notGoingRight(field, i, j-1)) {
					field[i][j] = '|'
				} else if (goingLeft(field, i, j+1) && goingRight(field, i, j-1)) || (notGoingUp(field, i+1, j) && notGoingDown(field, i-1, j)) {
					field[i][j] = '-'
				}
			}
		}
	}
	return edited
}

func deduce(field [][]byte) bool {
	edited := false
	for i := range field {
		for j, char := range field[i] {
			switch char {
			case '.':
				// check if it should be an F
				if j == 0 && notGoingLeft(field, i, 1) {
					field[i][j] = '|'
				} else if ((i == 0 || field[i-1][j] == '#' || field[i-1][j] == 'L' || field[i-1][j] == 'J') && (j == 0 || field[i][j-1] == '#' || field[i][j-1] == '|' || field[i][j-1] == 'J' || field[i][j-1] == '7')) ||
					(goingLeft(field, i, j+1) && goingUp(field, i+1, j) ||
						// (notGoingRight(field, i, j-1) && goingUp(field, i+1, j))) {
						(notGoingRight(field, i, j-1) && notGoingDown(field, i-1, j))) {
					// (goingLeft(field, i, j+1) && notGoingDown(field, i-1, j))) {
					field[i][j] = 'F'
					edited = true
				} else if (i == len(field)-1 || field[i+1][j] == '#' || field[i+1][j] == '7' || field[i+1][j] == 'F') && (j == 0 || field[i][j-1] == '#' || field[i][j-1] == '|' || field[i][j-1] == 'J' || field[i][j-1] == '7') ||
					((goingDown(field, i-1, j) && goingLeft(field, i, j+1)) || (notGoingUp(field, i+1, j) && notGoingRight(field, i, j-1))) {
					field[i][j] = 'L'
					edited = true
				} else if (i == 0 || field[i-1][j] == '#' || field[i-1][j] == 'L' || field[i-1][j] == 'J') && (j == len(field[i])-1 || field[i][j+1] == '#' || field[i][j+1] == 'L' || field[i][j+1] == 'F') ||
					((goingRight(field, i, j-1) && goingUp(field, i+1, j)) || (notGoingDown(field, i-1, j) && notGoingLeft(field, i, j+1))) {

					field[i][j] = '7'
					edited = true
				} else if (i == len(field)-1 || field[i+1][j] == '#' || field[i+1][j] == '7' || field[i+1][j] == 'F') && (j == len(field[i])-1 || field[i][j+1] == '#' || field[i][j+1] == 'L' || field[i][j+1] == 'F') ||
					((goingRight(field, i, j-1) && goingDown(field, i-1, j)) || (notGoingLeft(field, i, j+1) && notGoingUp(field, i+1, j))) {
					field[i][j] = 'J'
					edited = true
				} else if (goingUp(field, i+1, j) && goingDown(field, i-1, j)) || (notGoingLeft(field, i, j+1) && notGoingRight(field, i, j-1)) {
					field[i][j] = '|'
				} else if (goingLeft(field, i, j+1) && goingRight(field, i, j-1)) || (notGoingUp(field, i+1, j) && notGoingDown(field, i-1, j)) {
					field[i][j] = '-'
				}
			}
		}
	}
	return edited
}

func score(field [][]byte) int {
	sum := 0
	for i := range field {
		for j, char := range field[i] {
			switch char {
			case '|':
				sum += 2 * (1 + i + (1000 * j))
			case '-':
				sum += 3 * (1 + i + (1000 * j))
			case 'F':
				sum += 5 * (1 + i + (1000 * j))
			case '7':
				sum += 7 * (1 + i + (1000 * j))
			case 'L':
				sum += 11 * (1 + i + (1000 * j))
			case 'J':
				sum += 13 * (1 + i + (1000 * j))
			}
		}
	}
	return sum
}

func goingLeft(field [][]byte, i, j int) bool {
	return i >= 0 && i < len(field) && j >= 0 && j < len(field[i]) && (field[i][j] == '-' || field[i][j] == '7' || field[i][j] == 'J')
}

func goingUp(field [][]byte, i, j int) bool {
	return i >= 0 && i < len(field) && j >= 0 && j < len(field[i]) && (field[i][j] == '|' || field[i][j] == 'L' || field[i][j] == 'J')
}

func goingRight(field [][]byte, i, j int) bool {
	return i >= 0 && i < len(field) && j >= 0 && j < len(field[i]) && (field[i][j] == '-' || field[i][j] == 'L' || field[i][j] == 'F')
}

func goingDown(field [][]byte, i, j int) bool {
	return i >= 0 && i < len(field) && j >= 0 && j < len(field[i]) && (field[i][j] == '|' || field[i][j] == '7' || field[i][j] == 'F')
}

func notGoingLeft(field [][]byte, i, j int) bool {
	return i < 0 || i >= len(field) || j < 0 || j >= len(field[i]) || field[i][j] == '#' || field[i][j] == 'F' || field[i][j] == 'L' || field[i][j] == '|'
}

func notGoingUp(field [][]byte, i, j int) bool {
	return i < 0 || i >= len(field) || j < 0 || j >= len(field[i]) || field[i][j] == '#' || field[i][j] == 'F' || field[i][j] == '7' || field[i][j] == '-'
}

func notGoingRight(field [][]byte, i, j int) bool {
	return i < 0 || i >= len(field) || j < 0 || j >= len(field[i]) || field[i][j] == '#' || field[i][j] == 'J' || field[i][j] == '7' || field[i][j] == '|'
}

func notGoingDown(field [][]byte, i, j int) bool {
	return i < 0 || i >= len(field) || j < 0 || j >= len(field[i]) || field[i][j] == '#' || field[i][j] == 'L' || field[i][j] == 'J' || field[i][j] == '-'
}

func pt2(field [][]byte) {
	links := transform(field)
	done := false
	for !done {
		needed := 0
		for i := range links {
			for j := range links[i] {
				onOrUnknown := 0
				numOn := 0
				for _, check := range []status{links[i][j].u, links[i][j].r, links[i][j].l, links[i][j].d} {
					if check == on {

						onOrUnknown++
						numOn++
					}
					if check == unknown {
						onOrUnknown++
					}
				}
				if numOn != 2 && numOn > 0 {
					fmt.Println(links[i][j])
					needed++
					done = false
				}
				if numOn == 2 && onOrUnknown != 2 {
					if links[i][j].u == unknown {
						links[i][j].u = off
					}
					if links[i][j].d == unknown {
						links[i][j].d = off
					}
					if links[i][j].l == unknown {
						links[i][j].l = off
					}
					if links[i][j].r == unknown {
						links[i][j].r = off
					}
				}

				if onOrUnknown == 2 {
					if links[i][j].u == unknown {
						links[i][j].u = on
					}
					if links[i][j].d == unknown {
						links[i][j].d = on
					}
					if links[i][j].l == unknown {
						links[i][j].l = on
					}
					if links[i][j].r == unknown {
						links[i][j].r = on
					}
				}
				if links[i][j].u == on {
					links[i-1][j].d = on
				} else if links[i][j].u == off && i > 0 {
					links[i-1][j].d = off
				} else if links[i][j].u == unknown {
					if links[i-1][j].d == on {
						links[i][j].u = on
					} else if inChain(links, i, j, i-1, j) {
						links[i][j].u = off
					}
				}
				if links[i][j].d == on {
					links[i+1][j].u = on
				} else if links[i][j].d == off && i < len(links)-1 {
					links[i+1][j].u = off
				} else if links[i][j].d == unknown {
					if links[i+1][j].u == on {
						links[i][j].d = on
					} else if inChain(links, i, j, i+1, j) {
						links[i][j].d = off
						// links[i+1][j].u = off
					}
				}

				if links[i][j].l == on {
					links[i][j-1].r = on
				} else if links[i][j].l == off && j > 0 {
					links[i][j-1].r = off
				} else if links[i][j].l == unknown {
					if links[i][j-1].r == on {
						links[i][j].l = on
					} else if inChain(links, i, j, i, j-1) {
						links[i][j].l = off
						// links[i][j-1].r = off
					}
				}

				if links[i][j].r == on {
					links[i][j+1].l = on
				} else if links[i][j].r == off && j < len(links[i])-1 {
					links[i][j+1].l = off
				} else if links[i][j].r == unknown {
					if links[i][j+1].l == on {
						links[i][j].r = on
					} else if inChain(links, i, j, i, j+1) {
						links[i][j].r = off
						// links[i][j+1].l = off
					}
				}

			}
		}
		if needed == 0 {
			done = true
		}
	}
	for i, row := range links {
		for j, l := range row {
			switch l {
			case fLink:
				field[i][j] = 'F'
			case jLink:
				field[i][j] = 'J'
			case sevenLink:
				field[i][j] = '7'
			case lLink:
				field[i][j] = 'L'
			case hzLink:
				field[i][j] = '-'
			case vertLink:
				field[i][j] = '|'
			}
		}
	}
	fmt.Println(score(field))
}

func transform(field [][]byte) [][]link {
	l := make([][]link, len(field))
	for i := range l {
		l[i] = make([]link, len(field[i]))
		for j, char := range field[i] {
			switch char {
			case 'F':
				l[i][j] = fLink
			case 'J':
				l[i][j] = jLink
			case '7':
				l[i][j] = sevenLink
			case 'L':
				l[i][j] = lLink
			case '-':
				l[i][j] = hzLink
			case '|':
				l[i][j] = vertLink
			case '.':
				l[i][j] = dotLink
			case '#':
				l[i][j] = offLink
			}
			if i == 0 {
				l[i][j].u = off
			}
			if j == 0 {
				l[i][j].l = off
			}
			if i == len(l)-1 {
				l[i][j].d = off
			}
			if j == len(l[i])-1 {
				l[i][j].r = off
			}
		}
	}
	return l
}

func inChain(links [][]link, x1, y1, x2, y2 int) bool {
	queue := make([][2]int, 0)
	queue = append(queue, [2]int{x1, y1})
	visited := make(map[[2]int]bool)
	if x1 < 0 || y1 < 0 || x1 >= len(links) || y1 >= len(links[x1]) {
		return false
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur[0] == x2 && cur[1] == y2 {
			return true
		}
		if visited[cur] {
			continue
		}
		visited[cur] = true
		l := links[cur[0]][cur[1]]
		if l.u == on {
			queue = append(queue, [2]int{cur[0] - 1, cur[1]})
		}
		if l.d == on {
			queue = append(queue, [2]int{cur[0] + 1, cur[1]})
		}
		if l.l == on {
			queue = append(queue, [2]int{cur[0], cur[1] - 1})
		}
		if l.r == on {
			queue = append(queue, [2]int{cur[0], cur[1] + 1})
		}

	}
	return false
}

type link struct {
	u, d, l, r status
}

type status int

const (
	doesnotmatter status = -2
	unknown       status = -1
	off           status = 0
	on            status = 1
)

var (
	fLink     link = link{u: off, d: on, l: off, r: on}
	jLink     link = link{u: on, d: off, l: on, r: off}
	lLink     link = link{u: on, d: off, l: off, r: on}
	sevenLink link = link{u: off, d: on, l: on, r: off}
	hzLink    link = link{u: off, d: off, l: on, r: on}
	vertLink  link = link{l: off, r: off, u: on, d: on}
	offLink   link = link{off, off, off, off}
	dotLink        = link{unknown, unknown, unknown, unknown}
)
