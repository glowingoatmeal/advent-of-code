package main

import "testing"

func TestExample(t *testing.T) {
	const input = `#...#
.....
##...
.....
#...#`

	const wantPart1 = 1
	if got := part1(input); got != wantPart1 {
		t.Errorf("part1() = %d, want %d", got, wantPart1)
	}
}

func TestPart1Examples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"outer corners", `#...#
.....
.....
.....
#...#`, 1},
		{"offset square", `.#..#
.....
.....
.#..#
.....`, 1},
		{"adjacent corners", `.....
.....
.##..
.##..
.....`, 1},
		{"square among extra trees", `#.###
.##.#
##.##
.#.#.
.##.#`, 1},
		{"nested squares", `#..#
.##.
.##.
#..#`, 2},
		{"shared bottom right corner", `#...#
.....
..#.#
.....
#.#.#`, 2},
		{"overlapping squares", `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, 2},
		{"two adjacent-corner squares", `.##..
.##.#
.....
#.##.
..##.`, 2},
		{"four small and one large", `#.#.#
.....
#.#.#
.....
#.#.#`, 5},
		{"full grid", `#####
#####
#####
#####
#####`, 30},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPart2Examples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"grid aligned", 
`#...#
.....
.....
.....
#...#`, 1},
		{"tilted square", `.#...
....#
.....
#....
...#.`, 1},
		{"diamond", `..#..
.....
#...#
.....
..#..`, 1},
		{"wide tilted square", `....#..
.......
#......
.......
......#
.......
..#....`, 1},
		{"six squares on aligned lattice", `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, 6},
		{"six squares on tilted lattice", `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, 6},
		{"mixed forest", `#.###
.##.#
##.##
.#.#.
.##.#`, 5},
		{"full grid", `#######
#######
#######
#######
#######
#######
#######`, 196},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %d, want %d", got, tt.want)
			}
		})
	}
}
