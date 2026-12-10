package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/geofpwhite/pq"
)

func main() {
	regions := parse()
	nums := make([]int, len(regions))
	p2 := 1
	p1 := 1
	for i, r := range regions {
		fmt.Println(i)
		p11 := r.distancesToShelters()
		fmt.Println(p11, "p1")
		p1 *= p11
	}
	fmt.Println(p1)
	slices.SortFunc(regions, func(a, b region) int { return len(a.robots) - len(b.robots) })
	for i, r := range regions {
		fmt.Println(i)
		p21 := r.bfsBroadcastFast()
		fmt.Println(p21, "p2")
		p2 *= p21
	}
	fmt.Println(p1, nums, p2)
}

func parse() []region {
	f, err := os.Open("inputs/d10.txt")
	// f, err := os.Open("inputs/d10test.txt")
	if err != nil {
		panic(err)
	}
	regions := make([]region, 1)
	regions[0] = region{make(map[[2]int]bool), make(map[[2]int]bool), make(map[[2]int]bool)}
	scanner := bufio.NewScanner(f)
	x := 0
	regionNumber := 0
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.Trim(line, " \r\n")
		if line == "" {
			x = 0
			regionNumber++
			regions = append(regions, region{make(map[[2]int]bool), make(map[[2]int]bool), make(map[[2]int]bool)})
			continue
		}
		for y, char := range line {
			switch char {
			case '#':
				continue
			case '@':
				regions[regionNumber].robots[[2]int{x, y}] = true
				regions[regionNumber].paths[[2]int{x, y}] = true
			case '.':
				regions[regionNumber].paths[[2]int{x, y}] = true
			case 'S':
				regions[regionNumber].shelters[[2]int{x, y}] = true
				regions[regionNumber].paths[[2]int{x, y}] = true
			}
		}
		x++

	}
	return regions
}

type region struct {
	paths    map[[2]int]bool
	shelters map[[2]int]bool
	robots   map[[2]int]bool
}

func (r *region) distancesToShelters() int {
	distances := make([]distanceStruct, 0)
	for coords := range r.robots {
		distancesToShelters := r.bfs(coords[0], coords[1])
		for to, d := range distancesToShelters {
			dStruct := distanceStruct{coords[0], coords[1], to[0], to[1], d}
			distances = append(distances, dStruct)
		}
	}
	visited := make(map[[2]int]bool)
	slices.SortFunc(distances, func(a, b distanceStruct) int {
		return b.distance - a.distance
	})
	count := 0
	fmt.Println(distances)
	for _, d := range distances {
		if visited[[2]int{d.bx, d.by}] || visited[[2]int{d.ax, d.ay}] {
			continue
		}
		visited[[2]int{d.ax, d.ay}] = true
		visited[[2]int{d.bx, d.by}] = true
		count += d.distance
	}
	return count
}

type distanceStruct struct {
	ax, ay, bx, by int
	distance       int
}

func (r *region) bfs(x, y int) map[[2]int]int {
	m := make(map[[2]int]int)
	visited := make(map[[2]int]int)
	queue := make([]queueNode, 0)

	queue = append(queue, queueNode{x, y, 0})
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if r.shelters[[2]int{cur.x, cur.y}] {
			if value, ok := visited[[2]int{cur.x, cur.y}]; (ok && value > cur.distance) || !ok {
				m[[2]int{cur.x, cur.y}] = cur.distance
			}
		}
		if value, ok := visited[[2]int{cur.x, cur.y}]; ok && value < cur.distance {
			continue
		}
		visited[[2]int{cur.x, cur.y}] = cur.distance
		for dx := -1; dx < 2; dx++ {
			for dy := -1; dy < 2; dy++ {
				if (dx == 0 && dy == 0) || (dx != 0 && dy != 0) {
					continue
				}
				if v, ok := visited[[2]int{cur.x + dx, cur.y + dy}]; r.paths[[2]int{cur.x + dx, cur.y + dy}] && (!ok || (ok && v > cur.distance+1)) {
					queue = append(queue, queueNode{cur.x + dx, cur.y + dy, cur.distance + 1})
				}
			}
		}
	}
	return m
}

func (r *region) distancesToShelter() map[[2]int]int {
	distances := make(map[[2]int]int)
	queue := make([]queueNode, 0)
	for coords := range r.shelters {
		queue = append(queue, queueNode{coords[0], coords[1], 0})
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		distance, ok := distances[[2]int{cur.x, cur.y}]
		if ok && distance < cur.distance {
			continue
		}
		distances[[2]int{cur.x, cur.y}] = cur.distance
		for dx := -1; dx < 2; dx++ {
			for dy := -1; dy < 2; dy++ {
				if (dx == 0 && dy == 0) || (dx != 0 && dy != 0) {
					continue
				}
				newX, newY := cur.x+dx, cur.y+dy
				if r.paths[[2]int{newX, newY}] {
					queue = append(queue, queueNode{newX, newY, cur.distance + 1})
				}
			}
		}
	}
	for coords := range r.shelters {
		distances[coords] = 0
	}
	return distances
}

func (r *region) bfsBroadcast() int {
	visited := make(map[string]int)
	queue := pq.NewPriorityQueue(func(a, b queueNodeBroadcast) int {
		if a.distance == b.distance {
			return a.totalDistances - b.totalDistances
		}
		return a.distance - b.distance
	})
	distances := r.distancesToShelter()
	totaldistance := 0
	for coords := range r.robots {
		totaldistance += distances[coords]
	}
	first := queueNodeBroadcast{totalDistances: totaldistance}

	sheltersSerialized := make([][2]int, 0, len(r.shelters))
	for c := range r.shelters {
		sheltersSerialized = append(sheltersSerialized, c)
	}
	qnb := queueNodeBroadcast{robots: sheltersSerialized}
	successString := qnb.serialize()
	// fmt.Println(successString, "success")
	for i := range r.robots {
		first.robots = append(first.robots, i)
	}
	queue.Push(first)
	for queue.Len() > 0 {
		// fmt.Println(queue.Len())
		cur, ok := queue.Pop()
		if !ok {
			break
		}
		serialized := cur.serialize()
		// fmt.Println(serialized)
		// fmt.Println(successString)
		if serialized == successString {
			fmt.Println(cur.path, len(cur.path))
			return cur.distance
		}
		if _, ok := visited[serialized]; ok {
			continue
		}
		visited[serialized] = cur.distance
		// toAdd := make([]queueNodeBroadcast,0)
		for dx := -1; dx < 2; dx++ {
			for dy := -1; dy < 2; dy++ {
				if (dx == 0 && dy == 0) || (dx != 0 && dy != 0) {
					continue
				}

				copyRobots := make([][2]int, len(cur.robots))
				copy(copyRobots, cur.robots)
				valid := false
				distanceDiff := 0
				onlyIllegal := true
				for i, coords := range cur.robots {
					hold := [2]int{coords[0] + dx, coords[1] + dy}
					if r.paths[hold] {
						onlyIllegal = false
						copyRobots[i] = hold

						if dHold, ok := distances[hold]; ok && dHold < distances[coords] {
							distanceDiff--
							valid = true
						} else if ok && dHold > distances[coords] {
							distanceDiff++
						}
					} else {
						valid = true
					}
				}
				// fmt.Println(valid)
				if valid && !onlyIllegal {
					// fmt.Println(copyRobots, successString, cur.path+dir)

					queue.Push(queueNodeBroadcast{copyRobots, cur.distance + 1, "", cur.totalDistances + distanceDiff})
				} else {
					// fmt.Println(copyRobots, cur.path+dir, "invalid")
				}
			}
		}
	}
	// fmt.Println(len(m), len(visited))
	return -1
}

type queueNode struct {
	x, y     int
	distance int
}
type queueNodeBroadcast struct {
	robots         [][2]int
	distance       int
	path           string
	totalDistances int
}

func (qnb *queueNodeBroadcast) serialize() string {
	s := ""
	slices.SortFunc(qnb.robots, func(a, b [2]int) int {
		if a[0] == b[0] {
			return a[1] - b[1]
		}
		return a[0] - b[0]
	})
	for i, coord := range qnb.robots {
		s += "(" + strconv.Itoa(coord[0]) + "," + strconv.Itoa(coord[1]) + ")"
		if i < len(qnb.robots)-1 {
			s += ","
		}
	}
	return s
}

// ---- A* broadcast search with a pairwise lower bound ----

const unreachable = math.MaxInt32

var dirs = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// robotGraph is one robot's reachable cells, re-indexed 0..n-1 (start is 0).
type robotGraph struct {
	start   uint16
	next    [][4]uint16   // next[cell][dir]: where the robot ends up
	prev    [4][][]uint16 // prev[dir][cell]: cells that move to cell under dir
	shelter []bool
}

func (r *region) robotGraph(start [2]int) robotGraph {
	idx := map[[2]int]int{start: 0}
	cells := [][2]int{start}
	for i := 0; i < len(cells); i++ {
		for _, d := range dirs {
			n := [2]int{cells[i][0] + d[0], cells[i][1] + d[1]}
			if _, seen := idx[n]; r.paths[n] && !seen {
				idx[n] = len(cells)
				cells = append(cells, n)
			}
		}
	}
	g := robotGraph{next: make([][4]uint16, len(cells)), shelter: make([]bool, len(cells))}
	for d := range 4 {
		g.prev[d] = make([][]uint16, len(cells))
	}
	for i, c := range cells {
		g.shelter[i] = r.shelters[c]
		for d, dd := range dirs {
			j, ok := idx[[2]int{c[0] + dd[0], c[1] + dd[1]}]
			if !ok {
				j = i // wall: stay put
			}
			g.next[i][d] = uint16(j)
			g.prev[d][j] = append(g.prev[d][j], uint16(i))
		}
	}
	return g
}

// pairDistances gives the exact number of broadcasts needed to get robots a
// and b onto shelters at the same time, for every combination of their
// positions (backward BFS from all goal pairs).
func pairDistances(a, b robotGraph) []int32 {
	na, nb := len(a.next), len(b.next)
	dist := make([]int32, na*nb)
	for i := range dist {
		dist[i] = unreachable
	}
	queue := []int{}
	for i := range na {
		for j := range nb {
			if a.shelter[i] && b.shelter[j] {
				dist[i*nb+j] = 0
				queue = append(queue, i*nb+j)
			}
		}
	}
	for q := 0; q < len(queue); q++ {
		s := queue[q]
		i, j := s/nb, s%nb
		for d := range 4 {
			for _, pi := range a.prev[d][i] {
				for _, pj := range b.prev[d][j] {
					p := int(pi)*nb + int(pj)
					if dist[p] == unreachable {
						dist[p] = dist[s] + 1
						queue = append(queue, p)
					}
				}
			}
		}
	}
	return dist
}

type astarNode struct {
	state []uint16
	g, f  int
}

// bfsBroadcastFast finds the fewest broadcasts after which every robot is on
// a shelter at the same moment. The lower bound is the max over robot pairs
// of the exact pair distance, which never overestimates.
func (r *region) bfsBroadcastFast() int {
	graphs := make([]robotGraph, 0, len(r.robots))
	for c := range r.robots {
		graphs = append(graphs, r.robotGraph(c))
	}
	if len(graphs) == 0 {
		return 0
	}
	if len(graphs) == 1 {
		graphs = append(graphs, graphs[0]) // pairing a robot with itself is exact
	}
	n := len(graphs)

	type pair struct {
		i, j int
		dist []int32
	}
	pairs := []pair{}
	for i := range n {
		for j := i + 1; j < n; j++ {
			pairs = append(pairs, pair{i, j, pairDistances(graphs[i], graphs[j])})
		}
	}
	h := func(s []uint16) int {
		best := 0
		for _, p := range pairs {
			v := int(p.dist[int(s[p.i])*len(graphs[p.j].next)+int(s[p.j])])
			if v > best {
				best = v
			}
		}
		return best
	}
	key := func(s []uint16) string {
		b := make([]byte, 2*len(s))
		for i, v := range s {
			b[2*i], b[2*i+1] = byte(v), byte(v>>8)
		}
		return string(b)
	}

	start := make([]uint16, n)
	for i, g := range graphs {
		start[i] = g.start
	}
	if h(start) >= unreachable {
		return -1
	}
	best := map[string]int{key(start): 0}
	open := pq.NewPriorityQueue(func(a, b astarNode) int {
		if a.f == b.f {
			return b.g - a.g // prefer deeper nodes on ties
		}
		return a.f - b.f
	})
	open.Push(astarNode{start, 0, h(start)})
	for open.Len() > 0 {
		cur, ok := open.Pop()
		if !ok {
			break
		}
		if cur.g > best[key(cur.state)] {
			continue // stale entry
		}
		if cur.f == cur.g { // h == 0: every robot is on a shelter
			return cur.g
		}
		for d := range 4 {
			next := make([]uint16, n)
			for i, g := range graphs {
				next[i] = g.next[cur.state[i]][d]
			}
			hn := h(next)
			if hn >= unreachable {
				continue
			}
			k := key(next)
			if old, ok := best[k]; ok && old <= cur.g+1 {
				continue
			}
			best[k] = cur.g + 1
			open.Push(astarNode{next, cur.g + 1, cur.g + 1 + hn})
		}
	}
	return -1
}
