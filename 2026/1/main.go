package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/dakyskye/AoC/2026/utils"
)

func main() {
	input := utils.Read("./input.txt")
	part1(input)
	part2(input)
}

func part1(input string) {
	res := mostCommonNumbersMultiplied(input)
	fmt.Println(res)
}

func part2(input string) {
	res := leastCommonNumbersMultiplied(input)
	fmt.Println(res)
}

func mostCommonNumbersMultiplied(input string) int {
	nums := make(map[int]int)

	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		num := utils.StringToInt(line)

		nums[num] += 1
	}

	tops := []int{}
	for num := range nums {
		tops = append(tops, num)
	}

	sort.Slice(tops, func(i, j int) bool {
		return nums[tops[i]] > nums[tops[j]]
	})

	return tops[0] * tops[1] * tops[2]
}

func leastCommonNumbersMultiplied(input string) int {
	nums := make(map[int]int)

	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		num := utils.StringToInt(line)

		nums[num] += 1
	}

	tops := []int{}
	for num := range nums {
		tops = append(tops, num)
	}

	sort.Slice(tops, func(i, j int) bool {
		return nums[tops[i]] < nums[tops[j]]
	})

	return tops[0] * tops[1] * tops[2]
}
