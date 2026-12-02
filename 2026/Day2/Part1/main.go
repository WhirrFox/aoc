package main

import (
	"bufio"
	"fmt"
	"os"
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
	for _, c := range line {
		length += getLengthToNextPosition(c)
	}
	fmt.Println(length)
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
