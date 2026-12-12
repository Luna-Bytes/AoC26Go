package day03

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
)

func parseFile(data []byte) []treemap {
	var parsedMaps []treemap
	for mapStr := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n\n") {
		tm := treemap{}
		for line := range strings.SplitSeq(mapStr, "\n") {
			row := make([]bool, len(line))
			for i, char := range line {
				row[i] = char == '#' // single quotes: rune
			}
			tm = append(tm, row)
		}
		parsedMaps = append(parsedMaps, tm)
	}
	return parsedMaps
}

func TestParser(t *testing.T) {
	data, err := os.ReadFile("testdata/part1/1s.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("input.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}
	t.Log(parseFile(data))
}

func runTest(t *testing.T, d []byte, expected int, part int) {
	for i, m := range parseFile(d) {
		t.Run(string(rune(i)), func(t *testing.T) {
			var got int
			switch part {
			case 2:
				got = Part2(m)
				break
			default:
				got = Part1(m)
			}
			if got != expected {
				t.Errorf("expected %v, got %v", expected, got)
			}
		})
	}
}

func TestPart1Examples(t *testing.T) {
	testFilesPart1 := [4]string{"1s.txt", "2s.txt", "5.txt", "30.txt"}
	expects := [4]int{1, 2, 5, 30}
	for i, testFile := range testFilesPart1 {
		data, err := os.ReadFile("testdata/part1/" + testFile)
		if errors.Is(err, fs.ErrNotExist) {
			t.Skip(".txt not found")
		} else if err != nil {
			t.Fatal(err)
		}
		runTest(t, data, expects[i], 1)
	}
}

func TestPart2Examples(t *testing.T) {
	testFilesPart2 := [4]string{"1s.txt", "5.txt", "6s.txt", "196.txt"}
	expects := [4]int{1, 5, 6, 196}
	for i, testFile := range testFilesPart2 {
		data, err := os.ReadFile("testdata/part2/" + testFile)
		if errors.Is(err, fs.ErrNotExist) {
			t.Skip(".txt not found")
		} else if err != nil {
			t.Fatal(err)
		}
		runTest(t, data, expects[i], 2)
	}
}

func TestPart1(t *testing.T) {
	data, err := os.ReadFile("testdata/input.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip(".txt not found")
	} else if err != nil {
		t.Fatal(err)
	}

	t.Log(Part1(parseFile(data)[0]))
}

func TestPart2(t *testing.T) {
	data, err := os.ReadFile("testdata/input.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip(".txt not found")
	} else if err != nil {
		t.Fatal(err)
	}

	t.Log(Part2(parseFile(data)[0]))
}
