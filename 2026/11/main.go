package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type Instruction struct {
	diff           int
	limit          int
	secondOperator rune
	operator       rune
}

func (i Instruction) String() string {
	str := "acc = "
	switch i.operator {
	case '+':
		str += "acc + " + fmt.Sprintf("%d", i.diff)
	case '-':
		str += fmt.Sprintf("%d", i.diff) + " - acc"
	case '<':
		if i.secondOperator == '-' {
			str += fmt.Sprintf("%d", i.diff) + " - acc"
		} else {
			str += "acc + " + fmt.Sprintf("%d", i.diff)
		}
		str += " if " + string(i.operator) + " " + fmt.Sprintf("%d", i.limit)
	case '>':
		if i.secondOperator == '-' {
			str += fmt.Sprintf("%d", i.diff) + " - acc"
		} else {
			str += "acc + " + fmt.Sprintf("%d", i.diff)
		}
		str += " if " + string(i.operator) + " " + fmt.Sprintf("%d", i.limit)
	}
	return str
}

func (i Instruction) Run(input int) int {
	switch i.operator {
	case '+':
		return input + i.diff
	case '-':
		return i.diff - input
	case '<':
		if input < i.limit {
			if i.secondOperator == '-' {
				return i.diff - input
			} else {
				return input + i.diff
			}
		}
	case '>':
		if input > i.limit {
			if i.secondOperator == '-' {
				return i.diff - input
			} else {
				return input + i.diff
			}
		}
	}
	return input
}

func parse(content []string) []Instruction {
	program := make([]Instruction, 0)
	for _, line := range content {
		if strings.Contains(line, " if ") {
			inst := strings.Split(line, " if acc ")
			//first part
			diff := 0
			operator := '<'
			secondOperator := '-'
			limit := 0
			if strings.Contains(inst[0], " - acc") {
				substracting, _ := strconv.Atoi(strings.Replace(strings.Replace(inst[0], "acc = ", "", 1), " - acc", "", 1))
				diff = substracting
				secondOperator = '-'
			} else {
				adding, _ := strconv.Atoi(strings.Replace(inst[0], "acc = acc + ", "", 1))
				diff = adding
				secondOperator = '+'
			}
			//second part
			if strings.Contains(inst[1], "<") {
				operator = '<'
				lim, _ := strconv.Atoi(strings.Replace(inst[1], "< ", "", 1))
				limit = lim
			} else {
				operator = '>'
				lim, _ := strconv.Atoi(strings.Replace(inst[1], "> ", "", 1))
				limit = lim
			}
			program = append(program, Instruction{
				diff:           diff,
				operator:       operator,
				limit:          limit,
				secondOperator: secondOperator,
			})
		} else {
			if strings.Contains(line, " - acc") {
				substracting, _ := strconv.Atoi(strings.Replace(strings.Replace(line, "acc = ", "", 1), " - acc", "", 1))
				program = append(program, Instruction{
					diff:     substracting,
					operator: '-',
				})
			} else {
				adding, _ := strconv.Atoi(strings.Replace(line, "acc = acc + ", "", 1))
				program = append(program, Instruction{
					diff:     adding,
					operator: '+',
				})
			}
		}
	}
	return program
}

func first(instructions []Instruction, input int) {
	for _, instruction := range instructions {
		input = instruction.Run(input)
	}
	fmt.Println("result is", input)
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

	first(input, 2026)
}
