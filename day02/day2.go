package day02

import (
	"cmp"
	"slices"
	"strconv"
)

type distances map[string]map[string]int

const pattern string = "roygbv"

func generateDict() distances {
	dict := make(distances)
	hehe := [6]int{1, 2, 3, 4, 5, 6}

	for _, letter := range pattern {
		last := hehe[5]
		copy(hehe[1:], hehe[:5])
		hehe[0] = last

		letters := []rune(pattern)
		m := make(map[string]int)
		for i, n := range hehe {
			m[string(letters[i])] = n
		}
		dict[string(letter)] = m
	}

	return dict
}

func Part1(letters string) int {
	dict := generateDict()

	var totalDistance int
	var lastLetter string = "r"
	for _, letter := range letters {
		distancToNext, ok := dict[string(lastLetter)]
		if !ok {
			panic(ok)
		}
		totalDistance += distancToNext[string(letter)]
		lastLetter = string(letter)
	}
	return totalDistance
}

func toCount(s string) map[string]int {
	m := make(map[string]int)
	for _, letter := range s {
		m[string(letter)]++
	}
	return m
}

type counts struct {
	letter string
	count  int
}

func getNextLetter(dict distances, lastLetter string, count map[string]int) string {
	if count[lastLetter] > 0 {
		return lastLetter
	}

	entries := make([]counts, 0, len(count))
	for id, c := range count {
		entries = append(entries, counts{id, c})
	}

	slices.SortFunc(entries, func(a, b counts) int {
		if c := cmp.Compare(b.count, a.count); c != 0 {
			return c
		}
		return cmp.Compare(b.count, a.count)
	})

	for letter, count := range entries {
		if count.count > 0 {
			return string(rune(letter))
		}
	}
	panic("no letter found")
}

func Part2(letters string) int {
	dict := generateDict()
	count := toCount(letters)

	var totalDistance int
	var lastLetter string = "r"
	for _, letter := range letters {
		distanceToNext, ok := dict[string(lastLetter)]
		if !ok {
			panic(ok)
		}
		totalDistance += distanceToNext[string(letter)]
		lastLetter = string(letter)
	}
	return totalDistance
}
