package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func parse(content []string) [][]string {
	matrix := make([][]string, 0)
	for _, line := range content {
		matrix = append(matrix, strings.Split(line, ""))
	}
	return matrix
}

const EF = "F"
const SEVEN = "7"
const PIPE = "|"
const DASH = "-"
const JAY = "J"
const EL = "L"
const OBSTACLE = "#"

func timeToPrint(char string) int {
	switch char {
	case PIPE:
		return 2
	case DASH:
		return 3
	case EF:
		return 5
	case SEVEN:
		return 7
	case EL:
		return 11
	case JAY:
		return 13
	}
	return 0
}

type Cell struct {
	row, col                 int
	left, top, right, bottom *Cell
	token                    string
}

func collectNeighors(row, col int, matrix [][]string) Cell {
	var left, top, right, bottom *Cell
	if row >= 1 {
		top = &Cell{
			row:   row - 1,
			col:   col,
			token: matrix[row-1][col],
		}
	}
	if row+1 < len(matrix) {
		bottom = &Cell{
			row:   row + 1,
			col:   col,
			token: matrix[row+1][col],
		}
	}
	if col >= 1 {
		left = &Cell{
			row:   row,
			col:   col - 1,
			token: matrix[row][col-1],
		}
	}
	if col+1 < len(matrix[row]) {
		right = &Cell{
			row:   row,
			col:   col + 1,
			token: matrix[row][col+1],
		}
	}
	return Cell{
		row:    row,
		col:    col,
		left:   left,
		right:  right,
		top:    top,
		bottom: bottom,
		token:  matrix[row][col],
	}
}

const (
	NO       = 0
	YES      = 1
	CANT_SAY = 2
)

func canConnectToTop(cell Cell) int {
	if cell.top == nil || cell.top.token == OBSTACLE || slices.Contains([]string{DASH, EL, JAY, OBSTACLE}, cell.top.token) {
		return NO
	}
	if cell.top.token == "." {
		return CANT_SAY
	}
	if slices.Contains([]string{EF, SEVEN, PIPE}, cell.top.token) {
		return YES
	}
	return CANT_SAY
}

func canConnectToBottom(cell Cell) int {
	if cell.bottom == nil || slices.Contains([]string{DASH, EF, SEVEN, OBSTACLE}, cell.bottom.token) {
		return NO
	}
	if cell.bottom.token == "." {
		return CANT_SAY
	}
	if slices.Contains([]string{PIPE, EL, JAY}, cell.bottom.token) {
		return YES
	}
	return CANT_SAY
}

func canConnectToLeft(cell Cell) int {
	if cell.left == nil || slices.Contains([]string{PIPE, SEVEN, JAY, OBSTACLE}, cell.left.token) {
		return NO
	}
	if cell.left.token == "." {
		return CANT_SAY
	}
	if slices.Contains([]string{EF, EL, DASH}, cell.left.token) {
		return YES
	}
	return CANT_SAY
}

func canConnectToRight(cell Cell) int {
	if cell.right == nil || cell.right.token == OBSTACLE || slices.Contains([]string{PIPE, EF, EL}, cell.right.token) {
		return NO
	}
	if cell.right.token == "." {
		return CANT_SAY
	}
	if slices.Contains([]string{DASH, SEVEN, JAY}, cell.right.token) {
		return YES
	}
	return CANT_SAY
}

func decideToken(cell Cell) string {
	if cell.token == "#" {
		return cell.token
	}
	if cell.row == 0 && cell.col == 1 {
		fmt.Println("wth")
	}
	candidates := map[string]bool{
		EF:    true,
		SEVEN: true,
		EL:    true,
		JAY:   true,
		PIPE:  true,
		DASH:  true,
	}
	top := canConnectToTop(cell)
	switch top {
	case YES:
		candidates[DASH] = false
		candidates[EF] = false
		candidates[SEVEN] = false
	case NO:
		candidates[PIPE] = false
		candidates[EL] = false
		candidates[JAY] = false
	}
	bottom := canConnectToBottom(cell)
	switch bottom {
	case YES:
		candidates[DASH] = false
		candidates[EL] = false
		candidates[JAY] = false
	case NO:
		candidates[PIPE] = false
		candidates[EF] = false
		candidates[SEVEN] = false
	}
	left := canConnectToLeft(cell)
	switch left {
	case YES:
		candidates[PIPE] = false
		candidates[EF] = false
		candidates[EL] = false
	case NO:
		candidates[DASH] = false
		candidates[SEVEN] = false
		candidates[JAY] = false
	}
	right := canConnectToRight(cell)
	switch right {
	case YES:
		candidates[PIPE] = false
		candidates[SEVEN] = false
		candidates[JAY] = false
	case NO:
		candidates[DASH] = false
		candidates[EF] = false
		candidates[EL] = false
	}
	tmp := make([]string, 0)
	for k, v := range candidates {
		if v {
			tmp = append(tmp, k)
		}
	}
	if len(tmp) == 0 || len(tmp) > 1 {
		return cell.token
	}
	return tmp[0]
}

func printMatrix(matrix [][]string) {
	for _, line := range matrix {
		for _, char := range line {
			fmt.Print(char)
		}
		fmt.Println("")
	}
}

func getPrintFactor(row, col int) int {
	return 1 + row + col * 1000
}

func getPrintCost(row, col int, char string) int {
	factor := getPrintFactor(row, col)
	return timeToPrint(char) * factor
}

func printCost(matrix [][]string) int {
	cost := 0
	for row, line := range matrix {
			for col, char := range line {
				c := getPrintCost(row, col, char)
				cost += c
			}
		}
	return cost
}

func first(matrix [][]string) {
	solved := 1
	for {
		if solved == 0 {
			break
		}
		solved = 0
		for row, line := range matrix {
			for col := range line {
				cell := collectNeighors(row, col, matrix)
				token := decideToken(cell)
				matrix[row][col] = token
				if token != cell.token {
					solved++
				}
			}
		}
	}
	printMatrix(matrix)
	fmt.Println("cost to print", printCost(matrix))
}

func main() {
	filename := "sample.txt"
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	var content []string

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		content = append(content, line)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	input := parse(content)

	first(input)
}
