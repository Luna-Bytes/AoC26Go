package day05

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

func TestPart1Example(t *testing.T) {
	data, err := os.ReadFile("testdata/test.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("test.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}
	s := string(data)

	want := 4268
	got := Part1(s)
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestPart2Example(t *testing.T) {
	data, err := os.ReadFile("testdata/test.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("test.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}
	s := string(data)

	want := 35332647
	got := Part2(s)
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestPart1(t *testing.T) {
	data, err := os.ReadFile("testdata/input.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("input.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}
	s := string(data)

	t.Log(Part1(s))
}

func TestPart2(t *testing.T) {
	data, err := os.ReadFile("testdata/input.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("input.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}
	s := string(data)

	t.Log(Part2(s))
}
