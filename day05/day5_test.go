package day05

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
)

func TestPart1Example(t *testing.T) {
	data, err := os.ReadFile("testdata/test.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("test.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}
	s := strings.Join(strings.Fields(string(data)), "")

	want := 4268
	got := Part1(s)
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
	s := strings.Join(strings.Fields(string(data)), "")

	t.Log(Part1(s))
}
