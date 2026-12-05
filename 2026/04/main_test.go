package main

import (
	"slices"
	"strings"
	"testing"
)

func TestFindSequenceNoQuestionMarks(t *testing.T) {
	line := Line{
		chars:    []string{"r", "g", "b", "r", "g", "b", "r", "g", "b", "r"},
		sequence: make([]string, 0),
	}
	got := slidingWindow(line)
	expected := [3]string{"r", "g", "b"}
	if expected != [3]string(got) {
		t.Errorf("expected %q but got %q", expected, got)
	}
}

func TestParsing(t *testing.T) {
	want := 6
	samples := `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`
	lines := parse(strings.Split(samples, "\n"))
	got := len(lines)
	if got != want {
		t.Errorf("TestParsing = %d, want %d", got, want)
	}
}

func TestSamples(t *testing.T) {
	samples := `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`
	want := [][]string{
		{"r", "g", "b"},
		{"v", "r"},
		{"o", "?", "y", "v", "?"},
		{"?", "v", "b", "g"},
		{"b"},
		{"?"},
	}
	lines := parse(strings.Split(samples, "\n"))
	for i, line := range lines {
		least := slidingWindow(line)
		line.sequence = least
		if !slices.Equal(line.sequence, want[i]) {
			t.Errorf("line %s should produce %s not %s", line.chars, want[i], line.sequence)
		}
	}
}

func TestBruteForce(t *testing.T) {
	line := Line{
		chars:    []string{"?", "r", "v"},
		sequence: make([]string, 0),
	}
	got := slidingWindow(line)
	want := [2]string{"v", "r"}
	if want != [2]string(got) {
		t.Errorf("want %q but got %q", want, got)
	}
}

func TestExample(t *testing.T) {
	line := Line{
		chars: []string{"v", "r", "b", "b"},
		sequence: make([]string, 0),
	}

	got := slidingWindow(line)
	want := [4]string{"v", "r", "b", "b"}

	if want != [4]string(got) {
		t.Errorf("line %s should produce %s not %s", line.chars, want, got)
	}
}

func TestSecondSample(t *testing.T) {
	samples := `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`
	want := [16]string{"r", "r", "o", "v", "b", "r", "g", "o", "g", "?", "y", "y", "?", "v", "r", "o"}
	lines := parse(strings.Split(samples, "\n"))
	got := second(lines)

	if len(want) != len(got) {
		t.Errorf("should be %d", len(want))
	}

	if want != [len(want)]string(got) {
		t.Errorf("should produce %s not %s", want, got)
	}
}
