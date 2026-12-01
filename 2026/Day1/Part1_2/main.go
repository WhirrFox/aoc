package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
)

type Pair struct {
	index int
	value int
}

func main() {
	// file, err := os.Open("example.txt")
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	scanner := bufio.NewScanner(file)

	values := make(map[int]int)
	for scanner.Scan() {
		num, _ := strconv.Atoi(scanner.Text())
		if _, ok := values[num]; ok {
			values[num]++
		} else {
			values[num] = 1
		}
	}
	pairs := []Pair{}
	for k, v := range values {
		pairs = append(pairs, Pair{k, v})
	}
	slices.SortFunc(pairs, func(i, j Pair) int {
		return cmp.Compare(j.value, i.value)
	})
	fmt.Println(pairs)
	fmt.Println("Part 1:", pairs[0].index*pairs[1].index*pairs[2].index)
	slices.Reverse(pairs)
	fmt.Println("Part 2:", pairs[0].index*pairs[1].index*pairs[2].index)
}
