package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func findModa(ids []int) []int {
	amountPerId := make(map[int]int)
	for _, id := range ids {
		amountPerId[id]++
	}

	top := slices.Collect(maps.Keys(amountPerId))

	slices.SortFunc(top, func(a, b int) int {
		return cmp.Or(
			cmp.Compare(amountPerId[b], amountPerId[a]),
			cmp.Compare(a, b), // pra desempatar, taquei o menor id
		)
	})

	return top[:min(3, len(top))]
}

func findModaLeast(ids []int) []int {
	amountPerId := make(map[int]int)
	for _, id := range ids {
		amountPerId[id]++
	}

	top := slices.Collect(maps.Keys(amountPerId))

	slices.SortFunc(top, func(a, b int) int {
		return cmp.Or(
			cmp.Compare(amountPerId[a], amountPerId[b]),
			cmp.Compare(a, b), // pra desempatar, taquei o menor id
		)
	})

	return top[:min(3, len(top))]
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	var nums []int
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	for _, value := range lines {
		n, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}
		nums = append(nums, n)
	}

	ids := findModa(nums)
	fmt.Println(ids)
	fmt.Println(ids[0] * ids[1] * ids[2])

	lIds := findModaLeast(nums)
	fmt.Println(lIds)
	fmt.Println(lIds[0] * lIds[1] * lIds[2])
}
