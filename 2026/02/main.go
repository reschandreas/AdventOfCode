package main

import (
	"fmt"
	"os"
	"sort"
)


func getStep(instruction string) int {
	switch instruction {
	case "r":
		return 6
	case "o":
		return 1
	case "y":
		return 2
	case "g":
		return 3
	case "b":
		return 4
	case "v":
		return 5
	}
	return 0
}

var sequence = [6]string{"r", "o", "y", "g", "b", "v"}

func getIndex(needle string) int {
	for i := 0; i < len(sequence); i++ {
		if sequence[i] == needle {
			return i
		}
	}
	return -1
}

func getCurrent(index int) string {
	return sequence[index % len(sequence)]
}

func howMuchToNext(current, instruction string) int {
	aIndex := getIndex(current)
	bIndex := getIndex(instruction)
	if bIndex <= aIndex {
		return (bIndex - aIndex) + len(sequence)
	}
	return bIndex - aIndex 
}

func first(program []string) {
	index := 0
	distance := 0
	for step := 0; step < len(program); step++ {
		instruction := program[step]
		current := getCurrent(index)
		length := howMuchToNext(current, instruction)
		distance += length
		index += length
	}
	fmt.Println("whole distance", distance)
}

func second(program []string) {
	var slice []string
	for i := 0; i < len(program); i++ {
		slice = append(slice, program[i])
	}
	sort.Slice(slice, func(i, j int) bool {
		return getStep(slice[i]) >= getStep(slice[j])
	});

	for i := 0; i < len(program); i++ {
		program[i] = slice[i]
	}
	first(program)
}


func main() {

	filename := "sample.txt"
	prg, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	var program []string
	for i := 0; i < len(prg); i++ {
		program = append(program, string(prg[i]))
	}

	// first(program)
	second(program)
}
