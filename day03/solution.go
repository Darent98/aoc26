package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed example.txt
var example string

//go:embed example2.txt
var example2 string

//go:embed input.txt
var input string

func main() {
	exampleRows := strings.Split(example, "\n")
	example2Rows := strings.Split(example2, "\n")
	inputRows := strings.Split(input, "\n")

	solve(exampleRows)
	solve(inputRows)

	solve2(example2Rows)
	solve2(inputRows)

}

func solve(rows []string) {
	res := 0
	for i, row := range rows {
		if i == len(rows)-2 {
			continue
		}
		for j, r := range row {
			if j == len(row)-1 {
				continue
			}
			if r != '#' {
				continue
			}
			// on y - 1 because input has an empty row at the end
			for k := 1; k+i < len(rows)-1 && k+j < len(row); k++ {
				if rows[i][j+k] == '#' && rows[i+k][j] == '#' && rows[i+k][j+k] == '#' {
					res++
				}
			}
		}
	}

	fmt.Println("The result of part 1 is:", res)
}

func solve2(rows []string) {
	res := 0
	for i, row := range rows {
		if i == len(rows)-2 {
			continue
		}
		for j, r := range row {
			if j == len(row)-1 {
				continue
			}
			if r != '#' {
				continue
			}
			// on y - 1 because input has an empty row at the end
			for k := 1; k+i < len(rows)-1 || k+j < len(row); k++ {
				if k+i < len(rows)-1 && k+j < len(row) && rows[i][j+k] == '#' && rows[i+k][j] == '#' && rows[i+k][j+k] == '#' {
					res++
				}
				if k > 1 {
					for l := 1; l < k; l++ {
						xAdd := l
						yAdd := k - l
						// fmt.Printf("i: %d, j: %d, k: %d, l: %d, xAdd: %d, yAdd: %d\n", i, j, k, l, xAdd, yAdd)
						if ((i+yAdd < len(rows)-1 && j+xAdd < len(row)) && rows[i+yAdd][j+xAdd] == '#') &&
							(i+xAdd < len(rows)-1 && j-yAdd >= 0) && rows[i+xAdd][j-yAdd] == '#' &&
							(i+yAdd+xAdd < len(rows)-1 && j+xAdd-yAdd < len(row)) && rows[i+yAdd+xAdd][j+xAdd-yAdd] == '#' {
							res++
						}
					}
				}
			}
		}
	}

	fmt.Println("The result of part 2 is:", res)
}
