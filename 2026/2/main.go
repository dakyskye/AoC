package main

import (
	"fmt"
	"strings"

	"github.com/dakyskye/AoC/2026/utils"
)

func main() {
	input := utils.Read("./input.txt")
	part1(input)
	part2(input)
}

func part1(input string) {
	res := calculateTravelDistance(input)
	fmt.Println(res)
}

func part2(input string) {
	res := calculateRearangedTravelDistance(input)
	fmt.Println(res)
}

func calculateTravelDistance(input string) int {
	program := strings.TrimSpace(input)

	curPos, distance := 'r', 0

	for _, w := range program {
		newPos, dist := advance(curPos, w)
		curPos = newPos
		distance += dist
	}

	return distance
}

func distanceToNextR(from rune) int {
	switch from {
	case 'r':
		return 6
	case 'o':
		return 5
	case 'y':
		return 4
	case 'g':
		return 3
	case 'b':
		return 2
	case 'v':
		return 1
	}
	return 0
}

func distanceFromRTo(to rune) int {
	switch to {
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	case 'r':
		return 6
	}
	return 0
}

func currentOffset(cur rune) int {
	switch cur {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	}
	return 0
}

func advance(curPos rune, waypoint rune) (rune, int) {
	distance := distanceFromRTo(waypoint) - currentOffset(curPos)
	if distance < 1 {
		distance = distanceToNextR(curPos) + distanceFromRTo(waypoint)
	}

	return waypoint, distance
}

func calculateRearangedTravelDistance(input string) int {
	program := strings.TrimSpace(input)

	waypoints := make(map[rune]int)

	for _, w := range program {
		waypoints[w] += 1
	}

	newProgram := ""

	furtherWaypoints := []rune{'r', 'v', 'b', 'g', 'y', 'o'}

	for _, w := range furtherWaypoints {
		if c, ok := waypoints[w]; ok {
			newProgram += strings.Repeat(string(w), c)
		}
	}

	return calculateTravelDistance(newProgram)
}
