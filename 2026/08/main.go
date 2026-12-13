package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Input struct {
	seed   string
	start  int64
	length int64
}

type Mover struct {
	from  int
	to    int
	input string
}

func (m Mover) String() string {
	// return fmt.Sprintf("%d -> %d [%s], diff %d", m.from, m.to, m.input, (m.to - m.from) % 5)
	return fmt.Sprintf("%d", (m.to-m.from)%5)
}

func getLast(stack string, n int, offset int) (string, []Mover) {
	var result strings.Builder
	helper := make([]Mover, 0)
	for i := 2*n - 1; i >= n; i-- {
		helper = append(helper, Mover{
			from:  len(stack) - offset + i - 1,
			to:    len(stack) + result.Len(),
			input: string(stack[i-1]),
		})
		result.WriteByte(stack[i-1])
	}
	return result.String(), helper
}

func buildLength(input Input) (string, []Mover) {
	result := input.seed
	step := 0
	stop := int64(input.start + input.length)
	tmp := make([]Mover, 0)
	for {
		step++
		if len(result) > int(stop) {
			break
		}
		adding, helper := getLast(result, step, len(result))
		result += adding
		tmp = append(tmp, helper...)
	}
	return result, tmp
}

func first(input Input) {
	tmp, _ := buildLength(input)
	pwd := tmp[input.start-1 : input.start+input.length-1]
	// for _, v := range helper {
	// 	fmt.Println(v)
	// }
	fmt.Println("password is", string(pwd))
}

func smarter(input Input) []int {
	needed := make([]int, 0)
	for i, _ := range input.seed {
		needed = append(needed, i)
	}
	reallength := int64(len(input.seed))
	// offset := int64(0)
	step := int64(0)
	for {
		step++
		if reallength > (input.start + input.length) {
			return needed
		}
		adding := make([]int, step)
		copy(adding, needed[0:step])
		slices.Reverse(adding)

		needed = append(needed, adding...)
		needed = needed[1:]
		reallength += int64(step)
	}
}

func getIteration(index int64, seed int) (int64, int64) {
	iteration := int64(0)
	length := int64(seed)
	for {
		if length > index {
			break
		}
		iteration++
		length += iteration

	}
	return iteration, length - (2 * iteration)
}

func smartest(index, seed int64) int {
	iteration, length := getIteration(index, int(seed))
	// fmt.Printf("%d comes from iteration %d\n", index, iteration)
	if iteration <= 1 {
		return int(index) % int(seed)
	}
	offset := index - (iteration + length)
	offset = offset
	base := iteration - 1
	top := base + iteration
	newIndex := top - offset - 1
	// fmt.Println(l - length)
	return smartest(newIndex, seed)
}

func second(input Input) {
	var pwd strings.Builder
	seedLength := len(input.seed)
	// tmp := smartest(9, int64(seedLength))
	// fmt.Println(string(input.seed[tmp]))
	for i := input.start - 1; i < input.start+input.length - 1; i++ {
		tmp := smartest(i, int64(seedLength))
		pwd.WriteByte(input.seed[tmp])
	}

	fmt.Println("password is", pwd.String())
}

func parse(content []string) Input {
	seed := strings.Replace(content[0], "Seed: ", "", 1)
	start, _ := strconv.Atoi(strings.Replace(content[1], "Password start: ", "", 1))
	length, _ := strconv.Atoi(strings.Replace(content[2], "Password length: ", "", 1))

	return Input{
		seed:   seed,
		start:  int64(start),
		length: int64(length),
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

	input.start = input.start + 100_000_000_000_000
	second(input)
}
