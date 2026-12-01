package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	f, err := os.Open("day1_go/input.txt")
	if err != nil {
		panic(err)
	}

	type kv struct {
		key   int
		value int
	}
	store := make(map[int]kv)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}
		val, ok := store[line]
		if !ok {
			store[line] = kv{key: line, value: 1}
		} else {
			store[line] = kv{key: line, value: val.value + 1}
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	values := slices.Collect(maps.Values(store))
	slices.SortFunc(values, func(a kv, b kv) int {
		if a.value > b.value {
			return -1
		}
		if a.value < b.value {
			return 1
		}
		return 0
	})

	top := values[:3]
	bottom := values[len(values)-3:]
	fmt.Println(top, bottom)

	part1 := top[0].key * top[1].key * top[2].key
	fmt.Println(part1)

	part2 := bottom[0].key * bottom[1].key * bottom[2].key
	fmt.Println(part2)
}
