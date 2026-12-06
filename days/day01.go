package day01

import (
	"fmt"
	"sort"
	"strconv"
)

type Pair struct {
	Key   string
	Value int
}

func processData(input []string) ([]Pair, error) {
	idMap := make(map[string]int)

	for _, value := range input {
		idMap[value]++
	}

	processedData := make([]Pair, 0, len(idMap))
	for key, value := range idMap {
		processedData = append(processedData, Pair{
			Key:   key,
			Value: value,
		})
	}
	sort.Slice(processedData, func(i, j int) bool {
		return processedData[i].Value > processedData[j].Value
	})
	return processedData, nil
}

func Part1(input []string) (int, error) {
	result := 1
	processedData, err := processData(input)
	if err != nil {
		return 0, err
	}

	if len(processedData) < 3 {
		for _, pair := range processedData {
			n, err := strconv.Atoi(pair.Key)
			if err != nil {
				return 0, fmt.Errorf("invalid number %q: %w", pair.Key, err)
			}
			result *= n
		}
	} else {
		for _, pair := range processedData[:3] {
			n, err := strconv.Atoi(pair.Key)
			if err != nil {
				return 0, fmt.Errorf("invalid number %q: %w", pair.Key, err)
			}
			result *= n
		}
	}

	return result, nil
}

func Part2(input []string) (int, error) {
	result := 1
	processedData, err := processData(input)
	if err != nil {
		return 0, err
	}

	if len(processedData) < 3 {
		for _, pair := range processedData {
			n, err := strconv.Atoi(pair.Key)
			if err != nil {
				return 0, fmt.Errorf("invalid number %q: %w", pair.Key, err)
			}
			result *= n
		}
	} else {
		for _, pair := range processedData[len(processedData)-3:] {
			n, err := strconv.Atoi(pair.Key)
			if err != nil {
				return 0, fmt.Errorf("invalid number %q: %w", pair.Key, err)
			}
			result *= n
		}
	}

	return result, nil
}
