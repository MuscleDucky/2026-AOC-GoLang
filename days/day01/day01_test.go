package day01

import (
	"testing"

	"github.com/MuscleDucky/2026-AOC-GoLang/utils"
)

func TestPart1(t *testing.T) {
	input := utils.LoadFile("input")

	got, err := Part1(input)
	if err != nil {
		t.Log(err)
	}

	need := 186276
	if got != need {
		t.Errorf("Part1() = %d, want %d", got, need)
	}
}

func TestPart2(t *testing.T) {
	input := utils.LoadFile("input")

	got, err := Part2(input)
	if err != nil {
		t.Log(err)
	}

	need := 193050
	if got != need {
		t.Errorf("Part2() = %d, want %d", got, need)
	}
}
