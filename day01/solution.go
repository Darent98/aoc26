package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed example.txt
var example string

//go:embed input.txt
var input string

func main() {

	solve(strings.Split(example, "\n"))
	solve(strings.Split(input, "\n"))

	solve2(strings.Split(example, "\n"))
	solve2(strings.Split(input, "\n"))
}

func solve(numbers []string) {
	sortedKeys := getSortedSliceOfKeys(numbers, false)
	res := sortedKeys[0] * sortedKeys[1] * sortedKeys[2]
	fmt.Println("The result of part 1 is:", strconv.Itoa(res))
}

func solve2(numbers []string) {
	sortedKeys := getSortedSliceOfKeys(numbers, true)
	res := sortedKeys[0] * sortedKeys[1] * sortedKeys[2]
	fmt.Println("The result of part 2 is:", strconv.Itoa(res))
}

func getSortedSliceOfKeys(numbers []string, asc bool) []int {
	counts := make(map[int]int)

	for _, number := range numbers {
		n, err := strconv.Atoi(number)

		if err != nil {
			continue
		}

		if _, exists := counts[n]; !exists {
			counts[n] = 1
		} else {
			counts[n] += 1
		}
	}

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		if asc {
			return cmp.Compare(counts[a], counts[b])
		}
		return cmp.Compare(counts[b], counts[a])
	})
	return keys
}
