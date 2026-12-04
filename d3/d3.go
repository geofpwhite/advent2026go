package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func parse() []string {
	c, err := os.ReadFile("inputs/d3.txt")
	// c, err := os.ReadFile("inputs/d3test.txt")
	if err != nil {
		panic(err)
	}
	lines := strings.Split(strings.Trim(string(c), " \n\r"), "\n")
	for i := range lines {
		lines[i] = strings.Trim(lines[i], " \n\r")
	}
	return lines
}

func main() {
	now := time.Now()
	field := parse()
	m := make([][2]int, 0)
	for i := range field {
		for j := range field {
			if field[i][j] == '#' {
				m = append(m, [2]int{i, j})
			}
		}
	}
	count := 0

	for i := range field {
		for j := range field[i] {
			for ix := 1; ix < min(len(field[i])-j, len(field)-i); ix++ {
				if check(field, i, j, ix) {
					count++
				}
			}
		}
	}

	fmt.Println(count)
	fmt.Println(time.Since(now))
	fmt.Println(part2(m, field, count))
	fmt.Println(time.Since(now))
	complexCoords := make([]complex128, len(m))
	complexMap := make(map[complex128]bool)
	for i, x := range m {
		complexCoords[i] = complex(float64(x[0]), float64(x[1]))
		complexMap[complexCoords[i]] = true
	}
	now = time.Now()
	fmt.Println(part2complex(complexCoords, field))
	fmt.Println(time.Since(now))
}

func part2complex(coordsWithTrees []complex128, field []string) int {
	count := 0
	for xindex, a := range coordsWithTrees {
		for yindex, b := range coordsWithTrees {
			if yindex == xindex {
				continue
			}
			d := (b - a) * 1i
			check1 := d + a
			check2 := d + b
			rc1 := int(real(check1))
			rc2 := int(real(check2))
			ic1 := int(imag(check1))
			ic2 := int(imag(check2))
			if rc1 >= len(field) || rc1 < 0 || rc2 < 0 || rc2 >= len(field) || ic1 >= len(field) || ic1 < 0 || ic2 < 0 || ic2 >= len(field) {
				continue
			}
			if field[rc1][ic1] == '#' && field[rc2][ic2] == '#' {
				count++
			}
		}
	}
	return count / 4
}

func part2(coordsWithTrees [][2]int, field []string, part1count int) int {
	count := 0
	for xindex, coords := range coordsWithTrees {
		i, j := coords[0], coords[1]
		for yindex := range coordsWithTrees {
			if yindex == xindex {
				continue
			}
			i2, j2 := coordsWithTrees[yindex][0], coordsWithTrees[yindex][1]
			if i2 <= i || j2 <= j {
				continue
			}
			if checkRotated(field, i, j, i2, j2) {
				count++
			}
		}
	}
	return count + part1count
}

func check(field []string, x, y, size int) bool {
	if x < 0 || y < 0 || x+size >= len(field) || y+size >= len(field[0]) {
		return false
	}
	if field[x][y] != '#' {
		return false
	}
	return field[x+size][y] == '#' && field[x][y+size] == '#' && field[x+size][y+size] == '#'
}

func checkRotated(field []string, x, y, topRightX, topRightY int) bool {
	if x < 0 || y < 0 || topRightX >= len(field) || topRightY >= len(field[0]) {
		return false
	}
	if field[x][y] != '#' {
		return false
	}
	// bottom right is topRightX-(topRightY-y),topRightY+(topRightx-x)
	// bottom left is x-(topRightY-y),y+(topRightX-x)
	// fmt.Println(x, y, topRightX, topRightY, x-(topRightY-y), y+(topRightX-x), topRightX-(topRightY-y), topRightY+(topRightX-x))
	if x-(topRightY-y) < 0 || y+topRightX-x >= len(field) || topRightY+topRightX-x >= len(field) {
		return false
	}
	return field[topRightX-(topRightY-y)][topRightY+(topRightX-x)] == '#' && field[x-(topRightY-y)][y+(topRightX-x)] == '#' && field[topRightX][topRightY] == '#'
}
