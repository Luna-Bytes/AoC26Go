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

func runTestFor(t *testing.T, d []byte, expected int) {
	for i, m := range parseFile(d) {
		t.Run(string(rune(i)), func(t *testing.T) {
			got := Part1(m)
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
			t.Skip("input.txt not found")
		} else if err != nil {
			t.Fatal(err)
		}
		runTestFor(t, data, expects[i])
	}
}

func TestPart2Examples(t *testing.T) {

}

func TestPart1(t *testing.T) {

}

func TestPart2(t *testing.T) {

}
