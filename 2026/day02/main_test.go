package main

import "testing"

func TestExample(t *testing.T) {
	const input = "obbvb"
	if input == "" {
		t.Skip("Add the Day 2 example input and expected answers")
	}

	const wantPart1 = 16
	if got := part1(input); got != wantPart1 {
		t.Errorf("part1() = %d, want %d", got, wantPart1)
	}
}

func TestGetDistance(t *testing.T) {
	tests := []struct {
		name    string // description of this test case
		current string
		next    string
		want    int
	}{
		{name: "backwards", current: "o", next: "r", want: 5},
		{name: "backwards", current: "o", next: "r", want: 5}, 
	{name: "same", current: "o", next: "o", want: 6}, 
	{name: "forwards", current: "o", next: "g", want: 2}, 

	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetDistance(tt.current, tt.next)
			if got != tt.want {
				t.Errorf("GetDistance() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input string
		want  int
	}{
	{input: "vrvbvg", want: 33},	
	{input: "groovyyoyo", want: 55},	
	{input: "roygbvroygbvroygbv", want: 103},	
	{input: "rybryb", want: 32},	
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part2(tt.input)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
