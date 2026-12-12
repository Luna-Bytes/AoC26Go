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

func TestPart1Examples(t *testing.T) {

}

func TestPart2Examples(t *testing.T) {

}

func TestPart1(t *testing.T) {

}

func TestPart2(t *testing.T) {

}
