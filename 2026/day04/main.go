package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	input := string(data)
	fmt.Println(part1(input))
	fmt.Println(part2(input))
}

func part1(input string) int {
	return 0
}

func part2(input string) int {
	return 0
}
