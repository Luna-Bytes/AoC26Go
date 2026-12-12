package day03

type treemap [][]bool

func countSquares(t treemap, x, y int) int {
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
			total += countSquares(t, x, y)
		}
	}
	return total
}

func countSquaresWithRotation(t treemap, x, y int) int {
	maxX := len(t[0])
	maxY := len(t)

	count := 0

	for offset := 1; offset < min(maxX-x, maxY-y); offset++ {
		for angle := range offset {
			if t[y][x+angle] &&
				t[y+offset-angle][x] &&
				t[y+angle][x+offset] &&
				t[y+offset][x+offset-angle] {
				count++
			}
		}
	}
	return count
}

func Part2(t treemap) int {
	total := 0
	for y, row := range t {
		for x := range row {
			total += countSquaresWithRotation(t, x, y)
		}
	}
	return total
}
