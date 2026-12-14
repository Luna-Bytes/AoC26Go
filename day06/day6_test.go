package day06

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

	want := 6
	got := Part1(data)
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

	t.Log(Part1(data))
}
