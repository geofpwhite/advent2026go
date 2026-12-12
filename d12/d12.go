package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"strings"
)

type direction int

const (
	north direction = iota
	east
	south
	west
)

var (
	directions = [...]direction{north, east, south, west}
	deltas     = [...]coords{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}
)

type sidePair struct {
	first, second direction
}

type coords struct {
	x, y int
}

type field struct {
	label     byte
	recursive []string
	mundane   []string
}

type roomCosts map[byte]map[sidePair]int

type crossingState struct {
	position coords
	entered  direction
}

type crossingNode struct {
	state crossingState
	cost  int
}

type crossingQueue []crossingNode

func (q crossingQueue) Len() int           { return len(q) }
func (q crossingQueue) Less(i, j int) bool { return q[i].cost < q[j].cost }
func (q crossingQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *crossingQueue) Push(x any)        { *q = append(*q, x.(crossingNode)) }
func (q *crossingQueue) Pop() any {
	nodes := *q
	last := len(nodes) - 1
	node := nodes[last]
	*q = nodes[:last]
	return node
}

func main() {
	rooms := parse()
	distance, ok := leftToRight(rooms, 'T', 8)
	if !ok {
		panic("no east-to-west path through room T")
	}
	fmt.Println(distance)
}

func parse() map[byte]field {
	// f, err := os.Open("inputs/d12.txt")
	f, err := os.Open("inputs/d12test.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	rooms := make(map[byte]field)
	var current field
	recursive := make([]string, 0)
	mundane := make([]string, 0)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if len(recursive) > 0 {
				current.recursive = recursive
				recursive = make([]string, 0)
				continue
			}
			if len(mundane) > 0 {
				current.mundane = mundane
				mundane = make([]string, 0)
			}
			continue
		}

		fields := strings.Fields(line)
		if fields[0] == "Room" {
			if current.label != 0 {
				rooms[current.label] = current
			}
			current = field{label: fields[1][1:2][0]}
			continue
		}
		if line[0] == '.' || line[0] == '#' {
			mundane = append(mundane, line)
		} else {
			recursive = append(recursive, line)
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	if len(recursive) > 0 {
		current.recursive = recursive
	}
	if len(mundane) > 0 {
		current.mundane = mundane
	}
	if current.label != 0 {
		rooms[current.label] = current
	}
	return rooms
}

func leftToRight(rooms map[byte]field, name byte, layers int) (int, bool) {
	room, ok := rooms[name]
	if !ok {
		return 0, false
	}

	mundaneGrids := make(map[byte][]string, len(rooms))
	recursiveGrids := make(map[byte][]string, len(rooms))
	for label, f := range rooms {
		mundaneGrids[label] = f.mundane
		recursiveGrids[label] = f.recursive
	}

	costs := expand(mundaneGrids, baseCellCosts())
	for range layers {
		costs = expand(recursiveGrids, costs)
	}
	distance, ok := crossings(room.recursive, costs)[makeSidePair(east, west)]
	return distance, ok
}

func baseCellCosts() roomCosts {
	open := make(map[sidePair]int, 6)
	for first := north; first <= west; first++ {
		for second := first + 1; second <= west; second++ {
			open[sidePair{first, second}] = 0
		}
	}
	return roomCosts{
		'.': open,
		'#': {},
	}
}

func expand(grids map[byte][]string, costs roomCosts) roomCosts {
	expanded := make(roomCosts, len(grids))
	for label, grid := range grids {
		expanded[label] = crossings(grid, costs)
	}
	return expanded
}

func crossings(grid []string, costs roomCosts) map[sidePair]int {
	result := make(map[sidePair]int, 6)
	if len(grid) == 0 || len(grid[0]) == 0 {
		return result
	}

	height, width := len(grid), len(grid[0])
	doors := [...]coords{
		{0, width / 2},
		{height / 2, width - 1},
		{height - 1, width / 2},
		{height / 2, 0},
	}

	for start := north; start < west; start++ {
		startState := crossingState{doors[start], start}
		distances := map[crossingState]int{startState: 0}
		queue := &crossingQueue{{state: startState}}
		heap.Init(queue)

		for queue.Len() > 0 {
			current := heap.Pop(queue).(crossingNode)
			if current.cost != distances[current.state] {
				continue
			}
			cell := grid[current.state.position.x][current.state.position.y]
			for _, exit := range directions {
				if exit == current.state.entered {
					continue
				}
				cellCost, ok := costs[cell][makeSidePair(current.state.entered, exit)]
				if !ok {
					continue
				}

				if exit > start && current.state.position == doors[exit] {
					pair := makeSidePair(start, exit)
					distance := current.cost + cellCost
					if old, exists := result[pair]; !exists || distance < old {
						result[pair] = distance
					}
				}

				delta := deltas[exit]
				nextPosition := coords{
					current.state.position.x + delta.x,
					current.state.position.y + delta.y,
				}
				if nextPosition.x < 0 || nextPosition.x >= height ||
					nextPosition.y < 0 || nextPosition.y >= len(grid[nextPosition.x]) {
					continue
				}
				nextState := crossingState{nextPosition, opposite(exit)}
				nextCost := current.cost + cellCost + 1
				if old, exists := distances[nextState]; exists && old <= nextCost {
					continue
				}
				distances[nextState] = nextCost
				heap.Push(queue, crossingNode{state: nextState, cost: nextCost})
			}
		}
	}
	return result
}

func makeSidePair(a, b direction) sidePair {
	if a > b {
		a, b = b, a
	}
	return sidePair{a, b}
}

func opposite(side direction) direction {
	return (side + 2) % 4
}
