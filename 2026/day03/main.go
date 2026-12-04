package main

import (
	"fmt"
	"io"
	"os"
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
	grid := getGrid(input)
	var totalSquares int
	for r, row := range grid {
		for c, cell := range row {
			if cell == "#" {
				// fmt.Println("found a top left corner at ", r, c)
				ok, squareCounts := isSquare(r, c, grid)
				if ok {
					totalSquares += squareCounts
				}
			}
		}
	}
	return totalSquares
}

func isSquare(r, c int, g [][]string) (bool, int) {
	var distances []int
	// this is just scanning to the right
	if g[r][c] == "#" { //top left corner
		for i, v := range g[r][c+1:] { // scan to the righ column + 1 and further
			if v == "#" { // found each top right corner remember the +n
				// fmt.Println("found top right corner at i", i+1)
				distances = append(distances, i+1)
				// fmt.Println("distances", distances)
			}
		}
	}
	//did not find any right corners
	if len(distances) == 0 {
		return false, 0
	}
	var squareCounts int
	// we have distances and need to do probes for bottom corners
	for _, d := range distances {
		//bottom left
		if r+d >= len(g) {
			continue
		}
		if g[r+d][c] != "#" {
			continue
		}
		//bottom right
		if c+d > len(g[r]) {
			continue
		}
		if g[r+d][c+d] != "#" {
			continue
		}
		squareCounts += 1
		// fmt.Println("found true for all corners row, col, dist", r, c, d)
	}
	return true, squareCounts
}

func getGrid(input string) [][]string {
	rows := strings.Split(input, "\n")
	grid := make([][]string, len(rows))
	for i, row := range rows {
		grid[i] = strings.Split(row, "")
	}
	return grid
}

func part2(input string) int {
	grid := getGrid(input)
	var totalSquares int
	for r, row := range grid {
		for c, cell := range row {
			if cell == "#" {
				// fmt.Println("found a top left corner at ", r, c)

				squareCounts := isRotatedSquare(r, c, grid)
				if squareCounts != 0 {
					totalSquares += squareCounts
				}
			}
		}
	}
	return totalSquares
}
func isRotatedSquare(r, c int, g [][]string) int {
	squareCounts := 0
	for rowStep, row := range g[r:] {
		for col := c + 1; col < len(row); col++ {
			if row[col] != "#" {
				continue
			}
			colStep := col - c

			// Bottom left
			leftRow := r + colStep
			leftCol := c - rowStep
			if leftRow >= len(g) ||
				leftCol < 0 || leftCol >= len(g[leftRow]) ||
				g[leftRow][leftCol] != "#" {
				continue
			}

			// Bottom right
			bottomRow := r + rowStep + colStep
			bottomCol := c + colStep - rowStep

			if bottomRow >= len(g) ||
				bottomCol < 0 || bottomCol >= len(g[bottomRow]) ||
				g[bottomRow][bottomCol] != "#" {
				continue
			}
			squareCounts++
		}
	}
	return squareCounts
}
