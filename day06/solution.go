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

//go:embed input.txt
var input string

func main() {
	exampleRows := strings.Split(example, "\n")
	inputRows := strings.Split(input, "\n")

	solve(exampleRows)
	solve(inputRows)
	//
	// 	solve2(exampleRows)
	solve2(inputRows)

}

func solve(rows []string) {
	matrix := getMatrix(rows)
	y := len(matrix) / 2
	x := len(matrix[0]) / 2
	res := matrix[y][x]

	fmt.Println("The result of part 1 is:", res)
}

func solve2(rows []string) {
	// 	matrix := getMatrix(rows)
	//
	// 	for _, row := range matrix {
	// 		fmt.Println(row)
	// 	}
	// fmt.Println("The result of part 2 is:", "res")
}

func insertIntoMap(numbers map[string][]string, key string, values []string) {
	merged := slices.Concat(numbers[key], values)
	slices.Sort(merged)
	numbers[key] = slices.Compact(merged)
}

func insertIntoMatrix(matrix *[][]string, y int, value string) {
	if len(*matrix) != y+1 {
		*matrix = append(*matrix, []string{value})
		return
	}
	(*matrix)[y] = append((*matrix)[y], value)
}

func getMatrix(rows []string) [][]string {
	numbers := make(map[string][]string)
	for i, row := range rows {
		// skip last empty line
		if i == len(rows)-1 {
			continue
		}
		splitted := strings.Split(row, "-")
		connected := strings.Split(splitted[1], ",")
		insertIntoMap(numbers, splitted[0], connected)
		for _, c := range connected {
			insertIntoMap(numbers, c, []string{splitted[0]})
		}
	}

	corners := []string{}
	for key, values := range numbers {
		if len(values) == 2 {
			corners = append(corners, key)
		}
	}
	matrix := [][]string{}
	added := []string{}
	x, y := 0, 0
	// init
	insertIntoMatrix(&matrix, y, corners[0])
	added = append(added, corners[0])
	corners = corners[1:]
	x++
	for len(corners) > 0 {
		var prev string
		if x == 0 {
			prev = matrix[y-1][x]
		} else {
			prev = matrix[y][x-1]
		}
		toSearch := numbers[prev]
		slices.SortFunc(toSearch, func(a, b string) int {
			return cmp.Compare(len(numbers[a]), len(numbers[b]))
		})
		for _, s := range toSearch {
			// skip if this is already added
			if slices.Contains(added, s) {
				continue
			}
			// skip if the number above this place does not have me (s) as a connection
			if y != 0 && !slices.Contains(numbers[matrix[y-1][x]], s) {
				continue
			}
			insertIntoMatrix(&matrix, y, s)
			added = append(added, s)
			switch len(numbers[s]) {
			case 2:
				ci := slices.Index(corners, s)
				corners = slices.Delete(corners, ci, ci+1)
				if x == 0 {
					x++
				} else {
					y++
					x = 0
				}
			case 3:
				if y > 0 && len(matrix[y]) == len(matrix[y-1]) {
					y++
					x = 0
				} else {
					x++
				}
			case 4:
				x++
			}
			break
		}
	}
	return matrix
}
