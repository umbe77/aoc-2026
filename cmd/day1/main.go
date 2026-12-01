package main

import (
	"fmt"
	"slices"

	"github.com/umbe77/aoc-2026/utils"
)

type Container struct {
	name  string
	count int
}

func part1() {
	containerList := make([]*Container, 0)
	containerMap := make(map[string]*Container)

	utils.ReadFile("./cmd/day1/input1.txt", func(line string) {
		if _, ok := containerMap[line]; !ok {
			cont := &Container{name: line, count: 0}
			containerList = append(containerList, cont)
			containerMap[line] = cont
		}
		containerMap[line].count++
	})

	slices.SortFunc(containerList, func(a, b *Container) int {
		if a.count < b.count {
			return 1
		} else if a.count > b.count {
			return -1
		}
		return 0
	})

	total := 1
	for i, cont := range containerList {
		if i > 2 {
			break
		}
		total *= utils.Atoi(cont.name)
	}
	fmt.Println("Total:", total)
}

func part2() {
	containerList := make([]*Container, 0)
	containerMap := make(map[string]*Container)

	utils.ReadFile("./cmd/day1/input1.txt", func(line string) {
		if _, ok := containerMap[line]; !ok {
			cont := &Container{name: line, count: 0}
			containerList = append(containerList, cont)
			containerMap[line] = cont
		}
		containerMap[line].count++
	})

	slices.SortFunc(containerList, func(a, b *Container) int {
		if a.count < b.count {
			return -1
		} else if a.count > b.count {
			return 1
		}
		return 0
	})

	total := 1
	for i, cont := range containerList {
		if i > 2 {
			break
		}
		total *= utils.Atoi(cont.name)
	}
	fmt.Println("Total:", total)
}

func main() {
	fmt.Print("Part 1:\n")
	part1()

	fmt.Print("Part 2:\n")
	part2()
}
