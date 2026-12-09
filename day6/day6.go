package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	filename := "./day6/input.txt"
	lines, err := readLines(filename)
	if err != nil {
		log.Fatal(err)
	}
	parsed, err := parseInstructions(lines)
	if err != nil {
		log.Fatal(err)
	}
	part1 := part1(parsed)
	fmt.Println("part 1:", part1)
	fmt.Println("part 2 <run the below with `dot -Kneato -Tsvg ./graph.dot > graph.svg`>:\n")
	err = part2Graphiz(lines)
	if err != nil {
		log.Fatal(err)
	}
}

func part2Graphiz(lines []string) error {
	fmt.Println("graph G {")
	for _, line := range lines {
		a, b, ok := strings.Cut(line, "-")
		if !ok {
			return errors.New("malformed line")
		}
		key, err := strconv.Atoi(a)
		if err != nil {
			return err
		}

		spl := strings.Split(b, ",")

		fmt.Printf("%d -- {%s}\n", key, strings.Join(spl, ","))
	}
	fmt.Println("\"1\" [style=filled, fillcolor=red];")
	fmt.Println("\"2\" [style=filled, fillcolor=gold];")
	fmt.Println("\"3\" [style=filled, fillcolor=deepskyblue];")
	fmt.Println("\"2026\" [style=filled, fillcolor=limegreen];")
	fmt.Println("}")
	return nil
}

func part1(graph map[int][]int) int {
	// find corner
	var corner int
	for k, v := range graph {
		if len(v) == 2 {
			corner = k
			break
		}
	}

	var bfs func([]int, []int) []int
	bfs = func(cur []int, visited []int) []int {
		nextMap := make(map[int][]int)
		for _, c := range cur {
			nextMap[c] = make([]int, 0)
			for _, n := range graph[c] {
				if !slices.Contains(visited, n) {
					nextMap[c] = append(nextMap[c], n)
				}
			}
		}

		newVisited := append(visited, cur...)

		if len(cur) == 1 {
			k := cur[0]
			if len(nextMap[k]) == 0 {
				return cur
			}
			return append(cur, bfs(nextMap[k], newVisited)...)
		}

		if len(cur) == 2 {
			var diag int
			for _, a := range nextMap[cur[0]] {
				for _, b := range nextMap[cur[1]] {
					if a == b {
						diag = a
						break
					}
				}
				if diag == a {
					break
				}
			}
			return bfs([]int{diag}, newVisited)
		}
		return []int{}
	}

	diagonals := bfs([]int{corner}, []int{corner})
	return diagonals[len(diagonals)/2]

}

func parseInstructions(lines []string) (map[int][]int, error) {
	res := make(map[int][]int)
	for _, line := range lines {
		a, b, ok := strings.Cut(line, "-")
		if !ok {
			return nil, errors.New("malformed line")
		}
		key, err := strconv.Atoi(a)
		if err != nil {
			return nil, err
		}

		_, found := res[key]
		if !found {
			res[key] = make([]int, 0)
		}

		spl := strings.Split(b, ",")

		for _, s := range spl {
			value, err := strconv.Atoi(s)
			if err != nil {
				return nil, err
			}
			if !slices.Contains(res[key], value) {
				res[key] = append(res[key], value)
			}
		}

		for _, v := range res[key] {
			_, found := res[v]
			if !found {
				res[v] = make([]int, 0)
			}
			if !slices.Contains(res[v], key) {
				res[v] = append(res[v], key)
			}
		}
	}
	return res, nil
}

func readLines(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}
