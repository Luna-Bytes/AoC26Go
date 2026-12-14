package day06

import (
	"regexp"
	"strconv"
	"strings"
)

var re = regexp.MustCompile(`(?m)^(\d)-(\d)(?:,(\d))*$`)

func PassData(data []byte) [][]int {
	lines := strings.Fields(string(data))
	var relations [][]int
	for _, line := range lines {
		values := strings.FieldsFunc(line, func(r rune) bool {
			return r == '-' || r == ','
		})
		var ints []int

		for _, value := range values {
			i, _ := strconv.Atoi(value)
			ints = append(ints, i)
		}

		relations = append(relations, ints)
	}

	return relations
}

func Part1(data []byte) int {
	relations := PassData(data)

	return len(relations) //TODO
}
