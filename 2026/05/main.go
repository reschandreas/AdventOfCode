package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/mowshon/iterium/v2"
)

type Command struct {
	instruction string
	input       int
	value       int
}

func (c Command) String() string {
	if c.instruction == "->" {
		return fmt.Sprintf("[%d%s%d]", c.input, c.instruction, c.value)
	}

	if c.instruction == "bksp" {
		return fmt.Sprintf("[%s]", c.instruction)
	}
	return fmt.Sprintf("[%s%d]", c.instruction, c.value)
}

func splitValueFromInstruction(command string) Command {
	instruction := ""
	preInstruction := ""
	value := ""
	for _, v := range command {
		v := string(v)
		if v == "[" || v == "]" {
			continue
		}
		_, err := strconv.Atoi(v)
		if err != nil {
			instruction += v
			if instruction == "->" {
				value = ""
			}
		} else {
			if instruction == "" {
				preInstruction = v
			}
			value += v
		}
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		number = 0
	}
	old, err := strconv.Atoi(preInstruction)
	if err != nil {
		old = 0
	}
	return Command{
		instruction: instruction,
		input:       old,
		value:       number,
	}
}

func parseCommands(line string) []Command {
	var commands []Command
	for v := range strings.SplitSeq(line, " ") {
		commands = append(commands, splitValueFromInstruction(v))
	}
	return commands
}

func press(output int, command Command, restrict bool) int {
	result := output
	switch command.instruction {
	case "":
		{
			tmp := strconv.Itoa(output) + strconv.Itoa(command.value)
			n, err := strconv.Atoi(tmp)
			if err == nil {
				result = n
			}
		}
	case "*":
		{
			result = output * command.value
		}
	case "/":
		{
			result = output / command.value
		}
	case "->":
		{
			tmp := strconv.Itoa(output)

			tmp = strings.ReplaceAll(tmp, strconv.Itoa(command.input), strconv.Itoa(command.value))

			n, err := strconv.Atoi(tmp)
			if err == nil {
				result = n
			}
		}
	case "oct":
		{
			n, err := strconv.Atoi(strconv.FormatInt(int64(output), 8))
			if err == nil {
				result = n
			}
		}
	case "bksp":
		{
			tmp := strconv.Itoa(output)
			tmp = tmp[:len(tmp)-1]
			if len(tmp) == 0 {
				result = 0
			}
			n, err := strconv.Atoi(tmp)
			if err == nil {
				result = n
			}
		}
	}
	if restrict {
		if result > 9999 {
			return output
		}
	}
	return result
}

func pressAll(cmds []Command, restrict bool) int {
	output := 0
	for _, cmd := range cmds {
		output = press(output, cmd, restrict)
	}
	return output
}

func first(cmds []Command) int {
	var sums map[int]int = make(map[int]int)
	for length := 1; length <= 3; length++ {
		for v := range iterium.Product(cmds, length) {
			// lookup(0, length, v, false)
			s := pressAll(v[:], false)
			sums[s]++
		}
	}

	sum := 0
	for k := range sums {
		sum += k
	}

	return sum
}

func bfs(cmds []Command, restrict bool) int64 {
	sums := make(map[int]bool)
	queue := make(map[int]bool, 1)
	queue[0] = true

	loop := 0

	for {
		if !restrict {
			if loop > 2 {
				break
			}
		}

		if len(queue) == 0 {
			break
		}
		nextQueue := make(map[int]bool)
		for key := range queue {
			for _, cmd := range cmds {
				output := press(key, cmd, restrict)
				if _, ok := sums[output]; !ok {
					nextQueue[output] = true
					sums[output] = true
				}
			}
		}
		queue = nextQueue
		loop++
	}
	sum := int64(0)

	for k := range sums {
		sum += int64(k)
	}
	return sum
}

func second(cmds []Command) int64 {
	return bfs(cmds, true)
}

func main() {
	filename := "sample.txt"
	line, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	cmds := parseCommands(string(line))
	// fmt.Println(cmds)

	fmt.Println("first", first(cmds))
	fmt.Println("second", second(cmds))
}
