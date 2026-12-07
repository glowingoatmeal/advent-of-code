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
	/*
	1. rgbrgbrgbr - we can get the first symbol and chekc the rest, then second, then on third we get a match - solved as the rgb third will be rotating, techincalities on prefix matching
	2. ?rv - we put ? in index 0 , then we have r at index 1, then we have the v, which we put into idx 0.
	3. o??v???y - we have ovy as valid letters. we have o??, we try o?? on v?? but fail. we try ??v on the o?? ??v - makes ovv ?v? ??v	
	*/
	return 0
}

func part2(input string) int {
	return 0
}
