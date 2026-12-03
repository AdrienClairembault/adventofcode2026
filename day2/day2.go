package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

// https://adventofcode.com/2026/day/2
func main() {
	input, err := readInput()
	if err != nil {
		log.Fatal(err)
	}

	waypoints, err := parseInput(input)
	if err != nil {
		log.Fatal(err)
	}

	// Part 1
	fmt.Printf(
		"Solution for part 1: %d.\n",
		fullDistance(waypoints),
	)

	// Part 2
	occurrences := countOccurrences(waypoints)
	longestProgram := rewriteToLongestDistance(occurrences)
	fmt.Printf(
		"Solution for part 2: %d.\n",
		fullDistance(longestProgram),
	)
}

type Waypoint int

const (
	Red Waypoint = iota
	Orange
	Yellow
	Green
	Blue
	Violet
	NumberOfWaypoints
)

func readInput() (string, error) {
	content, err := os.ReadFile("input.txt")
	if err != nil {
		return "", err
	}

	return strings.Trim(string(content), "\r\n"), nil
}

func parseInput(input string) ([]Waypoint, error) {
	if len(input) == 0 {
		return nil, errors.New("input is empty")
	}

	waypoints := make([]Waypoint, 0, len(input))
	for _, char := range input {
		switch char {
		case 'r':
			waypoints = append(waypoints, Red)
		case 'o':
			waypoints = append(waypoints, Orange)
		case 'y':
			waypoints = append(waypoints, Yellow)
		case 'g':
			waypoints = append(waypoints, Green)
		case 'b':
			waypoints = append(waypoints, Blue)
		case 'v':
			waypoints = append(waypoints, Violet)
		default:
			return nil, fmt.Errorf("unexpected input value: %q", char)
		}
	}

	return waypoints, nil
}

func fullDistance(waypoints []Waypoint) int {
	distance := 0
	lastWaypoint := Red

	for _, waypoint := range waypoints {
		distance += distanceBetweenWaypoints(lastWaypoint, waypoint)
		lastWaypoint = waypoint
	}

	return distance
}

func distanceBetweenWaypoints(a, b Waypoint) int {
	if a < b {
		return int(b) - int(a)
	}
	if a == b {
		return int(NumberOfWaypoints)
	}
	return (int(b) + int(NumberOfWaypoints)) - int(a)
}

func countOccurrences(waypoints []Waypoint) map[Waypoint]int {
	occurrences := make(map[Waypoint]int, NumberOfWaypoints)
	for _, waypoint := range waypoints {
		occurrences[waypoint]++
	}

	return occurrences
}

func rewriteToLongestDistance(
	occurrences map[Waypoint]int,
) []Waypoint {
	var newWaypoints []Waypoint
	order := buildRewriteOrder()

	for _, waypoint := range order {
		part := slices.Repeat([]Waypoint{waypoint}, occurrences[waypoint])
		newWaypoints = append(newWaypoints, part...)
	}

	return newWaypoints
}

func buildRewriteOrder() []Waypoint {
	order := make([]Waypoint, 0, NumberOfWaypoints)
	currentWaypoint := Red

	for range NumberOfWaypoints {
		order = append(order, currentWaypoint)
		if currentWaypoint == Red {
			// Wrap back to the end
			currentWaypoint = NumberOfWaypoints - 1
		} else {
			currentWaypoint--
		}
	}

	return order
}
