package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	filename := "./day4/input.txt"
	lines, err := readLines(filename)
	if err != nil {
		log.Fatal(err)
	}
	sum := 0
	for _, l := range lines {
		sum += printBarcode(l)
	}
	fmt.Println("part 1:", sum)
	joined := strings.ReplaceAll(strings.Join(lines, "\n"), "\n", "")
	part2 := printBarcodePart2(joined)
	fmt.Println("part 2:", part2)
}

func printBarcodePart2(barcode string) int {
	for i := 1; i < len(barcode); i++ {
		instructions := barcode[:i]
		possible := true
		for j := i; j < len(barcode); j += i {
			test := barcode[j:min(j+i, len(barcode))]
			if !checkEqual(instructions, test) {
				possible = false
				break
			}
		}
		if !possible {
			continue
		}
		for _, instructions := range allInstructionsPruned(instructions, barcode) {
			found := true
			for j := i; j < len(barcode); j += i {
				test := barcode[j:min(j+i, len(barcode))]
				if !checkEqual(instructions, test) {
					found = false
					break
				}
			}
			if found {
				return i
			}
		}
	}
	return len(barcode)
}

func printBarcode(barcode string) int {
	for i := 1; i < len(barcode); i++ {
		for _, instructions := range allInstructions(barcode[:i]) {
			found := true
			for j := i; j < len(barcode); j += i {
				test := barcode[j:min(j+i, len(barcode))]
				if !checkEqual(instructions, test) {
					found = false
					break
				}
			}
			if found {
				return i
			}
		}

	}
	return len(barcode)
}

func allInstructionsPruned(s, barcode string) []string {
	idx := strings.Index(s, "?")
	if idx == -1 {
		return []string{s}
	}
	var res []string
	var possible string
	for i := idx + len(s); i < len(barcode); i += len(s) {
		if barcode[i] == '?' {
			continue
		}
		if !strings.Contains(possible, string(barcode[i])) {
			possible = possible + string(barcode[i])
		}
	}
	if possible == "" {
		possible = "r"
	}
	for _, c := range possible {
		repl := s[:idx] + string(c) + s[idx+1:]
		res = append(res, allInstructionsPruned(repl, barcode)...)
	}
	return res
}

func allInstructions(s string) []string {
	before, after, ok := strings.Cut(s, "?")
	if !ok {
		return []string{s}
	}
	var res []string
	for _, c := range []string{"r", "o", "y", "g", "b", "v"} {
		repl := before + c + after
		res = append(res, allInstructions(repl)...)
	}
	return res
}

func checkEqual(a, b string) bool {
	for i, ch := range b {
		if a[i] == '?' || ch == '?' {
			continue
		}
		if rune(a[i]) != ch {
			return false
		}
	}
	return true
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
