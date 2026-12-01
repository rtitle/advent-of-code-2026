package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"sort"
	"strconv"
)

func main() {
	filename := "./day1/input.txt"
	lines, err := readLines(filename)
	if err != nil {
		log.Fatal(err)
	}
	counts := make(map[int]int)
	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}
		count, ok := counts[n]
		if ok {
			counts[n] = count + 1
		} else {
			counts[n] = 1
		}
	}

	type kv struct {
		Key   int
		Value int
	}

	var ss []kv
	for k, v := range counts {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})

	fmt.Println("part1:", ss[0].Key*ss[1].Key*ss[2].Key)

	slices.Reverse(ss)

	fmt.Println("part2:", ss[0].Key*ss[1].Key*ss[2].Key)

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
