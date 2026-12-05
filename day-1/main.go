package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

const INPUT_PATH = "input.txt"

func main() {
	var inventoryIds = prepare_keyvalues(load_input())

	sort.Sort(sort.Reverse(inventoryIds))

	result := inventoryIds[0].Key * inventoryIds[1].Key * inventoryIds[2].Key
	fmt.Printf("Multiplying these most commont IDs together gives %d\n", result)

	sort.Sort(inventoryIds)

	result = inventoryIds[0].Key * inventoryIds[1].Key * inventoryIds[2].Key
	fmt.Printf("Multiplying these less commont IDs together gives %d\n", result)
}

type KeyValue struct {
	Key   int
	Value int
}

type KeyValues []KeyValue

func (k KeyValues) Len() int           { return len(k) }
func (k KeyValues) Less(i, j int) bool { return k[i].Value < k[j].Value }
func (k KeyValues) Swap(i, j int)      { k[i], k[j] = k[j], k[i] }

// Util
func load_input() []int {
	var nums = []int{}
	fileHandle, err := os.Open(INPUT_PATH)
	if err != nil {
		panic(err)
	}

	defer fileHandle.Close()

	scanner := bufio.NewReader(fileHandle)

	for {
		line, err := scanner.ReadString('\n')

		if err == io.EOF {
			break
		}

		if err != nil {
			panic(err)
		}

		num, err := strconv.Atoi(strings.Trim(line, "\n"))

		if err != nil {
			panic(err)
		}

		nums = append(nums, num)
	}
	return nums
}

func prepare_keyvalues(input []int) KeyValues {
	unique_values := make(map[int]int)

	for _, v := range input {
		unique_values[v] += 1
	}

	key_values := make(KeyValues, len(unique_values))

	i := 0
	for k, v := range unique_values {
		key_values[i] = KeyValue{k, v}
		i++
	}

	return key_values
}
