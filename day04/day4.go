package day04

func longEnough(s string, n int) bool {
	p := make([]rune, n)
	for i := range s {
		if s[i] == '?' {
			continue
		}
		j := i % n
		if p[j] != 0 && p[j] != rune(s[i]) {
			return false
		}
		p[j] = rune(s[i])
	}
	return true
}

func Part1(s string) int {
	for n := 1; n < len(s); n++ {
		if longEnough(s, n) {
			return n
		}
	}
	return len(s)
}
