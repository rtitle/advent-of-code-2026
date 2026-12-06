package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Instruction interface {
	apply(screen int) (int, error)
}

type Append struct {
	n int
}

func (a Append) apply(screen int) (int, error) {
	if screen == 0 {
		return a.n, nil
	}
	return screen*10 + a.n, nil
}

type Multiply struct {
	n int
}

func (m Multiply) apply(screen int) (int, error) {
	return screen * m.n, nil
}

type Divide struct {
	n int
}

func (m Divide) apply(screen int) (int, error) {
	if m.n == 0 {
		return 0, errors.New("divide by zero")
	}
	return screen / m.n, nil
}

type Replace struct {
	from, to int
}

func (r Replace) apply(screen int) (int, error) {
	screenStr := strconv.Itoa(screen)
	fromStr := strconv.Itoa(r.from)
	toStr := strconv.Itoa(r.to)
	new, err := strconv.Atoi(strings.ReplaceAll(screenStr, fromStr, toStr))
	if err != nil {
		return 0, err
	}
	return new, nil
}

type Octal struct {
}

func (o Octal) apply(screen int) (int, error) {
	octStr := fmt.Sprintf("%o", screen)
	res, err := strconv.Atoi(octStr)
	if err != nil {
		return 0, err
	}
	return res, nil
}

type Backspace struct {
}

func (b Backspace) apply(screen int) (int, error) {
	return screen / 10, nil
}

func main() {
	filename := "./day5/input.txt"
	instructions, err := parseInstructions(filename)
	if err != nil {
		log.Fatal(err)
	}
	p1, err := part1(instructions)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("part 1:", p1)
	p2, err := part2(instructions)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("part 2:", p2)
}

func part2(instructions []Instruction) (int, error) {
	results := make(map[int]bool)
	var helper func(int) error
	helper = func(cur int) error {
		for _, i := range instructions {
			n, err := i.apply(cur)
			if err != nil {
				return err
			}
			if len(strconv.Itoa(n)) > 4 {
				continue
			}
			if ok := results[n]; ok {
				continue
			}
			results[n] = true
			if err := helper(n); err != nil {
				return err
			}
		}
		return nil
	}
	for _, i := range instructions {
		if app, ok := i.(Append); ok {
			results[app.n] = true
			if err := helper(app.n); err != nil {
				return 0, err
			}
		}
	}
	res := 0
	for k := range results {
		res += k
	}
	return res, nil
}

func doApply(instructions []Instruction) (int, error) {
	res := 0
	for _, i := range instructions {
		n, err := i.apply(res)
		if err != nil {
			return 0, err
		}
		res = n
	}
	return res, nil
}

func part1(instructions []Instruction) (int, error) {
	results := make(map[int]bool)
	res := 0
	for _, p := range combimations(instructions) {
		cur, err := doApply(p)
		if err != nil {
			return 0, err
		}
		_, ok := results[cur]
		if !ok {
			results[cur] = true
			res += cur
		}
	}
	return res, nil
}

func combimations(instructions []Instruction) [][]Instruction {
	// Dumb way to do it but Go is killing me
	res := make([][]Instruction, 0)
	for i := range instructions {
		res = append(res, []Instruction{instructions[i]})
		for j := range instructions {
			res = append(res, []Instruction{instructions[i], instructions[j]})
			for k := range instructions {
				res = append(res, []Instruction{instructions[i], instructions[j], instructions[k]})
			}
		}
	}
	return res
}

func parseInstructions(filename string) ([]Instruction, error) {
	bytes, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	str := string(bytes)
	var res []Instruction
	for _, inst := range strings.Split(str, " ") {
		inst = strings.ReplaceAll(strings.ReplaceAll(inst, "[", ""), "]", "")
		if inst == "" {
			return nil, errors.New("empty instruction")
		}
		if inst[0] == '*' || inst[0] == '/' {
			i, err := strconv.Atoi(inst[1:])
			if err != nil {
				return nil, err
			}
			if inst[0] == '*' {
				res = append(res, Multiply{i})
			} else {
				res = append(res, Divide{i})
			}
		} else if strings.Contains(inst, "->") {
			from, to, _ := strings.Cut(inst, "->")
			f, err := strconv.Atoi(from)
			if err != nil {
				return nil, err
			}
			t, err := strconv.Atoi(to)
			if err != nil {
				return nil, err
			}
			res = append(res, Replace{f, t})
		} else if inst == "oct" {
			res = append(res, Octal{})
		} else if inst == "bksp" {
			res = append(res, Backspace{})
		} else {
			n, err := strconv.Atoi(inst)
			if err != nil {
				return nil, err
			}
			res = append(res, Append{n})
		}
	}
	return res, nil
}
