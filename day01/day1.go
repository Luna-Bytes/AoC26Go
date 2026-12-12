package day01

import (
	"cmp"
	"slices"
)

type kv struct {
	ID    int
	Count int
}

func run(input []int, reversed bool) int {
	m := make(map[int]int)
	for _, id := range input {
		m[id]++
	}

	entries := make([]kv, 0, len(m))
	for id, c := range m {
		entries = append(entries, kv{id, c})
	}

	slices.SortFunc(entries, func(a, b kv) int {
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return cmp.Compare(b.ID, a.ID)
	})

	if reversed {
		return entries[len(entries)-1].ID * entries[len(entries)-2].ID * entries[len(entries)-3].ID
	}
	return entries[0].ID * entries[1].ID * entries[2].ID
}
