package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func readFile(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("error reading file")
	}

	return string(content)
}

func main() {

	// file_path := os.Args[0]

	initial := 50
	input := readFile("input.text.txt")
	arr := strings.Split(input, "\n")

	counter := 0

	for _, value := range arr {
		num, err := strconv.Atoi(value[1:])

		if err != nil {
			fmt.Println("error in converting str to int", value)
		}

		switch value[0] {
		case 'L':
			initial = initial - num
		case 'R':
			initial = initial + num
		}

		initial = ((initial % 100) + 100) % 100

		switch initial {
		case 100:
			initial = 0
		case 0:
			counter++
		}

		fmt.Println("initial: ", initial, "value: ", value)
	}

	fmt.Println("counter", counter)
}
