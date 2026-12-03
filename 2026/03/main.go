package main

import (
	"bufio"
	"fmt"

	// "math"
	"os"
	"strings"
)

func findSquares(row, col int, matrix [][]string) int {
	var candidates = make(map[int]int)
	found := 0
	for r := row; r < len(matrix); r++ {
		if matrix[r][col] == "#" {
			if r-row > 0 {
				candidates[r-row]++
			}
		}
	}
	for c := col; c < len(matrix[row]); c++ {
		if matrix[row][c] == "#" {
			if c-col > 0 {
				candidates[c-col]++
			}
		}
	}
	for key, value := range candidates {
		if value == 2 {
			if matrix[row+key][col+key] == "#" {
				found++
			}
		}
	}
	return found
}

type Coordinate struct {
	row int
	col int
}

type Rectangle struct {
	top Coordinate
	bottom Coordinate
	left Coordinate
	right Coordinate
}

func printMatrix(matrix [][]string) {
	for _, row := range matrix {
		for _, cell := range row {
			fmt.Print(cell)
		}
		fmt.Print("\n")
	}

}

func first(matrix [][]string) {
	squares := 0
	for row := 0; row < len(matrix); row++ {
		for col := 0; col < len(matrix[row]); col++ {
			if matrix[row][col] == "#" {
				squares += findSquares(row, col, matrix)
			}
		}
	}
	fmt.Println("squares", squares)
}

func main() {
	filename := "sample.txt"
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	var m [][]string

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
		l := strings.Split(line, "")
		m = append(m, l)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}
	fmt.Println("Matrix:", m)

	first(m)
}
