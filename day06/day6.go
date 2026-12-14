package day06

import (
	"slices"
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

func deleteNodeAndEdges(ll LinkedList, node int) {
	neighbors := ll[node]
	delete(ll, node)
	for _, n := range neighbors {
		ll[n] = slices.DeleteFunc(ll[n], func(r int) bool { return r == node })
	}
}

func Part1(data []byte) int {
	relations := PassData(data)
	ll := RelationToLinkedList(relations)

	for len(ll) > 1 {
		deleteQueue := make([]int, 1)
		for node := range ll {
			if len(ll[node]) < 4 {
				deleteQueue = append(deleteQueue, node)
			}
		}
		for _, node := range deleteQueue {
			deleteNodeAndEdges(ll, node)
		}
	}
	var result int
	for node := range ll {
		result = node
	}

	return result
}

type Point struct {
	X int
	Y int
}

func Part2(data []byte) Point {
	relations := PassData(data)
	ll := RelationToLinkedList(relations)
	//TODO everything

	return Point{20, 20}
}
