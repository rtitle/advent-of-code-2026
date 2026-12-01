package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	filename := "./hello/test-input.txt"
	fmt.Println("Reading file:", filename)
	lines, err := readLines(filename)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(lines)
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
