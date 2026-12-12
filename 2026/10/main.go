package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Labyrinth struct {
	matrix [][]string
	goals  []Landmark
	robots []Landmark
}

type Landmark struct {
	row, col int
	char     string
}

func (l Landmark) String() string {
	return fmt.Sprintf("%d-%d", l.row, l.col)
}

func fromString(input string, m [][]string) Landmark {
	parts := strings.Split(input, "-")
	x, _ := strconv.Atoi(parts[0])
	y, _ := strconv.Atoi(parts[1])
	return Landmark{
		row:  x,
		col:  y,
		char: m[x][y],
	}
}

func collectNeighors(row, col int, matrix [][]string) []Landmark {
	neighbors := make([]Landmark, 0)
	if row >= 1 {
		neighbors = append(neighbors, Landmark{
			row:  row - 1,
			col:  col,
			char: matrix[row-1][col],
		})
	}
	if row+1 < len(matrix) {
		neighbors = append(neighbors, Landmark{
			row:  row + 1,
			col:  col,
			char: matrix[row+1][col],
		})
	}
	if col >= 1 {
		neighbors = append(neighbors, Landmark{
			row:  row,
			col:  col - 1,
			char: matrix[row][col-1],
		})
	}
	if col+1 < len(matrix[row]) {
		neighbors = append(neighbors, Landmark{
			row:  row,
			col:  col + 1,
			char: matrix[row][col+1],
		})
	}
	return neighbors
}

func h(pos, goal Landmark) int {
	return goal.row - pos.row + goal.col - goal.col
}

func getFromInfty(key Landmark, m map[string]int) int {
	if value, ok := m[key.String()]; ok {
		return value
	}
	return math.MaxInt32
}

func reconstruct(start, goal Landmark, m map[string]string, matrix [][]string) []Landmark {
	path := make([]Landmark, 0)
	current := goal
	for {
		if current.String() == start.String() {
			break
		}
		path = append(path, current)
		next := m[current.String()]
		current = fromString(next, matrix)
	}
	slices.Reverse(path)
	return path
}

// type SortedQueue struct {
// 	items map[string]int
// }

// func (q SortedQueue) next()  {

// }

func aStar(start, goal Landmark, matrix [][]string) []Landmark {
	open := map[string]bool{
		start.String(): true,
	}

	from := make(map[string]string, 0)

	g_score := make(map[string]int, 0)
	g_score[start.String()] = 0

	f_score := make(map[string]int, 0)
	f_score[start.String()] = h(start, goal)

	for {
		for cur := range open {
			if cur == goal.String() {
				// reconstruct path
				return reconstruct(start, goal, from, matrix)
			}
			current := fromString(cur, matrix)
			delete(open, cur)
			neighbors := collectNeighors(current.row, current.col, matrix)
			for _, neighbor := range neighbors {
				if neighbor.char != "#" {
					tmp_g := getFromInfty(current, g_score) + 1
					old_score := getFromInfty(neighbor, g_score)
					if tmp_g < old_score {
						from[neighbor.String()] = current.String()
						g_score[neighbor.String()] = tmp_g
						f_score[neighbor.String()] = tmp_g + h(neighbor, goal)
						if _, ok := open[neighbor.String()]; !ok {
							open[neighbor.String()] = true
						}
					}
				}
			}
		}
		if len(open) == 0 {
			break
		}
	}

	return reconstruct(start, goal, from, matrix)
}

func parse(content []string) []Labyrinth {
	results := make([]Labyrinth, 0)
	matrix := make([][]string, 0)
	robots := make([]Landmark, 0)
	goals := make([]Landmark, 0)
	for _, line := range content {
		if line == "" {
			results = append(results, Labyrinth{
				matrix: matrix,
				robots: robots,
				goals:  goals,
			})
			matrix = make([][]string, 0)
			goals = make([]Landmark, 0)
			robots = make([]Landmark, 0)
			continue
		}
		l := strings.Split(line, "")
		for index, char := range l {
			switch char {
			case "S":
				goals = append(goals, Landmark{
					row: len(matrix),
					col: index,
				})
			case "@":
				robots = append(robots, Landmark{
					row: len(matrix),
					col: index,
				})
			}
		}
		matrix = append(matrix, l)
	}
	results = append(results, Labyrinth{
		matrix: matrix,
		robots: robots,
		goals:  goals,
	})
	return results
}

func isInPath(path []Landmark, needle Landmark) bool {
	for _, step := range path {
		if step.row == needle.row && step.col == needle.col {
			return true
		}
	}
	return false
}

func print(labyrinth Labyrinth, path []Landmark) {
	colorReset := "\033[0m"
	colorRed := "\033[31m"
	for row, line := range labyrinth.matrix {
		for col, char := range line {
			if isInPath(path, Landmark{
				row: row,
				col: col,
			}) {
				fmt.Print(string(colorRed), char, string(colorReset))
			} else {
				fmt.Print(char)
			}
		}
		fmt.Println("")
	}
}

func first(labyrinths []Labyrinth) {
	result := 1
	for _, labyrinth := range labyrinths {
		sum := 0
		paths := make([]Landmark, 0)
		for i := 0; i < len(labyrinth.goals); i++ {
			path := aStar(labyrinth.robots[i], labyrinth.goals[i], labyrinth.matrix)
			paths = append(paths, path...)
			sum += len(path)
		}
		print(labyrinth, paths)
		result *= sum
	}
	fmt.Println("product is", result)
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
