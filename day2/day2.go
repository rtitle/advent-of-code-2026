package main

import (
	"fmt"
	"log"
	"os"
)

var colors = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func main() {
	filename := "./day2/input.txt"
	bytes, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}
	str := string(bytes)

	total := 0
	cur := 'r'
	for _, next := range str {
		total += dist(cur, next)
		cur = next
	}
	fmt.Println("part 1:", total)

	total = 0
	cur = 'r'
	for len(str) > 0 {
		dist, next := findBest(cur, &str)
		total += dist
		cur = next
	}
	fmt.Println("part 2:", total)
}

func dist(a, b rune) int {
	ca := colors[a]
	cb := colors[b]
	if cb > ca {
		return cb - ca
	} else {
		return 6 - ca + cb
	}
}

func findBest(cur rune, colors *string) (int, rune) {
	bestDist := 0
	var bestIdx int
	for idx, next := range *colors {
		curDist := dist(cur, next)
		if curDist > bestDist {
			bestDist = curDist
			bestIdx = idx
		}
		if bestDist == 6 {
			break
		}
	}
	bestRune := rune((*colors)[bestIdx])
	*colors = (*colors)[:bestIdx] + (*colors)[bestIdx+1:]
	return bestDist, bestRune
}
