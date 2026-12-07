package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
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

	// solve2(exampleRows)
	solve2(inputRows)

}

func solve(rows []string) {
	//[11165 19104]
	fmt.Println("The result of part 1 is:", getCordsFor(rows, "SHOVEL"))
}

func solve2(rows []string) {
	// fmt.Println("The result of part 2 is:", getCordsFor(rows, "X"))
}

func getCordsFor(rows []string, key string) []int {
	cords := make(map[string][]int)
	toResolve := []string{key}

	for len(toResolve) > 0 {
		if key != "SHOVEL" {
			fmt.Println(toResolve, cords)
		}
		for i := len(toResolve) - 1; i >= 0; i-- {
			if _, ok := cords[toResolve[i]]; ok {
				toResolve = slices.Delete(toResolve, i, i+1)
				break
			}
			iR := slices.IndexFunc(rows, func(val string) bool {
				if strings.HasPrefix(val, fmt.Sprintf("%s ", toResolve[i])) {
					splitted := strings.Split(val, " ")
					if strings.Contains(val, "at") {
						return true
					}
					if strings.Contains(val, "from") {
						if slices.Contains(toResolve, splitted[len(splitted)-1]) {
							return false
						}
						return true
					}
					if strings.Contains(val, "between") {
						ref1 := splitted[3]
						ref2 := splitted[5]
						if (slices.Contains(toResolve, ref1)) && (slices.Contains(toResolve, ref2)) {
							return false
						}
					}
					return true
				}
				return false
			})
			if iR >= 0 {
				splitted := strings.Split(rows[iR], " ")
				if strings.Contains(rows[iR], "at") {
					cord := strings.Split(splitted[3], ",")
					a, _ := strconv.Atoi(cord[0])
					b, _ := strconv.Atoi(cord[1])
					cords[toResolve[i]] = []int{a, b}
					break
				}
				if strings.Contains(rows[iR], "from") {
					ref := splitted[len(splitted)-1]
					if p, ok := cords[ref]; ok {
						trans := strings.Split(splitted[2], ",")
						a, _ := strconv.Atoi(trans[0])
						b, _ := strconv.Atoi(trans[1])
						cords[toResolve[i]] = []int{p[0] + a, p[1] + b}
					} else {
						if !slices.Contains(toResolve, ref) {
							toResolve = append(toResolve, ref)
						}
					}
					break
				}
				if strings.Contains(rows[iR], "between") {
					cord1, ok1 := cords[splitted[3]]
					cord2, ok2 := cords[splitted[5]]
					if !ok1 || !ok2 {
						if !ok1 {
							if !slices.Contains(toResolve, splitted[3]) {
								toResolve = append(toResolve, splitted[3])
							}
						}
						if !ok2 {
							if !slices.Contains(toResolve, splitted[5]) {
								toResolve = append(toResolve, splitted[5])
							}
						}
						break
					}
					cords[toResolve[i]] = []int{(cord1[0] + cord2[0]) / 2, (cord1[1] + cord2[1]) / 2}
					break
				}
			}
			// TODO: is in latter part
			iR = slices.IndexFunc(rows, func(val string) bool {
				if strings.Contains(val, fmt.Sprintf(" %s ", toResolve[i])) || strings.HasSuffix(val, fmt.Sprintf(" %s", toResolve[i])) {
					splitted := strings.Split(val, " ")
					if strings.Contains(val, "from") {
						if slices.Contains(toResolve, splitted[0]) {
							return false
						}
						return true
					}
					if strings.Contains(val, "between") {
						outer := splitted[5]
						if splitted[3] != toResolve[i] {
							outer = splitted[3]
						}
						if slices.Contains(toResolve, splitted[0]) && slices.Contains(toResolve, outer) {
							return false
						}
					}
					return true

				}
				return false
			})
			if iR >= 0 {
				splitted := strings.Split(rows[iR], " ")
				if strings.Contains(rows[iR], "from") {
					ref := splitted[0]
					if p, ok := cords[ref]; ok {
						trans := strings.Split(splitted[2], ",")
						a, _ := strconv.Atoi(trans[0])
						b, _ := strconv.Atoi(trans[1])
						cords[toResolve[i]] = []int{p[0] - a, p[1] - b}
					} else {
						if !slices.Contains(toResolve, ref) {
							toResolve = append(toResolve, ref)
						}
					}
					break
				}
				if strings.Contains(rows[iR], "between") {
					middle, ok1 := cords[splitted[0]]
					outer := splitted[5]
					if splitted[3] != toResolve[i] {
						outer = splitted[3]
					}
					cord2, ok2 := cords[outer]
					if !ok1 || !ok2 {
						if !ok1 {
							if !slices.Contains(toResolve, splitted[0]) {
								toResolve = append(toResolve, splitted[0])
							}
						}
						if !ok2 {
							if !slices.Contains(toResolve, outer) {
								toResolve = append(toResolve, outer)
							}
						}
						break
					}
					cords[toResolve[i]] = []int{(middle[0] - cord2[0]) + middle[0], (middle[1] - cord2[1]) + middle[1]}
				}
			}
		}
	}
	return cords[key]
}
