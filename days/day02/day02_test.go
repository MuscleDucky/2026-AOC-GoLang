package day02

import (
	"testing"

	"github.com/MuscleDucky/2026-AOC-GoLang/utils"
)

var programs = map[string]int{"obbvb": 16, "roygbv": 11, "vbgyor": 30, "vvvvvv": 35}

func TestPart1(t *testing.T) {
	input := utils.LoadFile("input")
	for key, value := range programs {

		got, err := Part1(input, key)
		if err != nil {
			t.Log(err)
		}

		if got != value {
			t.Errorf("Part1() = %d, want %d", got, value)
		}
	}
}
