package main

/**
DISCLAIMER: for part 2 i had to ask AI at some point to tell me where I was wrong, 
it gave me hints and helped me implement the heap
*/

import (
	"bufio"
	"container/heap"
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

type Item struct {
	key      string
	pos      []Landmark
	priority int
}

type PQ []*Item

func (pq PQ) Len() int {
	return len(pq)
}

func (pq PQ) Less(i, j int) bool {
	return pq[i].priority < pq[j].priority
}

func (pq *PQ) Swap(i, j int) {
	(*pq)[i], (*pq)[j] = (*pq)[j], (*pq)[i]
}

func (pq *PQ) Push(x any) {
	*pq = append(*pq, x.(*Item))
}

func (pq *PQ) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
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

func collectDirectedNeighors(row, col int, matrix [][]string) map[string]Landmark {
	neighbors := make(map[string]Landmark, 0)
	if row >= 1 {
		neighbors["U"] = Landmark{
			row:  row - 1,
			col:  col,
			char: matrix[row-1][col],
		}
	}
	if row+1 < len(matrix) {
		neighbors["D"] = Landmark{
			row:  row + 1,
			col:  col,
			char: matrix[row+1][col],
		}
	}
	if col >= 1 {
		neighbors["L"] = Landmark{
			row:  row,
			col:  col - 1,
			char: matrix[row][col-1],
		}
	}
	if col+1 < len(matrix[row]) {
		neighbors["R"] = Landmark{
			row:  row,
			col:  col + 1,
			char: matrix[row][col+1],
		}
	}
	return neighbors
}

func h(pos, goal Landmark) int {
	return int(math.Abs(float64(goal.row-pos.row))) + int(math.Abs(float64(goal.col-pos.col)))
}

func hhh(pos []Landmark, goal []Landmark) int {
	tmp := make([]int, 0)
	for _, p := range pos {
		tmp = append(tmp, hh(p, goal))
	}
	slices.Sort(tmp)
	return tmp[len(goal)-1]
}

func hh(pos Landmark, goal []Landmark) int {
	tmp := make([]int, 0)
	for _, g := range goal {
		tmp = append(tmp, h(pos, g))
	}
	slices.Sort(tmp)
	return tmp[0]
}

func getFromInfty(key string, m map[string]int) int {
	if value, ok := m[key]; ok {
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

func aStar(start, goal Landmark, matrix [][]string) []Landmark {
	open := SortedQueue{
		sorted: make([]QueueItem, 0),
		keys:   make(map[string]bool, 0),
	}

	open.push(start.String(), 0)

	from := make(map[string]string, 0)

	g_score := make(map[string]int, 0)
	g_score[start.String()] = 0

	f_score := make(map[string]int, 0)
	f_score[start.String()] = h(start, goal)

	for !open.IsEmpty() {
		current := fromString(open.first(), matrix)
		open.removeFirst()
		neighbors := collectNeighors(current.row, current.col, matrix)
		for _, neighbor := range neighbors {
			if neighbor.char != "#" {
				tmp_g := getFromInfty(current.String(), g_score) + 1
				old_score := getFromInfty(neighbor.String(), g_score)
				if tmp_g < old_score {
					from[neighbor.String()] = current.String()
					g_score[neighbor.String()] = tmp_g
					f_score[neighbor.String()] = tmp_g + h(neighbor, goal)
					open.push(neighbor.String(), h(neighbor, goal))
				}
			}
		}
	}
	return reconstruct(start, goal, from, matrix)
}

type SortedQueue struct {
	sorted []QueueItem
	keys   map[string]bool
}

type QueueItem struct {
	key   string
	value int
}

func (q *SortedQueue) push(key string, value int) {
	item := QueueItem{
		key:   key,
		value: value,
	}
	if _, ok := q.keys[key]; ok {
		for index, it := range q.sorted {
			if it.key == key {
				if it.value > value {
					q.sorted[index].value = value
				}
				break
			}
		}
	} else {
		q.sorted = append(q.sorted, item)
		q.keys[item.key] = true
	}
	slices.SortFunc(q.sorted, func(a QueueItem, b QueueItem) int {
		return a.value - b.value
	})
}

func (q *SortedQueue) first() string {
	return q.sorted[0].key
}

func (q *SortedQueue) removeFirst() {
	item := q.sorted[0]
	q.sorted = q.sorted[1:]
	delete(q.keys, item.key)
}

func (q SortedQueue) IsEmpty() bool {
	return len(q.sorted) == 0
}

func generateKey(positions []Landmark) string {
	key := ""
	for _, r := range positions {
		key += r.String() + "|"
	}
	return key
}

func fromKey(key string, matrix [][]string) []Landmark {
	positions := make([]Landmark, 0)
	parts := strings.Split(key, "|")
	for _, part := range parts {
		if len(part) > 1 {
			positions = append(positions, fromString(part, matrix))
		}
	}
	return positions
}

func step(positions []Landmark, direction string, matrix [][]string) []Landmark {
	next := make([]Landmark, 0, len(positions))
	for _, p := range positions {
		tmp, ok := collectDirectedNeighors(p.row, p.col, matrix)[direction]
		if !ok || tmp.char == "#" {
			next = append(next, p)
		} else {
			next = append(next, tmp)
		}
	}
	return next
}

func precompute(goals []Landmark, matrix [][]string) [][]int {
	dist := make([][]int, len(matrix))
	for i := range matrix {
		dist[i] = make([]int, len(matrix[i]))
		for j := range dist[i] {
			dist[i][j] = math.MaxInt32
		}
	}
	q := []Landmark{}
	for _, g := range goals {
		dist[g.row][g.col] = 0
		q = append(q, g)
	}
	for head := 0; head < len(q); head++ {
		cur := q[head]
		for _, next := range collectNeighors(cur.row, cur.col, matrix) {
			if next.char == "#" || dist[next.row][next.col] <= dist[cur.row][cur.col] +1 {
				continue
			}
			dist[next.row][next.col] = dist[cur.row][cur.col] + 1
			q = append(q, next)
		}
	}
	return dist
}

func maxDist(positions []Landmark, dist [][]int) int {
	m := 0
	for _, p := range positions {
		if dist[p.row][p.col] > m {
			m = dist[p.row][p.col]
		}
	}
	return m
}

func aaaStar(robots, goals []Landmark, matrix [][]string) int {
	open := SortedQueue{
		sorted: make([]QueueItem, 0),
		keys:   make(map[string]bool, 0),
	}
	pq := &PQ{}
	heap.Init(pq)

	seen := make(map[string]bool, 0)

	from := make(map[string]string, 0)

	g_score := make(map[string]int, 0)
	f_score := make(map[string]int, 0)

	dist := precompute(goals, matrix)

	start_key := generateKey(robots)
	open.push(start_key, maxDist(robots, dist))
	heap.Push(pq, &Item{key: start_key, pos: robots, priority: maxDist(robots, dist)})
	g_score[start_key] = 0
	f_score[start_key] = maxDist(robots, dist)

	for pq.Len() > 0 {
		// current := fromString(open.first(), matrix)
		cur := heap.Pop(pq).(*Item)
		if seen[cur.key] {
			continue
		}
		seen[cur.key] = true
		rs := cur.pos
		home := 0
		for _, r := range rs {
			if r.char == "S" {
				home++
			}
		}
		if home == len(goals) {
			return g_score[cur.key]
		}
		for _, direction := range []string{"U", "D", "L", "R"} {
			next := step(rs, direction, matrix)
			nkey := generateKey(next)
			tmp_g := getFromInfty(cur.key, g_score) + 1
			n_score := getFromInfty(nkey, g_score)
			if tmp_g < n_score {
				from[nkey] = cur.key
				g_score[nkey] = tmp_g
				f_score[nkey] = tmp_g + maxDist(next, dist)
				heap.Push(pq, &Item{key: nkey, pos: next, priority: tmp_g + maxDist(next, dist)})
			}
		}

	}
	return 0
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
		// print(labyrinth, paths)
		result *= sum
	}
	fmt.Println("product is", result)
}

func second(labyrinths []Labyrinth) {
	result := 1
	for _, labyrinth := range labyrinths {
		sum := aaaStar(labyrinth.robots, labyrinth.goals, labyrinth.matrix)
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

	second(input)
}
