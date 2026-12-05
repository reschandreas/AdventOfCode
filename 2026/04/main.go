package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Line struct {
	chars    []string
	sequence []string
}

func wouldFit(line, pattern []string) bool {
	for offset := 0; offset < len(line); offset += len(pattern) {
		for pIndex := 0; pIndex < len(pattern); pIndex++ {
			if (offset + pIndex) < len(line) {
				if pattern[pIndex] == "?" && line[offset+pIndex] != "?" {
					pattern[pIndex] = line[offset+pIndex]
				}
				if line[offset+pIndex] != pattern[pIndex] && line[offset+pIndex] != "?" {
					return false
				}
			}
		}
	}
	return true
}

func slidingWindow(line Line) []string {
	for length := 1; length <= len(line.chars); length++ {
		pattern := make([]string, length)
		copy(pattern, line.chars[:length])
		l := Line{
			chars:    make([]string, len(line.chars)),
			sequence: make([]string, 0),
		}
		copy(l.chars, line.chars)
		if wouldFit(l.chars, pattern) {
			return pattern
		}
	}
	return make([]string, 0)
}

func parse(lines []string) []Line {
	var result []Line
	for _, line := range lines {
		result = append(result, Line{chars: strings.Split(line, "")})
	}
	return result
}

func first(lines []Line) {
	sum := 0
	for _, line := range lines {
		least := slidingWindow(line)
		line.sequence = least
		sum += len(least)
		fmt.Println(line)
	}
	fmt.Println(sum)
}

func second(lines []Line) []string {
	var chars []string
	for _, l := range lines {
		chars = append(chars, l.chars...)
	}
	line := Line {
		chars: chars,
		sequence: make([]string, 0),
	}
	return slidingWindow(line)
}


func main() {
	filename := "sample.txt"
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	var lines []Line
	var content []string

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		content = append(content, line)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	lines = parse(content)

	first(lines)

	second := second(lines)
	fmt.Println(len(second))
}