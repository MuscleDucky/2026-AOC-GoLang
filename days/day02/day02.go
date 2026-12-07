package day02

import (
	"sort"
	"strings"
)

type waypointNum int

const (
	r waypointNum = iota
	o
	y
	g
	b
	v
)

var waypointMap = map[string]waypointNum{
	"r": r,
	"o": o,
	"y": y,
	"g": g,
	"b": b,
	"v": v,
}

func Part1(input []string) (int, error) {
	result := 0
	currentLocation := r
	for command := range strings.SplitSeq(input[0], "") {
		distance := int((waypointMap[command] + 1) - (currentLocation + 1))
		currentLocation = waypointMap[command]
		if distance == 0 {
			result += 6
		} else if distance < 0 {
			result += (6 + distance)
		} else {
			result += distance
		}
	}
	return result, nil
}

func Part2(input []string) (int, error) {
	result := 0
	currentLocation := r
	var distance int
	commandCount := make(map[waypointNum]int)
	for command := range strings.SplitSeq(input[0], "") {
		commandCount[waypointMap[command]]++
	}
	for len(commandCount) != 0 {
		val, ok := commandCount[currentLocation]
		if ok {
			result += val * 6
			delete(commandCount, currentLocation)
		} else {
			currentLocation, distance = findFurthestWaypoint(currentLocation, commandCount)
			result += distance
			if commandCount[currentLocation] > 1 {
				commandCount[currentLocation] -= 1
			} else {
				delete(commandCount, currentLocation)
			}
		}

	}

	return result, nil
}

func findFurthestWaypoint(curPos waypointNum, curCommandMap map[waypointNum]int) (waypointNum, int) {
	type pair struct {
		Key   waypointNum
		Value int
	}

	waypointDistances := make([]pair, 0)
	for key := range curCommandMap {
		if len(curCommandMap) == 1 {
			distance := (int(key) - int(curPos) + 6) % 6
			return key, distance
		}
		distance := (int(key) - int(curPos) + 6) % 6
		waypointDistances = append(waypointDistances, pair{
			Key:   key,
			Value: distance,
		})

	}
	sort.Slice(waypointDistances, func(i, j int) bool {
		return waypointDistances[i].Value > waypointDistances[j].Value
	})
	return waypointDistances[0].Key, waypointDistances[0].Value
}
