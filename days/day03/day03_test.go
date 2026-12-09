package day03

import (
	"testing"
)

var tests = []struct {
	name     string
	input    []string
	expected int
}{
	{
		name: "single square",
		input: []string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		},
		expected: 1,
	},
	{
		name: "two squares",
		input: []string{
			"#...#",
			".....",
			"..#.#",
			".....",
			"#.#.#",
		},
		expected: 2,
	},
	{
		name: "five squares",
		input: []string{
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		},
		expected: 5,
	},
	{
		name: "30 squares",
		input: []string{
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		},
		expected: 30,
	},
	{
		name: "zero squares",
		input: []string{
			"#....",
			".....",
			"..#.#",
			".....",
			"#...#",
		},
		expected: 0,
	},
}

func TestPart1(t *testing.T) {
	for _, test := range tests {
		got, err := Part1(test.input)
		if err != nil {
			t.Log(err)
		}

		if got != test.expected {
			t.Errorf("Part1(%q) = %d, want %d", test.name, got, test.expected)
		}
	}
}
