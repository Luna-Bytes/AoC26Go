package day02

import (
	"cmp"
	"slices"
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

type kvdistances struct {
	letter   string
	distance int
}

func getNextLetter(dict distances, lastLetter string, count map[string]int) string {
	if count[lastLetter] > 0 {
		return lastLetter
	}

	convertedDict := dict[lastLetter]

	entries := make([]kvdistances, 0, len(dict))

	for letter, distance := range convertedDict {
		entries = append(entries, kvdistances{letter, distance})
	}

	slices.SortFunc(entries, func(a, b kvdistances) int {
		if c := cmp.Compare(b.distance, a.distance); c != 0 {
			return c
		}
		return cmp.Compare(b.distance, a.distance)
	})

	for _, entry := range entries {
		if count[entry.letter] > 0 {
			return entry.letter
		}
	}
	panic("no letter found")
}

func Part2(letters string) int {
	dict := generateDict()
	count := toCount(letters)

	var totalDistance int
	var lastLetter string = "r"
	for range letters {
		nextLetter := getNextLetter(dict, lastLetter, count)
		distanceToNext, ok := dict[string(lastLetter)][nextLetter]
		if !ok {
			panic(ok)
		}
		totalDistance += distanceToNext
		lastLetter = nextLetter
		count[nextLetter]--
	}
	return totalDistance
}
