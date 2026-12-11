package main

import (
	"bufio"
	"cmp"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type rule struct {
	add           int
	accMultiplier int
	condition     []string
}

func parse() []rule {
	rules := make([]rule, 0)
	f, err := os.Open("inputs/d11.txt")
	// f, err := os.Open("inputs/d11test.txt")
	if err != nil {
		panic(err)
	}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		r := rule{}
		words := strings.Split(line, " ")[2:]
		if words[0] == "acc" {
			r.accMultiplier = 1
			n, err := strconv.Atoi(words[2])
			if err != nil {
				panic(err)
			}
			if words[1] == "-" {
				r.add = -n
			} else {
				r.add = n
			}
		} else {
			n, err := strconv.Atoi(words[0])
			if err != nil {
				panic(err)
			}
			r.add = n
			if words[1] == "-" {
				r.accMultiplier = -1
			} else {
				r.accMultiplier = 1
			}
		}
		r.condition = words[3:]
		rules = append(rules, r)
	}
	return rules
}

func main() {
	rules := parse()
	fmt.Println(rules)
	acc := 2026
	for _, r := range rules {
		acc = r.apply(acc)
	}
	fmt.Println(acc)
	accs := [][2]int{{2026, 2026}}
	for i := len(rules) - 1; i > -1; i-- {
		accs = rules[i].nextPart2(accs)
		// fmt.Println(i)
	}
	x := 0
	for _, interval := range accs {
		x += (interval[1] - interval[0]) + 1
	}
	slices.SortFunc(accs, func(a, b [2]int) int {
		return a[0] - b[0]
	})
	fmt.Println(x)
}

func (r *rule) apply(acc int) int {
	if len(r.condition) == 4 {
		if r.condition[1] != "acc" {
			r.condition[1], r.condition[3] = r.condition[3], r.condition[1]
			if r.condition[2] == "<" {
				r.condition[2] = ">"
			} else {
				r.condition[2] = "<"
			}
		}
		n, err := strconv.Atoi(r.condition[3])
		if err != nil {
			panic(err)
		}
		if (r.condition[2] == "<" && acc < n) || (r.condition[2] == ">" && acc > n) {
			return (acc * r.accMultiplier) + r.add
		} else {
			return acc
		}
	}
	return (acc * r.accMultiplier) + r.add
}

// (2acc - r.add)/r.accMultiplier

func (r *rule) nextPart2(accs [][2]int) [][2]int {
	toAdd := make([][2]int, 0)
	for i := range accs {
		if len(r.condition) == 0 {
			a, b := (accs[i][0]-r.add)/r.accMultiplier, (accs[i][1]-r.add)/r.accMultiplier
			toAdd = append(toAdd, [2]int{min(a, b), max(a, b)})
			continue
		}
		x1 := (accs[i][0] - r.add) / r.accMultiplier
		x2 := (accs[i][1] - r.add) / r.accMultiplier
		x1, x2 = min(x1, x2), max(x1, x2)
		ruleIntervals := [2][2]int{{}}
		n, _ := strconv.Atoi(r.condition[3])
		if r.condition[2] == ">" {
			ruleIntervals = [2][2]int{{n + 1, math.MaxInt}, {math.MinInt, n}}
		}
		if r.condition[2] == "<" {
			ruleIntervals = [2][2]int{{math.MinInt, n - 1}, {n, math.MaxInt}}
		}
		intersectX, intersectsX := [2]int{max(ruleIntervals[0][0], x1), min(ruleIntervals[0][1], x2)}, max(ruleIntervals[0][0], x1) <= min(ruleIntervals[0][1], x2)
		intersectAcc, intersectsAcc := [2]int{max(ruleIntervals[1][0], accs[i][0]), min(ruleIntervals[1][1], accs[i][1])}, max(ruleIntervals[1][0], accs[i][0]) <= min(ruleIntervals[1][1], accs[i][1])

		if intersectsX {
			toAdd = append(toAdd, intersectX)
		}
		if intersectsAcc {
			toAdd = append(toAdd, intersectAcc)
		}

	}
	return merge(toAdd)
}

func merge(ivs [][2]int) [][2]int {
	slices.SortFunc(ivs, func(a, b [2]int) int { return cmp.Compare(a[0], b[0]) })
	out := [][2]int{}
	for _, iv := range ivs {
		if n := len(out); n > 0 && iv[0] <= out[n-1][1]+1 {
			out[n-1][1] = max(out[n-1][1], iv[1])
			continue
		}
		out = append(out, iv)
	}
	return out
}
