package utils

import (
	"os"
	"strings"
)

func LoadFile(filename string) []string {
	input, err := os.ReadFile("inputs/" + filename)
	if err != nil {
		panic(err)
	}
	lines := strings.Split(strings.TrimSpace(string(input)), "\n")
	return lines
}
