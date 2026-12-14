package day06

import (
	"strconv"
	"strings"
)

type LinkedList map[int][]int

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

func RelationToLinkedList(relations [][]int) LinkedList {
	linkedList := make(LinkedList)

	for _, relation := range relations {
		a := relation[0]
		for _, b := range relation[1:] {
			AddEdge(linkedList, a, b)
		}
	}

	return linkedList
}

func AddEdge(ll LinkedList, a, b int) {
	ll[a] = append(ll[a], b)
	ll[b] = append(ll[b], a)
}

func Part1(data []byte) int {
	relations := PassData(data)
	ll := RelationToLinkedList(relations)

	return len(ll) //TODO
}
