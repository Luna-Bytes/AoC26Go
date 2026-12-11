package day1

import (
	"errors"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestPart1Example(t *testing.T) {
	data, err := os.ReadFile("testdata/example.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("example.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		reverse bool
		want    int
	}{
		{
			name:    "not reversed",
			reverse: false,
			want:    186276,
		},
		{
			name:    "reversed",
			reverse: true,
			want:    193050,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(convertToIds(data), tt.reverse)
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func convertToIds(data []byte) []int {
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	var nums []int
	for _, line := range lines {
		num, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		nums = append(nums, num)
	}
	return nums
}

func TestPart1Input(t *testing.T) {
	data, err := os.ReadFile("testdata/input.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("input.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}

	t.Log(run(convertToIds(data), false))
}

func TestPart2Input(t *testing.T) {
	data, err := os.ReadFile("testdata/input.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("input.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}

	t.Log(run(convertToIds(data), true))
}
