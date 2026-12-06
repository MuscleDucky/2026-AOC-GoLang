package main

import (
	"fmt"

	day01 "github.com/MuscleDucky/2026-AOC-GoLang/days"
	"github.com/MuscleDucky/2026-AOC-GoLang/utils"
)

func main() {
	d1p1Output, err := day01.Part1(utils.LoadFile("day01.txt"))
	fmt.Println("Part 1: ", d1p1Output, err)
	d1p2Output, err := day01.Part2(utils.LoadFile("day01.txt"))
	fmt.Println("Part 2: ", d1p2Output, err)
}
