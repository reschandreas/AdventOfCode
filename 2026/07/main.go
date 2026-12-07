package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Instruction struct {
	name      string
	dependsOn map[string]bool
	solved    bool
	x         int
	y         int
	text      string
}

func reverseInstruction(instruction Instruction) []Instruction {
	insts := make([]Instruction, 0)
	if instruction.text == "relative" {
		for key := range instruction.dependsOn {
			rev := make(map[string]bool, 0)
			rev[instruction.name] = true
			i := Instruction{
				name:      key,
				dependsOn: rev,
				solved:    false,
				x:         instruction.x * -1,
				y:         instruction.y * -1,
			}
			insts = append(insts, i)
		}
	} else {
		fmt.Println("dont know how to reverse atm")
	}
	return insts
}

func parseLine(line string) (Instruction, error) {
	//definite instruction
	if strings.Contains(line, " is at ") {
		parts := strings.Split(line, " is at ")
		coords := strings.Split(parts[1], ",")
		x, _ := strconv.Atoi(coords[0])
		y, _ := strconv.Atoi(coords[1])
		return Instruction{
			name:      parts[0],
			solved:    true,
			dependsOn: make(map[string]bool, 0),
			x:         x,
			y:         y,
			text:      "solved",
		}, nil
	}
	if strings.Contains(line, " is ") && strings.Contains(line, " from ") {
		parts := strings.Split(line, " is ")
		rest := strings.Split(parts[1], " from ")
		coords := strings.Split(rest[0], ",")
		x, _ := strconv.Atoi(coords[0])
		y, _ := strconv.Atoi(coords[1])
		dependsOn := make(map[string]bool, 0)
		dependsOn[rest[1]] = true
		return Instruction{
			name:      parts[0],
			solved:    false,
			dependsOn: dependsOn,
			x:         x,
			y:         y,
			text:      "relative",
		}, nil
	}
	if strings.Contains(line, " is between ") {
		parts := strings.Split(line, " is between ")
		dependsOn := make(map[string]bool, 0)
		for _, v := range strings.Split(parts[1], " and ") {
			dependsOn[v] = true
		}
		return Instruction{
			name:      parts[0],
			solved:    false,
			dependsOn: dependsOn,
			x:         0,
			y:         0,
			text:      "between",
		}, nil
	}
	return Instruction{}, nil
}

func parse(lines []string) map[string]Instruction {
	instructions := make(map[string]Instruction, 0)
	for _, line := range lines {
		inst, _ := parseLine(line)
		instructions[inst.name] = inst
	}
	return instructions
}

func first(instructions map[string]Instruction) {
	solve(instructions, "SHOVEL")
}


func solve(instructions map[string]Instruction, target string) {
	for {
		if instructions[target].solved {
			break
		}
		for key, instruction := range instructions {
			if instruction.solved {
			} else {
				canSolve := true
				for d := range instruction.dependsOn {
					if !instructions[d].solved {
						canSolve = false
						break
					}
				}
				if !canSolve {
					continue
				}
				if instruction.text == "relative" {
					for d := range instruction.dependsOn {
						dep := instructions[d]
						instruction.x += dep.x
						instruction.y += dep.y
					}
					instruction.solved = true
					instructions[key] = instruction
				}
				if instruction.text == "between" {
					tmp := make([]string, 0)
					for d := range instruction.dependsOn {
						tmp = append(tmp, d)
						dep := instructions[d]
						instruction.x += dep.x
						instruction.y += dep.y
					}
					x := make([]int, 2)
					x[0] = instructions[tmp[0]].x
					x[1] = instructions[tmp[1]].x
					if x[1] > x[0] {
						x[0], x[1] = x[1], x[0]
					}
					y := make([]int, 2)
					y[0] = instructions[tmp[0]].y
					y[1] = instructions[tmp[1]].y
					if y[1] > y[0] {
						y[0], y[1] = y[1], y[0]
					}
					instruction.solved = true
					instruction.x = (x[0]-x[1])/2 + x[1]
					instruction.y = (y[0]-y[1])/2 + y[1]
					instructions[key] = instruction
				}
			}
		}
	}
	fmt.Println(target, "is at", fmt.Sprintf("%d,%d", instructions[target].x, instructions[target].y))
}

func second(instructions map[string]Instruction) {
	fmt.Println("got", len(instructions), "instructions")
	for _, instruction := range instructions {
		for dep := range instruction.dependsOn {
			if dep == "X" {
				for _, inst := range reverseInstruction(instruction) {
					instructions[inst.name] = inst
				}
			}
		}
	}
	fmt.Println("have", len(instructions), "instructions")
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

	var instructions = parse(content)

	first(instructions)

	instructions = parse(content)

	second(instructions)
}
