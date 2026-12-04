package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	keys, counts := rankByFrequency(string(input))
	fmt.Println(part1(keys, counts))
	fmt.Println(part2(keys, counts))
	
}

func part1(keys []string, counts map[string]int) int {
	return productOfKeys(keys[:3], counts)
}

func part2(keys []string, counts map[string]int) int {
	return productOfKeys(keys[len(keys)-3:], counts)
}

func rankByFrequency(input string) ([]string, map[string]int) {
	counts := map[string]int{}
	for token := range strings.FieldsSeq(input) {
		counts[token]++
	}
	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Compare(counts[b], counts[a])
	})
	return keys, counts
}

func productOfKeys(keys []string, counts map[string]int) int {
	product := 1
	for _, key := range keys {
		fmt.Println(key, counts[key])
		value, err := strconv.Atoi(key)
		if err != nil {
			panic(err)
		}
		product *= value
	}
	return product
}
