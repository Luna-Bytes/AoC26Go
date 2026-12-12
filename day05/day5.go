package day05

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type instruction struct {
	re  *regexp.Regexp
	run func(in int, args []int) int
}

var instructions = []instruction{
	{regexp.MustCompile(`^\[(\d)]$`), func(in int, args []int) int { return in*10 + args[0] }},
	{regexp.MustCompile(`^\[\*(\d)]$`), func(in int, args []int) int { return in * args[0] }},
	{regexp.MustCompile(`^\[/(\d)]$`), func(in int, args []int) int { return in / args[0] }},
	{regexp.MustCompile(`^\[(\d)->(\d)]$`), func(in int, args []int) int {
		s := strconv.Itoa(in)
		s = strings.ReplaceAll(s, strconv.Itoa(args[0]), strconv.Itoa(args[1]))
		res, _ := strconv.Atoi(s)
		return res
	}},
	{regexp.MustCompile(`^\[oct]$`), func(in int, args []int) int {
		res, _ := strconv.Atoi(strconv.FormatInt(int64(in), 8)) // had to look that up
		return res
	}},
	{regexp.MustCompile(`^\[bksp]$`), func(in int, args []int) int {
		if in < 10 {
			return 0
		}
		return in / 10
	}},
}

func runInstruction(in int, s string) (int, error) {
	for _, i := range instructions {
		if i.re.MatchString(s) {
			substr := i.re.FindStringSubmatch(s)
			args := make([]int, len(substr)-1)
			for j, v := range substr[1:] {
				n, err := strconv.Atoi(v)
				if err != nil {
					return in, err
				}
				args[j] = n
			}
			return i.run(in, args), nil
		}
	}
	return in, fmt.Errorf("no instruction found for %s", s)
}

func recursiveLoop(o []string, showedUp map[int]bool, instructions []string) {
	showedUp[compute(instructions)] = true
	if len(instructions) == 3 {
		return
	}
	for _, v := range o {
		recursiveLoop(o, showedUp, append(instructions, v))
	}
}

func compute(instructions []string) int {
	total := 0
	for _, s := range instructions {
		after, err := runInstruction(total, s)
		if err != nil {
			panic(err)
		}
		total = after
	}
	return total
}

func Part1(s string) int {
	options := strings.Fields(s)
	showedUp := make(map[int]bool)

	recursiveLoop(options, showedUp, []string{})

	total := 0
	for key := range showedUp {
		total += key
	}
	return total
}

func Part2(s string) int {
	options := strings.Fields(s)
	showedUp := make(map[int]bool)

	recursiveLoopWithSafeguard(options, showedUp, 0)

	total := 0
	for key := range showedUp {
		total += key
	}
	return total
}

func recursiveLoopWithSafeguard(o []string, showedUp map[int]bool, value int) {
	showedUp[value] = true
	for _, v := range o {
		next, err := runInstruction(value, v)
		if err != nil {
			panic(err)
		}
		if next < 10000 && !showedUp[next] {
			recursiveLoopWithSafeguard(o, showedUp, next)
		}
	}
}
