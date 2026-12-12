package day04

const possibleLetters = "?roygbv"

func buildDictionary() map[rune]int {
	dict := make(map[rune]int)
	for i, letter := range possibleLetters {
		dict[letter] = i
	}
	return dict
}

func stringToInts(s string) []int {
	conversionTable := buildDictionary()
	var result []int
	for _, letter := range s {
		result = append(result, conversionTable[letter])
	}
	return result
}

func repeats(s, p string) bool {
	for i := range len(s) {
		if s[i] != p[i%len(p)] {
			return false
		}
	}
	return true
}

func Part1(s string) int {
	ints := stringToInts(s)

	return len(ints)
}
