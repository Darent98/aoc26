package main

import (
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

func main() {
	exampleRows := strings.Split(example, "\n")
	inputRows := strings.Split(input, "\n")

	solve(exampleRows)
	solve(inputRows)

	solve2(example2)
	solve2(input)

}

func solve(rows []string) {

	fmt.Println("The result of part 1 is:", solveBarcodeRows(rows))
}

func solve2(input string) {
	row := []string{strings.ReplaceAll(input, "\n", "")}

	fmt.Println("The result of part 2 is:", solveBarcodeRows(row))
}

func solveBarcodeRows(rows []string) int {
	res := 0

	for _, row := range rows {
		// skip last empty row
		if len(row) == 0 {
			continue
		}
		row = strings.TrimSpace(row)
		runesUnique := []rune(row)
		slices.Sort(runesUnique)
		runesUnique = slices.Compact(runesUnique)
		// remove ?
		if runesUnique[0] == '?' && len(runesUnique) > 1 {
			runesUnique = runesUnique[1:]
		}
		if len(runesUnique) == 1 { // only ? in barcode or one color
			res += 1
			continue
		}
		for l := 1; l <= len(row); l++ {
			partCount := len(row) / l
			if len(row)%l != 0 {
				partCount++
			}
			parts := make([]string, partCount)
			for j := 0; j*l < len(row); j++ {
				if (j+1)*l > len(row)-1 {
					parts[j] = row[j*l:]
					continue
				}
				parts[j] = row[j*l : (j+1)*l]
			}
			match := true
			base := []rune(parts[0])
			for j := 1; j < len(parts); j++ {
				match = true
				for k, _ := range parts[j] {
					if parts[j][k] == '?' {
						continue
					}
					if base[k] == '?' {
						base[k] = rune(parts[j][k])
						continue
					}
					if base[k] == rune(parts[j][k]) {
						continue
					}
					match = false
					break
				}
				if !match {
					break
				}
			}
			if match {
				res += len(parts[0])
				break
			}
		}
	}
	return res
}
