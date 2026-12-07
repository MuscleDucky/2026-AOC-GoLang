package main

import (
	"fmt"

	day01 "github.com/MuscleDucky/2026-AOC-GoLang/days/day01"
	day02 "github.com/MuscleDucky/2026-AOC-GoLang/days/day02"
	"github.com/MuscleDucky/2026-AOC-GoLang/utils"
)

func main() {
	d1p1Output, err := day01.Part1(utils.LoadFile("day01.txt"))
	fmt.Println("Day 1 Part 1: ", d1p1Output, err)
	d1p2Output, err := day01.Part2(utils.LoadFile("day01.txt"))
	fmt.Println("Day 1 Part 2: ", d1p2Output, err)
	d2p1Output, err := day02.Part1(utils.LoadFile("day02.txt"))
	fmt.Println("Day 2 Part 1: ", d2p1Output, err)
	d2p2Output, err := day02.Part2(utils.LoadFile("day02.txt"))
	fmt.Println("Day 2 Part 1: ", d2p2Output, err)
}
