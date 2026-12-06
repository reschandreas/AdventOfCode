package main

import (
	"testing"
)

func TestMul(t *testing.T) {
	output := 4
	command := Command{
		instruction: "*",
		value: 23,
	}
	want := output * 23
	got := press(output, command, false)
	if want != got {
		t.Errorf("should be %d not %d", want, got)
	}
}

func TestAppend(t *testing.T) {
	output := 4
	command := Command{
		instruction: "",
		value: 9,
	}
	want := 49
	got := press(output, command, false)
	if want != got {
		t.Errorf("should be %d not %d", want, got)
	}
}

func TestDiv(t *testing.T) {
	output := 12
	command := Command{
		instruction: "/",
		value: 3,
	}
	want := 4
	got := press(output, command, false)
	if want != got {
		t.Errorf("should be %d not %d", want, got)
	}
}

func TestReplace(t *testing.T) {
	output := 101
	command := Command{
		input: 1,
		instruction: "->",
		value: 8,
	}
	want := 808
	got := press(output, command, false)
	if want != got {
		t.Errorf("should be %d not %d", want, got)
	}
}

func TestOct(t *testing.T) {
	output := 123
	command := Command{
		instruction: "oct",
		value: 0,
	}
	want := 173
	got := press(output, command, false)
	if want != got {
		t.Errorf("should be %d not %d", want, got)
	}
}
func TestBksp(t *testing.T) {
	output := 12
	command := Command{
		instruction: "bksp",
		value: 0,
	}
	want := 1
	got := press(output, command, false)
	if want != got {
		t.Errorf("should be %d not %d", want, got)
	}
	output = 1
	want = 0
	got = press(output, command, false)
	if want != got {
		t.Errorf("should be %d not %d", want, got)
	}
}

func TestMulRestricted(t *testing.T) {
	output := 4096
	command := Command{
		instruction: "*",
		value: 2,
	}
	want := output * 2
	got := press(output, command, true)
	if want != got {
		t.Errorf("should be %d not %d", want, got)
	}

	output = got

	want = output
	got = press(output, command, true)
	if want != got {
		t.Errorf("should be %d not %d", want, got)
	}
}
