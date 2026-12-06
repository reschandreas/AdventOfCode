package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Airfield struct{
	wires map[int]map[int]bool
}

func parse(lines []string) Airfield {
	wires := make(map[int]map[int]bool, 0)
	for _, line := range lines {
		parts := strings.Split(line, "-")
		from, _ := strconv.Atoi(parts[0])
		parts = strings.Split(parts[1], ",")
		to := make([]int, len(parts))
		for j, item := range parts {
			t, _ := strconv.Atoi(item)
			to[j] = t
		}
		if _, ok := wires[from]; !ok {
			wires[from] = make(map[int]bool, 0)
		}
		for _, t := range to {
			if _, ok := wires[from][t]; !ok {
				wires[from][t] = true
			}
			if _, ok := wires[t]; !ok {
				wires[t] = make(map[int]bool, 0)
			}
			if _, ok := wires[t][from]; !ok {
				wires[t][from] = true
			}
		}
	}
	return Airfield{
		wires: wires,
	}
}

func first(airfield Airfield) {
	// idea: remove all with uneven number of edges, continue until one is left
	// fmt.Println(airfield)

	// queueToRemove := make(map[int]bool, 0)
	for {
		fmt.Println(len(airfield.wires))
		if len(airfield.wires) == 1 {
			for center := range airfield.wires {
				fmt.Println("center is", center)
			}
			return
		}
		removed := make(map[int]bool, 0)
		for from, to := range airfield.wires {
			if len(to) % 2 == 1 || len(to) == 2 {
				removed[from] = true //remove node
				delete(airfield.wires, from)
				// queueToRemove[from] = true
			}
		}
		// fmt.Println("removing edges", removed)
		for from := range airfield.wires {
			for key := range removed {
				delete(airfield.wires[from], key)
			}
		}

		// fmt.Println("removed", removed)
		// fmt.Println(airfield)
	}
}

func main() {
	filename := "sample.txt"
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	var airfield Airfield
	var content []string

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		content = append(content, line)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	airfield = parse(content)

	first(airfield)
}