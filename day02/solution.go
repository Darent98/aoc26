package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed example.txt
var example string

//go:embed example2.txt
var example2 string

//go:embed input.txt
var input string

var waypoints = map[rune]int{'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5, 'r': 6}

func main() {
	example := []rune(strings.Split(example, "\n")[0])
	example2 := []rune(strings.Split(example2, "\n")[0])
	input := []rune(strings.Split(input, "\n")[0])

	solve(example)
	solve(input)

	solve2(example2)
	solve2(input)

}

func solve(input []rune) {
	res := getDistance(input)
	fmt.Println("The result of part 1 is:", res)
}

func solve2(input []rune) {
	slices.SortFunc(input, func(a, b rune) int {
		return cmp.Compare(waypoints[b], waypoints[a])
	})
	res := getDistance(input)

	fmt.Println("The result of part 2 is:", res)
}

func getDistance(input []rune) int {
	res := 0
	previousWaypoint := 'r'

	for _, rune := range input {
		if rune == ' ' {
			break
		}
		distance := (waypoints[rune] - waypoints[previousWaypoint])
		if distance == 0 {
			res += 6
		} else {
			if distance < 0 {
				res += distance + 6
			} else {
				res += distance
			}
		}
		previousWaypoint = rune
	}
	return res
}
