package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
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

	want := 8
	if input.length != want {
		t.Errorf("should be %d not %d", want, input.length)
	}
	want = 60
	if input.start != want {
		t.Errorf("should be %d not %d", want, input.start)
	}
	if input.seed != "abcde" {
		t.Errorf("should be %s not %s", "abcde", input.seed)
	}
}

func TestStep1(t *testing.T) {
	input := Input{
		seed: "abcde",
		length: 8,
		start: 60,
	}
	want := []int{0}
	got := indicesAt(1, input.length)

	if !slices.Equal(got, want) {
		t.Errorf("should be %d not %d", want, got)
	}
}

func TestStep2(t *testing.T) {
	input := Input{
		seed: "abcde",
		length: 8,
		start: 60,
	}
	want := []int{2, 1}
	got := indicesAt(2, input.length)

	if !slices.Equal(got, want) {
		t.Errorf("should be %d not %d", want, got)
	}
}

func TestStep3(t *testing.T) {
	input := Input{
		seed: "abcde",
		length: 8,
		start: 60,
	}
	want := []int{4, 3, 2}
	got := indicesAt(3, input.length)

	if !slices.Equal(got, want) {
		t.Errorf("should be %d not %d", want, got)
	}
}

func TestStep4(t *testing.T) {
	input := Input{
		seed: "abcde",
		length: 8,
		start: 60,
	}
	want := []int{3, 0, 4, 3}
	got := indicesAt(4, input.length)


	if !slices.Equal(got, want) {
		t.Errorf("should be %d not %d", want, got)
	}
}