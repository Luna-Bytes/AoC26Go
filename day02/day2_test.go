package day02

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

func TestPart1Examples(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want int
	}{
		{
			name: "Example 1",
			got:  "obbvb",
			want: 16,
		},
		{
			name: "Example 2",
			got:  "roygbv",
			want: 11,
		},
		{
			name: "Example 3",
			got:  "vbgyor",
			want: 30,
		},
		{
			name: "Example 4",
			got:  "vvvvvv",
			want: 35,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Part1(tt.got)
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPart2Examples(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want int
	}{
		{
			name: "Example 1",
			got:  "vrvbvg",
			want: 33,
		},
		{
			name: "Example 2",
			got:  "groovyyoyo",
			want: 55,
		},
		{
			name: "Example 3",
			got:  "roygbvroygbvroygbv",
			want: 103,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Part2(tt.got)
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPart1Input(t *testing.T) {
	data, err := os.ReadFile("testdata/input.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("input.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}

	t.Log(Part1(string(data)))
}

func TestPart2Input(t *testing.T) {
	data, err := os.ReadFile("testdata/input.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("input.txt not found")
	} else if err != nil {
		t.Fatal(err)
	}

	t.Log(Part2(string(data)))
}
