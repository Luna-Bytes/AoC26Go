package day04

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
)

func parseFile(data []byte) []string {
	return strings.Fields(string(data))
}

var testValues = [6]int{3, 2, 5, 4, 1, 1}

func TestPart1Examples(t *testing.T) {
	data, err := os.ReadFile("testdata/test.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("test.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}
	total := 0
	for i, line := range parseFile(data) {
		t.Run(string(rune(i)), func(t *testing.T) {
			want := testValues[i]
			got := Part1(line)
			if got != want {
				t.Errorf("got %d, want %d", got, want)
			}
			total += got
		})
	}
	if total != 16 {
		t.Errorf("got %d, want %d", total, 16)
	}
}

func TestPart1(t *testing.T) {
	total := 0
	data, err := os.ReadFile("testdata/input.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("input.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}
	for _, line := range parseFile(data) {
		total += Part1(line)
	}
	t.Log(total)
}

func TestPart2Example(t *testing.T) {
	data, err := os.ReadFile("testdata/test2.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("test.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}
	s := strings.Join(strings.Fields(string(data)), "")
	want := 16
	got := Part1(s)

	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	data, err := os.ReadFile("testdata/input.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("test.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}
	s := strings.Join(strings.Fields(string(data)), "")
	got := Part1(s)

	t.Log(got)
}
