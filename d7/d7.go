package main

import (
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
)

func main() {
	m, lines := parse()
	fmt.Println(m, len(m))
	fmt.Println(m["PHJDF"], m["KBH"], m["KJVT"], m["QRVB"])
	queue := make([]string, 0)
	queue = append(queue, "X")
	visited := make(map[string]bool)
	betweens := make(map[string][][2]string)
	for _, line := range lines {
		if strings.Contains(line, "between") {
			split := strings.Split(line, " ")
			a, b, c := split[0], split[3], split[5]
			betweens[a] = append(betweens[a], [2]string{b, c})
		}
	}
	for _, v := range betweens {
		if len(v) < 2 {
			continue
		}
		for i, val := range v {
			for j, valj := range v {
				if j == i {
					continue
				}
				if val[0] == valj[1] {
					if coord, ok := m[val[1]]; ok {
						m[valj[0]] = coord
						continue
					}
					if coord, ok := m[valj[0]]; ok {
						m[val[1]] = coord
						continue
					}
				}
				if val[1] == valj[1] {
					if coord, ok := m[val[0]]; ok {
						m[valj[0]] = coord
						continue
					}
					if coord, ok := m[valj[0]]; ok {
						m[val[0]] = coord
						continue
					}
				}
				if val[1] == valj[0] {
					if coord, ok := m[val[0]]; ok {
						m[valj[1]] = coord
						continue
					}
					if coord, ok := m[valj[1]]; ok {
						m[val[0]] = coord
						continue
					}
				}
				if val[0] == valj[0] {
					if coord, ok := m[val[1]]; ok {
						m[valj[1]] = coord
						continue
					}
					if coord, ok := m[valj[1]]; ok {
						m[val[1]] = coord
						continue
					}
				}
			}
		}
	}
	// m["GQJSSF"] = m["DQD"]
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if visited[cur] {
			continue
		}
		if coord, ok := m[cur]; ok {
			fmt.Println(cur, "at", coord)
			visited[cur] = true
			continue
		}

		betweens := make(map[string][][2]string)
		for _, line := range lines {
			if strings.Contains(line, "between") {
				split := strings.Split(line, " ")
				a, b, c := split[0], split[3], split[5]
				betweens[a] = append(betweens[a], [2]string{b, c})
			}
		}
		for _, v := range betweens {
			if len(v) < 2 {
				continue
			}
			for i, val := range v {
				for j, valj := range v {
					if j == i {
						continue
					}
					if val[0] == valj[1] {
						if coord, ok := m[val[1]]; ok {
							m[valj[0]] = coord
							continue
						}
						if coord, ok := m[valj[0]]; ok {
							m[val[1]] = coord
							continue
						}
					}
					if val[1] == valj[1] {
						if coord, ok := m[val[0]]; ok {
							m[valj[0]] = coord
							continue
						}
						if coord, ok := m[valj[0]]; ok {
							m[val[0]] = coord
							continue
						}
					}
					if val[1] == valj[0] {
						if coord, ok := m[val[0]]; ok {
							m[valj[1]] = coord
							continue
						}
						if coord, ok := m[valj[1]]; ok {
							m[val[0]] = coord
							continue
						}
					}
					if val[0] == valj[0] {
						if coord, ok := m[val[1]]; ok {
							m[valj[1]] = coord
							continue
						}
						if coord, ok := m[valj[1]]; ok {
							m[val[1]] = coord
							continue
						}
					}
				}
			}
		}
	}
	fmt.Println(m["X"], len(m), m["BPVVJ"], m["TFQJWD"])
	known, unknown := 0, 0
	kVisited := make(map[string]bool)
	for _, l := range lines {
		check := l[:strings.Index(l, " ")]
		if kVisited[check] {
			continue
		}
		kVisited[check] = true
		_, ok := m[check]
		if !ok {
			unknown++
			continue
		}
		known++
	}
	fmt.Println(known, unknown, len(m))

	fmt.Println("X.x via linear solve:", solveX(lines, "X").RatString())
	fmt.Println("X.y via linear solve:", solveY(lines, "X").RatString())
}

type uf struct {
	parent map[string]string
	offX   map[string]int // x(node) - x(parent[node])
}

func (u *uf) find(v string) (string, int) {
	if _, ok := u.parent[v]; !ok {
		u.parent[v] = v
		u.offX[v] = 0
	}
	p := u.parent[v]
	if p == v {
		return v, 0
	}
	root, pOff := u.find(p)
	u.parent[v] = root
	u.offX[v] += pOff // now relative to root
	return root, u.offX[v]
}

// link records x(a) = x(b) + dx.
func (u *uf) link(a, b string, dx int) {
	ra, oa := u.find(a)
	rb, ob := u.find(b)
	if ra == rb {
		return
	}
	u.parent[ra] = rb
	u.offX[ra] = ob + dx - oa
}

func solveX(lines []string, target string) *big.Rat {
	u := &uf{parent: map[string]string{}, offX: map[string]int{}}

	type atRule struct {
		name string
		x    int
	}
	var ats []atRule
	var betweens [][3]string // midpoint, end1, end2

	for _, line := range lines {
		f := strings.Fields(line)
		switch f[2] {
		case "at":
			x, err := strconv.Atoi(strings.Split(f[3], ",")[0])
			if err != nil {
				panic(err)
			}
			ats = append(ats, atRule{f[0], x})
			u.find(f[0])
		case "between": // "A is between B and C"
			betweens = append(betweens, [3]string{f[0], f[3], f[5]})
			u.find(f[0])
			u.find(f[3])
			u.find(f[5])
		default: // "A is dx,dy from B"  =>  x(A) = x(B) + dx
			dx, err := strconv.Atoi(strings.Split(f[2], ",")[0]) // Atoi handles +/-
			if err != nil {
				panic(err)
			}
			u.link(f[0], f[4], dx)
		}
	}

	// Give every group root a column number.
	col := map[string]int{}
	for v := range u.parent {
		r, _ := u.find(v)
		if _, ok := col[r]; !ok {
			col[r] = len(col)
		}
	}
	n := len(col)

	var rows [][]*big.Rat
	newRow := func() []*big.Rat {
		row := make([]*big.Rat, n+1)
		for i := range row {
			row[i] = new(big.Rat)
		}
		return row
	}
	addCoef := func(row []*big.Rat, name string, k int64) int {
		r, off := u.find(name)
		row[col[r]].Add(row[col[r]], big.NewRat(k, 1))
		return off
	}

	for _, a := range ats {
		// x(root) + off = value  =>  x(root) = value - off
		row := newRow()
		off := addCoef(row, a.name, 1)
		row[n].SetInt64(int64(a.x - off))
		rows = append(rows, row)
	}
	for _, b := range betweens {
		// 2*(x(ra)+oa) - (x(rb)+ob) - (x(rc)+oc) = 0
		// =>  2*x(ra) - x(rb) - x(rc) = -2*oa + ob + oc
		row := newRow()
		oa := addCoef(row, b[0], 2)
		ob := addCoef(row, b[1], -1)
		oc := addCoef(row, b[2], -1)
		row[n].SetInt64(int64(-2*oa + ob + oc))
		rows = append(rows, row)
	}
	fmt.Printf("nodes=%d groups=%d equations=%d\n", len(u.parent), n, len(rows))

	pivotRow := make([]int, n)
	for c := range pivotRow {
		pivotRow[c] = -1
	}
	r := 0
	for c := 0; c < n && r < len(rows); c++ {
		p := -1
		for i := r; i < len(rows); i++ {
			if rows[i][c].Sign() != 0 {
				p = i
				break
			}
		}
		if p < 0 {
			continue // free column
		}
		rows[r], rows[p] = rows[p], rows[r]
		inv := new(big.Rat).Inv(rows[r][c])
		for k := range rows[r] {
			rows[r][k].Mul(rows[r][k], inv)
		}
		for i := range rows {
			if i == r || rows[i][c].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Set(rows[i][c])
			for k := range rows[i] {
				rows[i][k].Sub(rows[i][k], new(big.Rat).Mul(factor, rows[r][k]))
			}
		}
		pivotRow[c] = r
		r++
	}

	root, off := u.find(target)
	c := col[root]
	if pivotRow[c] < 0 {
		panic(target + " x is not determined")
	}
	row := rows[pivotRow[c]]
	for k := range n {
		if k != c && row[k].Sign() != 0 {
			panic(target + " x depends on an undetermined node")
		}
	}
	return new(big.Rat).Add(row[n], big.NewRat(int64(off), 1))
}

func solveY(lines []string, target string) *big.Rat {
	u := &uf{parent: map[string]string{}, offX: map[string]int{}}

	type atRule struct {
		name string
		x    int
	}
	var ats []atRule
	var betweens [][3]string // midpoint, end1, end2

	for _, line := range lines {
		f := strings.Fields(line)
		switch f[2] {
		case "at":
			x, err := strconv.Atoi(strings.Split(f[3], ",")[1])
			if err != nil {
				panic(err)
			}
			ats = append(ats, atRule{f[0], x})
			u.find(f[0])
		case "between": // "A is between B and C"
			betweens = append(betweens, [3]string{f[0], f[3], f[5]})
			u.find(f[0])
			u.find(f[3])
			u.find(f[5])
		default: // "A is dx,dy from B"  =>  x(A) = x(B) + dx
			dx, err := strconv.Atoi(strings.Split(f[2], ",")[1]) // Atoi handles +/-
			if err != nil {
				panic(err)
			}
			u.link(f[0], f[4], dx)
		}
	}

	// Give every group root a column number.
	col := map[string]int{}
	for v := range u.parent {
		r, _ := u.find(v)
		if _, ok := col[r]; !ok {
			col[r] = len(col)
		}
	}
	n := len(col)

	var rows [][]*big.Rat
	newRow := func() []*big.Rat {
		row := make([]*big.Rat, n+1)
		for i := range row {
			row[i] = new(big.Rat)
		}
		return row
	}
	addCoef := func(row []*big.Rat, name string, k int64) int {
		r, off := u.find(name)
		row[col[r]].Add(row[col[r]], big.NewRat(k, 1))
		return off
	}

	for _, a := range ats {
		// x(root) + off = value  =>  x(root) = value - off
		row := newRow()
		off := addCoef(row, a.name, 1)
		row[n].SetInt64(int64(a.x - off))
		rows = append(rows, row)
	}
	for _, b := range betweens {
		// 2*(x(ra)+oa) - (x(rb)+ob) - (x(rc)+oc) = 0
		// =>  2*x(ra) - x(rb) - x(rc) = -2*oa + ob + oc
		row := newRow()
		oa := addCoef(row, b[0], 2)
		ob := addCoef(row, b[1], -1)
		oc := addCoef(row, b[2], -1)
		row[n].SetInt64(int64(-2*oa + ob + oc))
		rows = append(rows, row)
	}
	fmt.Printf("nodes=%d groups=%d equations=%d\n", len(u.parent), n, len(rows))

	pivotRow := make([]int, n)
	for c := range pivotRow {
		pivotRow[c] = -1
	}
	r := 0
	for c := 0; c < n && r < len(rows); c++ {
		p := -1
		for i := r; i < len(rows); i++ {
			if rows[i][c].Sign() != 0 {
				p = i
				break
			}
		}
		if p < 0 {
			continue // free column
		}
		rows[r], rows[p] = rows[p], rows[r]
		inv := new(big.Rat).Inv(rows[r][c])
		for k := range rows[r] {
			rows[r][k].Mul(rows[r][k], inv)
		}
		for i := range rows {
			if i == r || rows[i][c].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Set(rows[i][c])
			for k := range rows[i] {
				rows[i][k].Sub(rows[i][k], new(big.Rat).Mul(factor, rows[r][k]))
			}
		}
		pivotRow[c] = r
		r++
	}

	root, off := u.find(target)
	c := col[root]
	if pivotRow[c] < 0 {
		panic(target + " x is not determined")
	}
	row := rows[pivotRow[c]]
	for k := range n {
		if k != c && row[k].Sign() != 0 {
			panic(target + " x depends on an undetermined node")
		}
	}
	return new(big.Rat).Add(row[n], big.NewRat(int64(off), 1))
}

// func find(rules []string, toFind string) coords {
// }

func determineAnyOf3Between(m map[string]coords, line string, visited []bool, visitedIndex int) bool {
	if !strings.Contains(line, "between") {
		return true
	}
	f := strings.Split(line, " ")
	ca, oka := m[f[3]]
	cb, okb := m[f[5]]
	cog, okog := m[f[0]]
	switch {
	case oka && okb && !okog:
		midx := (ca.x + cb.x) / 2
		midy := (ca.y + cb.y) / 2
		m[f[0]] = coords{midx, midy}
		visited[visitedIndex] = true
		fmt.Println("visited")
		return true
	case oka && !okb && okog:
		bx := (cog.x + (cog.x - ca.x))
		by := (cog.y + (cog.y - ca.y))
		m[f[5]] = coords{bx, by}
		visited[visitedIndex] = true
		return true
	case !oka && okb && okog:
		ax := (cog.x + (cog.x - cb.x))
		ay := (cog.y + (cog.y - cb.y))
		m[f[3]] = coords{ax, ay}
		visited[visitedIndex] = true
		return true

	case oka && okb && okog:
		return false
	default:
		return false
	}
}

func parse() (map[string]coords, []string) {
	c, err := os.ReadFile("inputs/d7.txt")
	// c, err := os.ReadFile("inputs/d7test.txt")
	if err != nil {
		panic(err)
	}
	ary := strings.Split(strings.ReplaceAll(string(c), "\r", ""), "\n")
	ary = ary[:len(ary)-1]

	m := make(map[string]coords)
	visited := make([]bool, len(ary))
	prevVisited := 0
	for {
		completed := true
		fmt.Println(m["SHOVEL"], m["X"], m["QRVB"])
		for i, line := range ary {
			// fmt.Println(i, visited[i])
			if line == "" {
				continue
			}
			if visited[i] {
				continue
			}
			completed = false
			if strings.Contains(line, "at") {
				fields := strings.Split(line, " ")
				lbl := fields[0]
				xy := strings.Split(fields[3], ",")
				nx, err := strconv.Atoi(xy[0])
				if err != nil {
					panic(err)
					// continue
				}
				ny, err := strconv.Atoi(xy[1])
				if err != nil {
					panic(err)
					// continue
				}
				fmt.Println(nx, ny)
				m[lbl] = coords{nx, ny}
				visited[i] = true
				completed = false
				continue
			}
			// if strings.Contains(line, "between") {
			// 	f := strings.Split(line, " ")
			// 	ca, ok := m[f[3]]
			// 	if !ok {
			// 		continue
			// 	}
			// 	cb, ok := m[f[5]]
			// 	if !ok {
			// 		continue
			// 	}
			// 	fmt.Println(ca, cb)
			// 	midx := (ca.x + cb.x) / 2
			// 	midy := (ca.y + cb.y) / 2
			// 	m[f[0]] = coords{midx, midy}
			// 	visited[i] = true
			// 	fmt.Println("visited")
			// 	continue
			// }
			if strings.Contains(line, "between") {
				if determineAnyOf3Between(m, line, visited, i) {
					completed = false
				}
				continue
			}
			if strings.Contains(line, "from") {
				f := strings.Split(line, " ")
				from := f[len(f)-1]
				// fmt.Println("from", from)
				diffxdiffy := strings.Split(f[2], ",")
				cfrom, ok := m[from]
				if !ok {
					coriginal, ok := m[f[0]]
					if !ok {
						continue
					}
					newCoords := coords{}
					ndiffx, err := strconv.Atoi(diffxdiffy[0][1:])
					if err != nil {
						panic(err)
					}
					ndiffy, err := strconv.Atoi(diffxdiffy[1][1:])
					if err != nil {
						panic(err)
					}
					fmt.Println(diffxdiffy, ndiffx, ndiffy)
					if diffxdiffy[0][0] == '-' {
						newCoords.x = coriginal.x + ndiffx
					} else {
						newCoords.x = coriginal.x - ndiffx
					}
					if diffxdiffy[1][0] == '-' {
						newCoords.y = coriginal.y + ndiffy
					} else {
						newCoords.y = coriginal.y - ndiffy
					}
					m[from] = newCoords
					visited[i] = true
					completed = false
					continue
				}
				fmt.Println(cfrom, ok)
				newCoords := coords{}
				ndiffx, err := strconv.Atoi(diffxdiffy[0][1:])
				if err != nil {
					panic(err)
				}
				ndiffy, err := strconv.Atoi(diffxdiffy[1][1:])
				if err != nil {
					panic(err)
				}
				fmt.Println(diffxdiffy, ndiffx, ndiffy)
				if diffxdiffy[0][0] == '-' {
					newCoords.x = cfrom.x - ndiffx
				} else {
					newCoords.x = cfrom.x + ndiffx
				}
				if diffxdiffy[1][0] == '-' {
					newCoords.y = cfrom.y - ndiffy
				} else {
					newCoords.y = cfrom.y + ndiffy
				}
				m[f[0]] = newCoords
				completed = false
				visited[i] = true
				continue
			}
			fmt.Println(line)
			panic("ahh")
		}
		if completed {
			fmt.Println("done")
			break
		}

		numVisited := 0
		for _, v := range visited {
			if v {
				numVisited++
			}
		}
		if numVisited == prevVisited {
			break
		}
		prevVisited = numVisited
	}
	return m, ary
}

type coords struct {
	x, y int
}
