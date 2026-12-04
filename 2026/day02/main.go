package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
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
	var initialPosition = "r"
	var dist = GetDistance(initialPosition, string(input[0]))
	for i, posr := range input[:len(input)-1] {
		pos := string(posr)
		dist += GetDistance(string(pos), string(input[i+1]))
	}
	return dist
}

func part2(input string) int {
	current := "r"
	total := 0

	for _, color := range []string{"r", "v", "b", "g", "y", "o"} {
		count := strings.Count(input, color)
		if count == 0 {
			continue
		}

		total += GetDistance(current, color) + (count-1)*6
		current = color
	}

	return total
}


func GetDistance(current, next string) int {
	
	pattern := []string{"r", "o", "y", "g", "b", "v"}
	indexCurrent := slices.Index(pattern, current)
	indexNext := slices.Index(pattern, next)
	distance := indexNext - indexCurrent
	if distance <= 0 {
		distance = distance + len(pattern)
	}
	return distance
}


