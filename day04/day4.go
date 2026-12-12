package day04

func repeats(s, p string) bool {
	for i := range len(s) {
		if s[i] != '?' && s[i] != p[i%len(p)] {
			return false
		}
	}
	return true
}

func resolveQuestionMark(s, p string) (bool, int, rune) {
	for i := range len(s) {
		if s[i] == '?' {
			continue
		}
		j := i % len(p)
		if p[j] == '?' {
			return true, j, rune(s[i])
		}
		if s[i] != p[j] {
			break
		}
	}
	return false, -1, '?'
}

func Part1(s string) int {
	if repeats(s, string(s[0])) {
		return 1
	}

	pattern := string(s[0])
	copied := 1

	for !repeats(s, pattern) {
		ok, i, l := resolveQuestionMark(s, pattern)
		if ok {
			tmp := []byte(pattern)
			tmp[i] = byte(l)
			pattern = string(tmp)
		} else {
			copied++
			pattern = s[:copied]
		}
	}

	return len(pattern)
}
