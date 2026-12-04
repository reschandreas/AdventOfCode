package main

import (
	"bufio"
	"fmt"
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

func findSmarterSquares(row, col int, matrix [][]string) int {
	squares := 0
	for i := 1; i < len(matrix); i++ {
		if matrix[row][col] == "#" {
			if isSquare(row, col, i, 0, matrix) {
				squares++
			}
		}
	}
	return squares
}


func isSquare(row, col, size, rot int, matrix [][]string) bool {
	if col+rot < len(matrix) && col+size < len(matrix) && row+rot < len(matrix) && col+size-rot < len(matrix) && row+size < len(matrix) && row+size-rot >= 0 && col+size-rot >= 0 {
		valid := matrix[row][col+rot] == "#" && // left-top
			matrix[row+rot][col+size] == "#" && // right-top
			matrix[row+size][col+size-rot] == "#" && // right-bottom
			matrix[row+size-rot][col] == "#" // left-bottom
		
		return valid
	}
	return false
}

func printMatrix(matrix [][]string) {
	for _, row := range matrix {
		for _, cell := range row {
			fmt.Print(cell)
		}
		fmt.Print("\n")
	}
	fmt.Print("\n")
}

func findSmarterSquaresSecond(row, col int, matrix [][]string) int {
	squares := 0
	for size := 1; size <= len(matrix); size++ { // size iteration
		for rot := 0; rot < size; rot++ {
			if isSquare(row, col, size, rot, matrix) {
				squares++
			}
		}
	}
	return squares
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

func first_again(matrix [][]string) {
	squares := 0
	for row := range matrix {
		for col := 0; col < len(matrix[row]); col++ {
			if matrix[row][col] == "#" {
				squares += findSmarterSquares(row, col, matrix)
			}
		}
	}
	fmt.Println("squares", squares)
}

func second(matrix [][]string) {
	squares := 0
	for row := range matrix {
		for col := 0; col < len(matrix[row]); col++ {
			squares += findSmarterSquaresSecond(row, col, matrix)
		}
	}
	fmt.Println("second squares", squares)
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
		l := strings.Split(line, "")
		m = append(m, l)
	}
	printMatrix(m)
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	first(m)
	second(m)
}
