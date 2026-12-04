package main

import "testing"

func TestExample(t *testing.T) {
	const input = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`
	keys, counts := rankByFrequency(input)
	const want = 186276
	if got := part1(keys, counts); got != want {
		t.Errorf("part1() = %d, want %d", got, want)
	}
	const wantPart2 = 55 * 45 * 78
	if got := part2(keys, counts); got != wantPart2 {
		t.Errorf("part2() = %d, want %d", got, wantPart2)
	}
}
