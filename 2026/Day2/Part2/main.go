package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// file, err := os.Open("example.txt")
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	scanner := bufio.NewScanner(file)
	scanner.Scan()
	line := scanner.Text()
	length := 0
	for _, c := range optimizeProgram(line) {
		length += getLengthToNextPosition(c)
	}
	fmt.Println(length)
}

func optimizeProgram(input string) (output string) {
	pairs := make(map[rune]int)
	for _, c := range input {
		pairs[c]++
	}
	output += strings.Repeat("r", pairs['r'])
	output += strings.Repeat("v", pairs['v'])
	output += strings.Repeat("b", pairs['b'])
	output += strings.Repeat("g", pairs['g'])
	output += strings.Repeat("y", pairs['y'])
	output += strings.Repeat("o", pairs['o'])
	return
}

var currentPos = 0
var positions = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func getNextPosition() rune {
	currentPos++
	if currentPos >= len(positions) {
		currentPos = 0
	}
	return positions[currentPos]
}

func getLengthToNextPosition(c rune) (movement int) {
	for {
		movement++
		if getNextPosition() == c {
			return movement
		}
	}
}
