package day02

import (
	"testing"
)

var programs = map[string]int{"obbvb": 16, "roygbv": 11, "vbgyor": 30, "vvvvvv": 35}

func TestPart1(t *testing.T) {
	for key, value := range programs {
		got, err := Part1([]string{key})
		if err != nil {
			t.Log(err)
		}

		if got != value {
			t.Errorf("Part1(%q) = %d, want %d", key, got, value)
		}
	}
}

func TestPart2(t *testing.T) {
	p2programs := map[string]int{
		"rybryb": 32, "vrvbvg": 31, "groovyyoyo": 55, "roygbvroygbvroygbv": 103,
	}
	for key, value := range p2programs {
		got, err := Part2([]string{key})
		if err != nil {
			t.Log(err)
		}
		if got != value {
			t.Errorf("Part2(%q) = %d, want %d", key, got, value)
		}
	}
}
