package utils

import (
	"slices"
	"testing"
)

func TestLoadFile(t *testing.T) {
	input := "util.txt"
	got := loadFile(input)
	want := []string{"hi"}

	if !slices.Equal(got, want) {
		t.Errorf("loadFile() = %v, want %v", got, want)
	}
}
