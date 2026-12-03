package main

import (
	_ "embed"
	"fmt"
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

	solve2(exampleRows)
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

	fmt.Println("The result of part 2 is:", res)
}
