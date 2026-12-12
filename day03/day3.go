package day03

type treemap [][]bool

func countSquaresAtPosition(t treemap, x, y int) int {
	if !t[y][x] {
		return 0
	}

	maxX := len(t[0])
	maxY := len(t)

	count := 0

	for offset := 1; offset < min(maxX-x, maxY-y); offset++ {
		if t[y+offset][x] && t[y][x+offset] && t[y+offset][x+offset] {
			count++
		}
	}
	return count
}

func Part1(t treemap) int {
	total := 0
	for y, row := range t {
		for x := range row {
			total += countSquaresAtPosition(t, x, y)
		}
	}
	return total
}

func Part2(t treemap) int {
	return 0
}
