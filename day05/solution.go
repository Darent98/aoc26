package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed example.txt
var example string

//go:embed input.txt
var input string

func main() {

	solve(example)
	solve(input)

	// solve2(example)
	// solve2(input)

}

func solve(input string) {
	res := 0
	input = strings.TrimSpace(input)
	input = strings.ReplaceAll(input, "[", "")
	input = strings.ReplaceAll(input, "]", "")
	buttons := strings.Split(input, " ")
	obtainable := make(map[int]string)
	obtainable[0] = ""
	for i := range 3 {
		pressAllButtons(obtainable, buttons, "0", i, 0, "")
	}
	for key := range obtainable {
		// fmt.Println(key, obtainable[key])
		res += key
	}

	fmt.Println("The result of part 1 is:", res)
}

func solve2(input string) {
	res := 0

	fmt.Println("The result of part 2 is:", res)
}

func pressAllButtons(obtainable map[int]string, buttons []string, currentNumber string, repeats int, current int, pressed string) {
	for _, button := range buttons {
		after := buttonPress(currentNumber, button)
		if current < repeats {
			pressAllButtons(obtainable, buttons, after, repeats, current+1, pressed+button+" ")
		} else {
			n, _ := strconv.Atoi(after)
			if _, ok := obtainable[n]; !ok {
				obtainable[n] = pressed
			}
		}
	}
}

func buttonPress(number string, button string) string {
	if len(button) == 1 {
		if number == "0" {
			return button
		}
		return number + button
	}
	if button[0] == '*' {
		base, err := strconv.Atoi(number)
		if err != nil {
			panic(err)
		}
		buttonNumber, err := strconv.Atoi(strings.ReplaceAll(button, "*", ""))
		if err != nil {
			panic(err)
		}
		return strconv.Itoa(base * buttonNumber)
	}
	if button[0] == '/' {
		base, err := strconv.Atoi(number)
		if err != nil {
			panic(err)
		}
		buttonNumber, err := strconv.Atoi(strings.ReplaceAll(button, "/", ""))
		if err != nil {
			panic(err)
		}
		return strconv.Itoa(base / buttonNumber)
	}
	if button == "bksp" {
		if len(number) == 1 {
			return "0"
		}
		return number[:len(number)-1]
	}
	if strings.Contains(button, "->") {
		toReplace := strings.Split(button, "->")
		return strings.ReplaceAll(number, toReplace[0], toReplace[1])
	}
	// only oct option is left
	base, err := strconv.Atoi(number)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%o", base)
}
